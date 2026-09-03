// Package framework 定义超级效率中所有工具共享的运行契约。
package framework

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/alfred"
)

// ArgumentMode 描述 Alfred 关键字是否接受参数。
type ArgumentMode int

const (
	NoArgument ArgumentMode = iota
	OptionalArgument
)

// Variable 定义需要写入 Workflow 配置的环境变量。
type Variable struct {
	Name    string
	Default string
	Secret  bool
}

// Spec 是运行时分发和 Workflow 生成共用的工具元数据。
type Spec struct {
	Name            string
	Keyword         string
	Title           string
	Subtitle        string
	RunningSubtitle string
	Icon            string
	ArgumentMode    ArgumentMode
	Variables       []Variable
}

// Runtime 封装依赖系统状态的能力，工具本身无需直接访问全局变量。
type Runtime struct {
	Now       func() time.Time
	Getenv    func(string) string
	LocalZone *time.Location
}

// Tool 是每个 Alfred 工具需要实现的最小接口。
type Tool interface {
	Spec() Spec
	Run(ctx context.Context, runtime Runtime, query string) ([]alfred.Item, error)
}

// Registry 统一保存工具，并提供稳定顺序供 Workflow 生成器使用。
type Registry struct {
	tools map[string]Tool
	order []string
}

func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Tool)}
}

// Register 注册工具。名称或关键字重复会直接失败，避免生成不可用的 Workflow。
func (registry *Registry) Register(tool Tool) error {
	spec := tool.Spec()
	if spec.Name == "" || spec.Keyword == "" {
		return fmt.Errorf("工具名称和关键字不能为空")
	}
	if _, exists := registry.tools[spec.Name]; exists {
		return fmt.Errorf("工具名称 %q 重复", spec.Name)
	}
	for _, registered := range registry.tools {
		if registered.Spec().Keyword == spec.Keyword {
			return fmt.Errorf("工具关键字 %q 重复", spec.Keyword)
		}
	}
	registry.tools[spec.Name] = tool
	registry.order = append(registry.order, spec.Name)
	return nil
}

// MustRegister 将注册错误提升为启动期错误，禁止带错误元数据继续运行。
func (registry *Registry) MustRegister(tool Tool) {
	if err := registry.Register(tool); err != nil {
		panic(err)
	}
}

func (registry *Registry) Get(name string) (Tool, bool) {
	tool, ok := registry.tools[name]
	return tool, ok
}

func (registry *Registry) Tools() []Tool {
	tools := make([]Tool, 0, len(registry.order))
	for _, name := range registry.order {
		tools = append(tools, registry.tools[name])
	}
	return tools
}

func (registry *Registry) Names() []string {
	names := append([]string(nil), registry.order...)
	sort.Strings(names)
	return names
}
