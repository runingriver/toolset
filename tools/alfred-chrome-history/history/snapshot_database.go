package history

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	sqlite3 "github.com/mattn/go-sqlite3"
)

const (
	onlineBackupMaxWait  = 300 * time.Millisecond
	stableCopyAttempts   = 2
	stableCopyRetryWait  = 25 * time.Millisecond
	initialLockRetryWait = 25 * time.Millisecond
	maxLockRetryWait     = 250 * time.Millisecond
	backupPagesPerStep   = 256
	backupStepWait       = 10 * time.Millisecond
)

// databaseSpec 把文件位置和最小可用性要求放在一起。通用刷新管线只依赖
// 这个描述，不通过文件名或调用顺序猜测数据库类型。
type databaseSpec struct {
	sourcePath     string
	targetPath     string
	requiredTables []string
	probeQuery     string
}

func (paths snapshotPaths) historyDatabase() databaseSpec {
	return databaseSpec{
		sourcePath:     paths.historySource,
		targetPath:     paths.historyTarget,
		requiredTables: []string{"urls"},
		probeQuery:     "SELECT id FROM urls LIMIT 1",
	}
}

func (paths snapshotPaths) faviconDatabase() databaseSpec {
	return databaseSpec{
		sourcePath:     paths.faviconsSource,
		targetPath:     paths.faviconsTarget,
		requiredTables: []string{"favicon_bitmaps", "icon_mapping"},
		probeQuery:     "SELECT id FROM favicon_bitmaps LIMIT 1",
	}
}

// refreshDatabase 是 History 和 Favicons 共用的发布管线。候选文件必须通过
// 最小可用性校验，之后才会原子替换已发布快照；失败不会破坏旧快照。
func refreshDatabase(ctx context.Context, database databaseSpec) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	info, err := os.Stat(database.sourcePath)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s 不是普通文件", database.sourcePath)
	}

	temporary, err := os.CreateTemp(filepath.Dir(database.targetPath), filepath.Base(database.targetPath)+".tmp-")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	if err := temporary.Close(); err != nil {
		os.Remove(temporaryPath)
		return err
	}
	defer os.Remove(temporaryPath)

	backupWait, err := onlineBackupBudget(ctx)
	if err != nil {
		return err
	}
	backupErr := backupDatabase(ctx, database.sourcePath, temporaryPath, backupWait)
	if backupErr != nil {
		if err := copyStableDatabase(ctx, database.sourcePath, temporaryPath); err != nil {
			return fmt.Errorf("在线备份不可用（%v），稳定文件复制失败：%w", backupErr, err)
		}
	}

	if err := validateSnapshot(temporaryPath, database.requiredTables, database.probeQuery); err != nil {
		return err
	}
	return publishSnapshot(temporaryPath, database.targetPath)
}

func onlineBackupBudget(ctx context.Context) (time.Duration, error) {
	wait := onlineBackupMaxWait
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return 0, ctx.Err()
		}
		if remaining < wait {
			wait = remaining
		}
	}
	return wait, nil
}

// publishSnapshot 与目标文件位于同一目录，因此 rename 在本机文件系统上是
// 原子的。修改时间代表快照生成时间，也是 History TTL 的计时依据。
func publishSnapshot(temporaryPath, targetPath string) error {
	if err := os.Chmod(temporaryPath, 0600); err != nil {
		return err
	}
	now := time.Now()
	if err := os.Chtimes(temporaryPath, now, now); err != nil {
		return err
	}
	return os.Rename(temporaryPath, targetPath)
}

// copyStableDatabase 不试图恢复 SQLite journal。它只保证复制期间主文件没有
// 被替换、改变大小或修改时间，并检查副本大小；变化时最多重试一次。
func copyStableDatabase(ctx context.Context, sourcePath, destinationPath string) error {
	var lastErr error
	for attempt := 0; attempt < stableCopyAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		before, err := os.Stat(sourcePath)
		if err != nil {
			return err
		}
		if !before.Mode().IsRegular() {
			return fmt.Errorf("%s 不是普通文件", sourcePath)
		}

		if err := copyDatabaseOnce(ctx, sourcePath, destinationPath); err != nil {
			lastErr = err
		} else {
			after, statErr := os.Stat(sourcePath)
			copyInfo, copyStatErr := os.Stat(destinationPath)
			switch {
			case statErr != nil:
				lastErr = statErr
			case copyStatErr != nil:
				lastErr = copyStatErr
			case sourceChanged(before, after):
				lastErr = fmt.Errorf("复制期间源数据库发生变化")
			case copyInfo.Size() != before.Size():
				lastErr = fmt.Errorf("数据库副本大小不完整：期望 %d，实际 %d", before.Size(), copyInfo.Size())
			default:
				return nil
			}
		}

		if attempt+1 < stableCopyAttempts {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(stableCopyRetryWait):
			}
		}
	}
	return lastErr
}

