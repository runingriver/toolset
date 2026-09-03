package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"

	"github.com/runingriver/toolset/tools/alfred-chrome-history/history"
)

const (
	refreshCommand        = "--refresh-snapshots"
	backgroundRefreshWait = 3 * time.Second
)

func isSnapshotRefreshInvocation(args []string) bool {
	return len(args) > 1 && args[1] == refreshCommand
}

// runSnapshotRefresh 在独立的一次性进程中执行刷新。刷新锁负责合并多个
// Script Filter 查询几乎同时发起的请求。
func runSnapshotRefresh(args []string) error {
	flags := flag.NewFlagSet("snapshot-refresh", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	profile := flags.String("profile", "Default", "Chrome Profile")
	cacheDir := flags.String("cache-dir", "", "快照缓存目录")
	includeFavicons := flags.Bool("favicons", true, "是否刷新 favicon")
	faviconTTL := flags.Duration("favicon-ttl", defaultFaviconSnapshotTTL, "favicon 快照刷新间隔")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *cacheDir == "" {
		return fmt.Errorf("后台刷新缺少缓存目录")
	}

	snapshot, err := history.RefreshSnapshot(history.SnapshotConfig{
		Profile:         *profile,
		CacheDir:        *cacheDir,
		FaviconTTL:      *faviconTTL,
		IncludeFavicons: *includeFavicons,
	}, backgroundRefreshWait)
	if errors.Is(err, history.ErrRefreshInProgress) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, warning := range snapshot.Warnings {
		log.Printf("[warning] %v", warning)
	}
	return nil
}

func startSnapshotRefresh(options queryOptions) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("无法定位工作流程序：%w", err)
	}
	command := exec.Command(
		executable,
		refreshCommand,
		"--profile", options.Profile,
		"--cache-dir", options.CacheDir,
		"--favicons="+strconv.FormatBool(options.EnableFavicons),
		"--favicon-ttl="+options.FaviconSnapshotTTL.String(),
	)
	// Alfred 会在输入变化时终止上一轮 Script Filter。新会话让一次性刷新进程
	// 独立完成；它仍受三秒超时和跨进程刷新锁约束，并不是常驻服务。
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := command.Start(); err != nil {
		return fmt.Errorf("无法启动后台快照刷新：%w", err)
	}
	if err := command.Process.Release(); err != nil {
		return fmt.Errorf("无法释放后台刷新进程：%w", err)
	}
	return nil
}
