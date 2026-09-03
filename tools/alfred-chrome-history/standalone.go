package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// runStandalone 提供不依赖 Alfred UI 的诊断入口，输出评分、标题和 URL。
func runStandalone() error {
	profile := os.Getenv("CHROME_PROFILE")
	limit := 50
	enableFavicons := false
	historySnapshotTTL := defaultHistorySnapshotTTL
	faviconSnapshotTTL := defaultFaviconSnapshotTTL
	flag.StringVar(&profile, "profile", profile, "Chrome Profile 目录名称或绝对路径")
	flag.IntVar(&limit, "limit", limit, "最多返回多少条结果")
	flag.BoolVar(&enableFavicons, "favicons", enableFavicons, "解析并缓存 favicon")
	flag.DurationVar(&historySnapshotTTL, "snapshot-ttl", historySnapshotTTL, "History 快照刷新间隔")
	flag.DurationVar(&faviconSnapshotTTL, "favicon-snapshot-ttl", faviconSnapshotTTL, "favicon 快照刷新间隔")
	flag.Parse()

	query := strings.TrimSpace(strings.Join(flag.Args(), " "))
	if query == "" {
		return fmt.Errorf("请输入搜索关键词")
	}
	cacheDir, err := defaultCacheDir()
	if err != nil {
		return err
	}
	results, err := queryHistory(queryOptions{
		Profile:            profile,
		Query:              query,
		Limit:              limit,
		EnableFavicons:     enableFavicons,
		CacheDir:            cacheDir,
		HistorySnapshotTTL: historySnapshotTTL,
		FaviconSnapshotTTL: faviconSnapshotTTL,
	})
	if err != nil {
		return err
	}

	for _, result := range results {
		fmt.Printf("%.1f\t%s\t%s\n", result.Score, result.Title, result.URL)
	}
	return nil
}
