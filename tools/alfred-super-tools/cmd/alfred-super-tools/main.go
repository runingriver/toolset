package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	_ "time/tzdata"

	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/alfred"
	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/catalog"
	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/framework"
)

func main() {
	registry := catalog.New()
	items := dispatch(context.Background(), registry, os.Args[1:])
	if err := alfred.Write(os.Stdout, items); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func dispatch(ctx context.Context, registry *framework.Registry, args []string) []alfred.Item {
	if len(args) == 0 {
		return []alfred.Item{alfred.ErrorItem(
			"❌ 缺少工具名称",
			"可用工具："+strings.Join(registry.Names(), "、"),
		)}
	}

	tool, ok := registry.Get(args[0])
	if !ok {
		return []alfred.Item{alfred.ErrorItem(
			"❌ 未知工具："+args[0],
			"可用工具："+strings.Join(registry.Names(), "、"),
		)}
	}
	spec := tool.Spec()

	runtime := framework.Runtime{
		Now:       time.Now,
		Getenv:    os.Getenv,
		LocalZone: time.Local,
	}
	query := strings.TrimSpace(strings.Join(args[1:], " "))
	items, err := tool.Run(ctx, runtime, query)
	if err != nil {
		return withDefaultIcon([]alfred.Item{alfred.ErrorItem("❌ 执行失败", err.Error())}, spec.Icon)
	}
	if len(items) == 0 {
		return withDefaultIcon([]alfred.Item{alfred.ErrorItem("❔ 没有可展示的结果", "请检查输入或工具配置")}, spec.Icon)
	}
	return withDefaultIcon(items, spec.Icon)
}

func withDefaultIcon(items []alfred.Item, path string) []alfred.Item {
	if path == "" {
		return items
	}
	for index := range items {
		if items[index].Icon == nil {
			items[index].Icon = &alfred.Icon{Path: path}
		}
	}
	return items
}
