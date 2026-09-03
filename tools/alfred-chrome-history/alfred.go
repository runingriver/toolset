package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	aw "github.com/deanishe/awgo"
	"github.com/runingriver/toolset/tools/alfred-chrome-history/history"
)

type workflowOptions struct {
	Profile                   string `env:"CHROME_PROFILE"`
	Limit                     int    `env:"LIMIT"`
	EnableFavicons            bool   `env:"ENABLE_FAVICONS"`
	HistorySnapshotTTLSeconds int    `env:"SNAPSHOT_TTL_SECONDS"`
	FaviconSnapshotTTLDays    int    `env:"FAVICON_SNAPSHOT_TTL_DAYS"`
}

func defaultWorkflowOptions() workflowOptions {
	return workflowOptions{
		Profile:                   "Default",
		Limit:                     50,
		EnableFavicons:            true,
		HistorySnapshotTTLSeconds: int(defaultHistorySnapshotTTL / time.Second),
		FaviconSnapshotTTLDays:    int(defaultFaviconSnapshotTTL / (24 * time.Hour)),
	}
}

func (options workflowOptions) toQueryOptions(query, cacheDir string) queryOptions {
	return queryOptions{
		Profile:            options.Profile,
		Query:              query,
		Limit:              options.Limit,
		EnableFavicons:     options.EnableFavicons,
		CacheDir:            cacheDir,
		HistorySnapshotTTL: historySnapshotTTLFromSeconds(options.HistorySnapshotTTLSeconds),
		FaviconSnapshotTTL: faviconSnapshotTTLFromDays(options.FaviconSnapshotTTLDays),
	}
}

func runWithAlfred(workflow *aw.Workflow) {
	options := defaultWorkflowOptions()
	config := aw.NewConfig()
	if err := config.To(&options); err != nil {
		sendError(workflow, "工作流配置无效", err)
		return
	}

	query := strings.TrimSpace(strings.Join(workflow.Args(), " "))
	if query == "" {
		return
	}
	results, err := queryHistory(options.toQueryOptions(query, workflow.CacheDir()))
	if err != nil {
		if errors.Is(err, history.ErrNoSnapshot) {
			workflow.NewItem("正在初始化 Chrome 历史快照").
				Subtitle(err.Error() + "；后台将继续重试").
				Icon(aw.IconInfo).
				Valid(false)
			workflow.SendFeedback()
			return
		}
		sendError(workflow, "Chrome 历史记录不可用", err)
		return
	}
	if len(results) == 0 {
		workflow.NewItem("没有找到匹配的历史记录").
			Subtitle("尝试减少关键词，或检查拼写和 Chrome Profile 配置").
			Icon(aw.IconInfo).
			Valid(false)
		workflow.SendFeedback()
		return
	}

	for _, result := range results {
		title := strings.TrimSpace(result.Title)
		if title == "" {
			title = result.URL
		}
		item := workflow.NewItem(title).
			UID(stableUID(result.URL)).
			Subtitle(result.URL).
			Arg(result.URL).
			Autocomplete(title).
			Copytext(result.URL).
			Quicklook(result.URL).
			Valid(true)
		if result.IconPath != "" {
			item.Icon(&aw.Icon{Value: result.IconPath})
		} else {
			item.Icon(aw.IconWorkflow)
		}
	}
	workflow.SendFeedback()
}

// Alfred 环境变量以整数保存。边界限制可防止误配置造成高频刷新或快照长期不更新。
func historySnapshotTTLFromSeconds(seconds int) time.Duration {
	if seconds < 15 {
		seconds = 15
	}
	if seconds > 3600 {
		seconds = 3600
	}
	return time.Duration(seconds) * time.Second
}

func faviconSnapshotTTLFromDays(days int) time.Duration {
	if days < 1 {
		days = 1
	}
	if days > 3650 {
		days = 3650
	}
	return time.Duration(days) * 24 * time.Hour
}

func sendError(workflow *aw.Workflow, title string, err error) {
	workflow.NewItem(title).
		Subtitle(err.Error()).
		Icon(aw.IconError).
		Valid(false)
	workflow.SendFeedback()
}

func stableUID(value string) string {
	// URL 的截断哈希足以作为 Alfred 本地结果标识，同时避免 UID 过长。
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:12])
}
