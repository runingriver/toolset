package history

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/runingriver/toolset/tools/alfred-chrome-history/profile"
)

const (
	snapshotFormatVersion = "v2"
	initialRefreshWait    = 2 * time.Second
	defaultRefreshWait    = 3 * time.Second
	staleRefreshLockAge   = 30 * time.Second
)

var (
	// ErrRefreshInProgress 表示另一个进程正在刷新同一 Profile 的快照。
	ErrRefreshInProgress = errors.New("快照刷新正在进行")
	// ErrNoSnapshot 表示首次刷新失败，尚无 last-known-good 可用。
	ErrNoSnapshot = errors.New("尚无可用的 Chrome 历史快照")
)

// Snapshot 是一组已经发布的只读数据库副本。发布后的文件不会原地修改，
// 因而查询进程可以用 SQLite immutable 模式安全地读取它们。
type Snapshot struct {
	HistoryPath   string
	FaviconsPath  string
	CapturedAt    time.Time
	Stale         bool
	Warnings      []error
}

// SnapshotConfig 描述一个 Chrome Profile 的快照策略。使用具名字段可以避免
// HistoryTTL、FaviconTTL 和 IncludeFavicons 这些相邻参数在调用处被误传。
type SnapshotConfig struct {
	Profile         string
	CacheDir        string
	HistoryTTL      time.Duration
	FaviconTTL      time.Duration
	IncludeFavicons bool
}

// snapshotPaths 集中管理 Chrome 活动数据库、已发布快照和协调文件的位置。
// Profile 路径参与缓存键计算，多个 Profile 不会共享快照或刷新锁。
type snapshotPaths struct {
	historySource   string
	historyTarget   string
	faviconsSource  string
	faviconsTarget  string
	faviconsAttempt string
	refreshLock     string
}

// PrepareSnapshot 位于查询热路径：已有 History 快照时立即返回，即使它已经
// 过期；Stale 会通知调用方异步刷新。只有首次使用且没有快照时，才会
// 在有限时间内同步初始化。
func PrepareSnapshot(config SnapshotConfig) (Snapshot, error) {
	paths, err := resolveSnapshotPaths(config.Profile, config.CacheDir)
	if err != nil {
		return Snapshot{}, err
	}

	snapshot := readSnapshot(paths, config.IncludeFavicons)
	if snapshot.HistoryPath != "" {
		snapshot.Stale = snapshotExpired(snapshot.CapturedAt, config.HistoryTTL)
		return snapshot, nil
	}

	snapshot, err = refreshSnapshot(paths, config.IncludeFavicons, config.FaviconTTL, initialRefreshWait)
	if err != nil {
		return Snapshot{}, fmt.Errorf("%w：%w", ErrNoSnapshot, err)
	}
	return snapshot, nil
}

// RefreshSnapshot 执行一次完整刷新，供独立后台进程调用。History 是必需数据，
// 刷新失败会返回错误；Favicons 是可选数据，失败只记录在 Warnings 中。
func RefreshSnapshot(config SnapshotConfig, maxWait time.Duration) (Snapshot, error) {
	paths, err := resolveSnapshotPaths(config.Profile, config.CacheDir)
	if err != nil {
		return Snapshot{}, err
	}
	return refreshSnapshot(paths, config.IncludeFavicons, config.FaviconTTL, maxWait)
}

func resolveSnapshotPaths(profileName, cacheDir string) (snapshotPaths, error) {
	profilePath, err := profile.GetProfilePath(profileName)
	if err != nil {
		return snapshotPaths{}, fmt.Errorf("无法解析 Chrome Profile：%w", err)
	}
	if cacheDir == "" {
		return snapshotPaths{}, fmt.Errorf("缓存目录不能为空")
	}

	keyBytes := sha256.Sum256([]byte(profilePath))
	profileKey := hex.EncodeToString(keyBytes[:8])
	snapshotDir := filepath.Join(cacheDir, "snapshots", snapshotFormatVersion, profileKey)
	if err := os.MkdirAll(snapshotDir, 0700); err != nil {
		return snapshotPaths{}, fmt.Errorf("无法创建快照缓存目录：%w", err)
	}

	return snapshotPaths{
		historySource:   filepath.Join(profilePath, historyFileName),
		historyTarget:   filepath.Join(snapshotDir, historyFileName),
		faviconsSource:  filepath.Join(profilePath, faviconsFileName),
		faviconsTarget:  filepath.Join(snapshotDir, faviconsFileName),
		faviconsAttempt: filepath.Join(snapshotDir, ".favicons-attempt"),
		refreshLock:     filepath.Join(snapshotDir, ".refresh.lock"),
	}, nil
}