func sourceChanged(before, after os.FileInfo) bool {
	return !os.SameFile(before, after) ||
		before.Size() != after.Size() ||
		!before.ModTime().Equal(after.ModTime())
}

func copyDatabaseOnce(ctx context.Context, sourcePath, destinationPath string) error {
	// APFS clone 是 macOS 上的写时复制快路径。目标是独立文件，不会随 Chrome
	// 后续写入而更新；不支持 clone 时退回普通流式复制。
	_ = os.Remove(destinationPath)
	if err := exec.CommandContext(ctx, "/bin/cp", "-c", sourcePath, destinationPath).Run(); err == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	source, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("打开源数据库：%w", err)
	}
	defer source.Close()

	destination, err := os.OpenFile(destinationPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("打开临时副本：%w", err)
	}
	if _, err := io.Copy(destination, contextReader{ctx: ctx, reader: source}); err != nil {
		destination.Close()
		return fmt.Errorf("复制数据库：%w", err)
	}
	if err := destination.Close(); err != nil {
		return fmt.Errorf("关闭数据库副本：%w", err)
	}
	return nil
}

// contextReader 让不支持 Context 的 io.Copy 能在整轮刷新超时时尽快停止。
type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (reader contextReader) Read(buffer []byte) (int, error) {
	select {
	case <-reader.ctx.Done():
		return 0, reader.ctx.Err()
	default:
		return reader.reader.Read(buffer)
	}
}

// backupDatabase 尝试通过 SQLite Online Backup 获得事务一致副本。Chrome 的
// exclusive locking 可能拒绝只读事务，因此失败是正常分支，调用方会文件复制降级。
func backupDatabase(parent context.Context, sourcePath, destinationPath string, maxWait time.Duration) error {
	ctx, cancel := context.WithTimeout(parent, maxWait)
	defer cancel()

	source, err := sql.Open("sqlite3", liveDatabaseDSN(sourcePath))
	if err != nil {
		return err
	}
	defer source.Close()
	source.SetMaxOpenConns(1)

	destination, err := sql.Open("sqlite3", writableDatabaseDSN(destinationPath))
	if err != nil {
		return err
	}
	defer destination.Close()
	destination.SetMaxOpenConns(1)

	sourceConnection, err := source.Conn(ctx)
	if err != nil {
		return err
	}
	defer sourceConnection.Close()
	destinationConnection, err := destination.Conn(ctx)
	if err != nil {
		return err
	}
	defer destinationConnection.Close()

	// BEGIN 是 deferred transaction，下面首次读取 schema 才真正固定快照。
	if err := beginReadSnapshot(ctx, sourceConnection); err != nil {
		return err
	}
	defer sourceConnection.ExecContext(context.Background(), "ROLLBACK")

	return sourceConnection.Raw(func(sourceDriverConnection any) error {
		sourceSQLite, ok := sourceDriverConnection.(*sqlite3.SQLiteConn)
		if !ok {
			return fmt.Errorf("无法访问 SQLite 源连接")
		}
		return destinationConnection.Raw(func(destinationDriverConnection any) error {
			destinationSQLite, ok := destinationDriverConnection.(*sqlite3.SQLiteConn)
			if !ok {
				return fmt.Errorf("无法访问 SQLite 目标连接")
			}
			backup, err := destinationSQLite.Backup("main", sourceSQLite, "main")
			if err != nil {
				return fmt.Errorf("初始化备份：%w", err)
			}

			var stepErr error
			for {
				if err := ctx.Err(); err != nil {
					stepErr = err
					break
				}
				done, err := backup.Step(backupPagesPerStep)
				if err != nil {
					stepErr = err
					break
				}
				if done {
					break
				}
				time.Sleep(backupStepWait)
			}
			finishErr := backup.Finish()
			if stepErr != nil {
				return fmt.Errorf("等待 Chrome 释放数据库锁：%w", stepErr)
			}
			if finishErr != nil {
				return fmt.Errorf("结束备份：%w", finishErr)
			}
			return nil
		})
	})
}

