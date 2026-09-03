package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/runingriver/toolset/tools/alfred-chrome-history/history"
)

const (
	defaultHistorySnapshotTTL = 120 * time.Second
	defaultFaviconSnapshotTTL = 10 * 24 * time.Hour
)

type queryOptions struct {
	Profile            string
	Query              string
	Limit              int
	EnableFavicons     bool
	CacheDir            string
	HistorySnapshotTTL time.Duration
	FaviconSnapshotTTL time.Duration
}

type queryResult struct {
	history.Entry
	Score    float64
	IconPath string
}

func (options queryOptions) snapshotConfig() history.SnapshotConfig {
	return history.SnapshotConfig{
		Profile:         options.Profile,
		CacheDir:        options.CacheDir,
		HistoryTTL:      options.HistorySnapshotTTL,
		FaviconTTL:      options.FaviconSnapshotTTL,
		IncludeFavicons: options.EnableFavicons,
	}
}

func (options queryOptions) withDefaults() queryOptions {
	if options.HistorySnapshotTTL <= 0 {
		options.HistorySnapshotTTL = defaultHistorySnapshotTTL
	}
	if options.FaviconSnapshotTTL <= 0 {
		options.FaviconSnapshotTTL = defaultFaviconSnapshotTTL
	}
	return options
}

func queryHistory(options queryOptions) ([]queryResult, error) {
	options = options.withDefaults()
	snapshot, err := history.PrepareSnapshot(options.snapshotConfig())
	if err != nil {
		if errors.Is(err, history.ErrNoSnapshot) {
			requestSnapshotRefresh(options)
		}
		return nil, err
	}
	if snapshot.Stale {
		requestSnapshotRefresh(options)
		log.Printf("[info] 使用 last-known-good 快照，生成于 %s", snapshot.CapturedAt.Format(time.RFC3339))
	}
	for _, warning := range snapshot.Warnings {
		log.Printf("[warning] %v", warning)
	}

	historyDatabase, err := history.Open(snapshot.HistoryPath)
	if err != nil {
		return nil, fmt.Errorf("无法打开历史记录快照：%w", err)
	}
	defer historyDatabase.Close()

	matches, err := historyDatabase.Search(options.Query, options.Limit)
	if err != nil {
		return nil, fmt.Errorf("搜索 Chrome 历史记录失败：%w", err)
	}

	faviconDatabase := openFaviconSnapshot(snapshot.FaviconsPath, options.EnableFavicons)
	if faviconDatabase != nil {
		defer faviconDatabase.Close()
	}
	return decorateResults(matches, faviconDatabase, options.CacheDir), nil
}

func requestSnapshotRefresh(options queryOptions) {
	if err := startSnapshotRefresh(options); err != nil {
		log.Printf("[warning] %v", err)
	}
}

// openFaviconSnapshot 将图标数据库视为可选依赖：任何打开错误只记日志，
// 调用方收到 nil 后自然回退到工作流图标。
func openFaviconSnapshot(path string, enabled bool) *history.Favicons {
	if !enabled || path == "" {
		return nil
	}
	database, err := history.OpenFavicons(path)
	if err != nil {
		log.Printf("[warning] 无法打开 favicon 快照：%v", err)
		return nil
	}
	return database
}

// decorateResults 只负责可选的图标增强，不允许 favicon 错误破坏核心搜索结果。
func decorateResults(matches []history.Result, faviconDatabase *history.Favicons, cacheDir string) []queryResult {
	results := make([]queryResult, 0, len(matches))
	faviconErrorLogged := false
	for _, match := range matches {
		result := queryResult{
			Entry: match.Entry,
			Score: match.Score,
		}
		if faviconDatabase != nil {
			iconPath, err := faviconDatabase.CacheIcon(match.URL, cacheDir)
			if err == nil {
				result.IconPath = iconPath
			} else if !errors.Is(err, history.ErrNoFavicon) && !faviconErrorLogged {
				log.Printf("[warning] favicon 已降级：%v", err)
				faviconErrorLogged = true
			}
		}
		results = append(results, result)
	}
	return results
}

func defaultCacheDir() (string, error) {
	if configured := os.Getenv("alfred_workflow_cache"); configured != "" {
		return configured, nil
	}
	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(userCacheDir, "com.hzz.alfred.chrome-history"), nil
}
