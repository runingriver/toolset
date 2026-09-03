// Package catalog 是所有超级效率工具的唯一注册入口。
package catalog

import (
	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/framework"
	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/tools/otp"
	timestamptool "github.com/runingriver/toolset/tools/alfred-super-tools/internal/tools/timestamp"
)

func New() *framework.Registry {
	registry := framework.NewRegistry()
	registry.MustRegister(otp.New())
	registry.MustRegister(timestamptool.New())
	return registry
}