// readSnapshot 只读取磁盘状态，不判断是否过期。快照新鲜度属于调用方策略，
// 因此刷新成功后无需传入一个虚假的 TTL 再覆盖结果。
func readSnapshot(paths snapshotPaths, includeFavicons bool) Snapshot {
	result := Snapshot{}
	historyInfo, err := os.Stat(paths.historyTarget)
	if err != nil || !historyInfo.Mode().IsRegular() || historyInfo.Size() <= 0 {
		return result
	}

	result.HistoryPath = paths.historyTarget
	result.CapturedAt = historyInfo.ModTime()
	if includeFavicons && usableSnapshot(paths.faviconsTarget) {
		result.FaviconsPath = paths.faviconsTarget
	}
	return result
}

func usableSnapshot(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

func snapshotExpired(capturedAt time.Time, ttl time.Duration) bool {
	if ttl <= 0 {
		return true
	}
	age := time.Since(capturedAt)
	return age < 0 || age > ttl
}

// faviconRefreshDue 同时参考最近成功副本和最近尝试标记。失败也会进入冷却期，
// 避免一个可选功能随着 History 的短周期刷新反复消耗资源。
func faviconRefreshDue(targetPath, attemptPath string, ttl time.Duration) bool {
	latest := time.Time{}
	for _, path := range []string{targetPath, attemptPath} {
		info, err := os.Stat(path)
		if err == nil && info.Mode().IsRegular() && info.ModTime().After(latest) {
			latest = info.ModTime()
		}
	}
	return latest.IsZero() || snapshotExpired(latest, ttl)
}

func refreshSnapshot(paths snapshotPaths, includeFavicons bool, faviconTTL, maxWait time.Duration) (Snapshot, error) {
	if maxWait <= 0 {
		maxWait = defaultRefreshWait
	}
	ctx, cancel := context.WithTimeout(context.Background(), maxWait)
	defer cancel()

	release, err := acquireRefreshLock(paths.refreshLock)
	if err != nil {
		return Snapshot{}, err
	}
	defer release()

	if err := refreshDatabase(ctx, paths.historyDatabase()); err != nil {
		return Snapshot{}, fmt.Errorf("无法刷新 History：%w", err)
	}

	result := readSnapshot(paths, includeFavicons)
	if result.HistoryPath == "" {
		return Snapshot{}, fmt.Errorf("刷新后的 History 快照不可用")
	}
	refreshFaviconsIfDue(ctx, paths, includeFavicons, faviconTTL, &result)
	return result, nil
}

// refreshFaviconsIfDue 只决定 Favicons 的刷新时机和失败等级；实际数据库复制
// 完全复用 refreshDatabase，不维护第二套复制实现。
func refreshFaviconsIfDue(ctx context.Context, paths snapshotPaths, enabled bool, ttl time.Duration, result *Snapshot) {
	if !enabled || ctx.Err() != nil || !faviconRefreshDue(paths.faviconsTarget, paths.faviconsAttempt, ttl) {
		return
	}

	// 先记录尝试时间。即使源文件不存在或复制失败，也按配置周期再试。
	if err := os.WriteFile(paths.faviconsAttempt, []byte("attempt\n"), 0600); err != nil {
		result.Warnings = append(result.Warnings, fmt.Errorf("无法记录 favicon 刷新时间：%w", err))
	}
	if err := refreshDatabase(ctx, paths.faviconDatabase()); err != nil {
		result.Warnings = append(result.Warnings, fmt.Errorf("favicon 刷新失败，将使用已有缓存或 Chrome 图标：%w", err))
		return
	}
	result.FaviconsPath = paths.faviconsTarget
}

// acquireRefreshLock 使用 O_EXCL 在不同查询进程之间互斥。锁文件超过阈值后
// 视为异常退出遗留；最多清理并重试一次，不进行常驻轮询。
func acquireRefreshLock(path string) (func(), error) {
	for attempt := 0; attempt < 2; attempt++ {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			_, writeErr := fmt.Fprintf(file, "%d\n", os.Getpid())
			closeErr := file.Close()
			if writeErr != nil {
				os.Remove(path)
				return nil, fmt.Errorf("无法写入刷新锁：%w", writeErr)
			}
			if closeErr != nil {
				os.Remove(path)
				return nil, fmt.Errorf("无法关闭刷新锁：%w", closeErr)
			}
			return func() { _ = os.Remove(path) }, nil
		}
		if !os.IsExist(err) {
			return nil, fmt.Errorf("无法创建刷新锁：%w", err)
		}

		info, statErr := os.Stat(path)
		if statErr == nil && time.Since(info.ModTime()) > staleRefreshLockAge {
			if removeErr := os.Remove(path); removeErr == nil {
				continue
			}
		}
		return nil, fmt.Errorf("%w：%s", ErrRefreshInProgress, path)
	}
	return nil, fmt.Errorf("%w：%s", ErrRefreshInProgress, path)
}
