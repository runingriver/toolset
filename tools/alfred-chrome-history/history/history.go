package history

import (
	"database/sql"
	"time"
)

const (
	historyFileName         = "History"
	faviconsFileName        = "Favicons"
	chromeEpochOffsetSecond = int64(11644473600)
)

// Entry 是搜索与排序所需的最小 Chrome 历史记录。
type Entry struct {
	ID            int
	URL           string
	Title         string
	VisitCount    int
	TypedCount    int
	LastVisitTime time.Time
}

// Result 包含记录及其确定性相关度评分；Score 主要用于命令行诊断。
type Result struct {
	Entry
	Score float64
}

// History 提供对已发布 History 快照的只读访问。
type History struct {
	db *sql.DB
}

// Open 打开 PrepareSnapshot 发布的 History 快照。
func Open(file string) (*History, error) {
	db, err := openSnapshotDatabase(file)
	if err != nil {
		return nil, err
	}
	return &History{db: db}, nil
}

// openSnapshotDatabase 集中约束所有快照的读取方式。immutable=1 只用于已经
// 原子发布且不会原地修改的副本，绝不能用于 Chrome 正在写入的活动数据库。
func openSnapshotDatabase(file string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", snapshotDSN(file))
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// Close 关闭快照连接。
func (h *History) Close() error {
	return h.db.Close()
}

func scanEntry(rows *sql.Rows, entry *Entry) error {
	var chromeTime int64
	if err := rows.Scan(
		&entry.ID,
		&entry.URL,
		&entry.Title,
		&entry.VisitCount,
		&entry.TypedCount,
		&chromeTime,
	); err != nil {
		return err
	}
	entry.LastVisitTime = convertChromeTime(chromeTime)
	return nil
}

func convertChromeTime(microseconds int64) time.Time {
	seconds := microseconds/1000000 - chromeEpochOffsetSecond
	nanoseconds := (microseconds % 1000000) * 1000
	return time.Unix(seconds, nanoseconds)
}