func beginReadSnapshot(ctx context.Context, connection *sql.Conn) error {
	backoff := initialLockRetryWait
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("等待 Chrome 释放一致性读取窗口：%w", err)
		}
		if _, err := connection.ExecContext(ctx, "BEGIN"); err != nil {
			return fmt.Errorf("开始只读事务：%w", err)
		}

		var schemaVersion int
		err := connection.QueryRowContext(ctx, "PRAGMA schema_version").Scan(&schemaVersion)
		if err == nil {
			return nil
		}
		_, _ = connection.ExecContext(context.Background(), "ROLLBACK")
		if !isSQLiteLockError(err) {
			return fmt.Errorf("固定读取快照：%w", err)
		}

		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("等待 Chrome 释放一致性读取窗口：%w", ctx.Err())
		case <-timer.C:
		}
		if backoff < maxLockRetryWait {
			backoff *= 2
			if backoff > maxLockRetryWait {
				backoff = maxLockRetryWait
			}
		}
	}
}

func isSQLiteLockError(err error) bool {
	var sqliteError sqlite3.Error
	return errors.As(err, &sqliteError) &&
		(sqliteError.Code == sqlite3.ErrBusy || sqliteError.Code == sqlite3.ErrLocked)
}

// validateSnapshot 只验证搜索真正依赖的最小条件，不执行 quick_check 全库扫描。
// 这能过滤截断或 schema 不兼容的副本，但不承诺完整的 SQLite 事务一致性。
func validateSnapshot(path string, requiredTables []string, probeQuery string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("打开数据库快照：%w", err)
	}
	header := make([]byte, 16)
	_, readErr := io.ReadFull(file, header)
	closeErr := file.Close()
	if readErr != nil {
		return fmt.Errorf("读取 SQLite 文件头：%w", readErr)
	}
	if closeErr != nil {
		return fmt.Errorf("关闭数据库快照：%w", closeErr)
	}
	if string(header) != "SQLite format 3\x00" {
		return fmt.Errorf("数据库快照的 SQLite 文件头无效")
	}

	database, err := sql.Open("sqlite3", snapshotDSN(path))
	if err != nil {
		return fmt.Errorf("打开数据库快照：%w", err)
	}
	defer database.Close()
	database.SetMaxOpenConns(1)

	var schemaVersion int
	if err := database.QueryRow("PRAGMA schema_version").Scan(&schemaVersion); err != nil {
		return fmt.Errorf("读取数据库 schema：%w", err)
	}

	for _, table := range requiredTables {
		var exists int
		err = database.QueryRow(
			"SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ? LIMIT 1",
			table,
		).Scan(&exists)
		if err != nil {
			return fmt.Errorf("数据库快照缺少 %s 表：%w", table, err)
		}
	}

	rows, err := database.Query(probeQuery)
	if err != nil {
		return fmt.Errorf("数据库快照代表性查询失败：%w", err)
	}
	_ = rows.Next()
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("数据库快照代表性查询失败：%w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("关闭数据库快照查询：%w", err)
	}
	return nil
}

func liveDatabaseDSN(path string) string {
	return sqliteDSN(path, url.Values{
		"mode":          []string{"ro"},
		"_query_only":   []string{"1"},
		"_busy_timeout": []string{"250"},
	})
}

func writableDatabaseDSN(path string) string {
	return sqliteDSN(path, url.Values{
		"mode":          []string{"rwc"},
		"_busy_timeout": []string{"2500"},
	})
}

func snapshotDSN(path string) string {
	return sqliteDSN(path, url.Values{
		"mode":        []string{"ro"},
		"immutable":   []string{"1"},
		"_query_only": []string{"1"},
	})
}

func sqliteDSN(path string, parameters url.Values) string {
	u := &url.URL{Scheme: "file", Path: filepath.Clean(path)}
	u.RawQuery = parameters.Encode()
	return u.String()
}
