# Toolset

个人工具集合。仓库按面向用户的“交付单元”组织，而不是按编程语言、技术栈或
单个功能组织。

同一交付单元中的能力统一构建、统一版本、统一发布。例如 `otp` 和 `ts` 都属于
`alfred-super-tools`，最终只发布一个 Alfred Workflow，而不是两个独立工具。

## 工具索引

| 交付单元 | 形态 | 当前能力 | 构建或使用入口 |
| --- | --- | --- | --- |
| [`alfred-super-tools`](tools/alfred-super-tools) | Alfred Workflow | TOTP、时间与时间戳转换 | `cd tools/alfred-super-tools && make dist` |
| [`alfred-chrome-history`](tools/alfred-chrome-history) | Alfred Workflow | Chrome 历史记录搜索 | `cd tools/alfred-chrome-history && make dist` |
| [`greplogid`](tools/greplogid) | Chrome 扩展 | 记录请求 LogID 并跳转 Argos | 在 Chrome 中加载该目录 |
| [`investment`](tools/investment) | Web、CLI | DCF 与 WACC 估值 | 见工具 README |

具体依赖、配置、平台限制和安装方法以各交付单元的 README 为准。

## 仓库结构

```text
toolset/
├── tools/
│   ├── alfred-super-tools/     # OTP、时间转换等能力统一发布
│   ├── alfred-chrome-history/  # Chrome 历史记录 Workflow
│   ├── greplogid/              # Chrome 扩展
│   └── investment/             # 估值工具
├── docs/
│   └── repository-structure.md # 目录、边界和扩展原则
├── go.work                     # Go module 的本地工作区
├── .gitignore                  # 跨工具通用忽略规则
└── README.md                   # 仓库入口与工具索引
```

## 构建与发布边界

- `tools/<slug>` 表示一个完整的用户产品或安装包，不要求只包含一种能力。
- 同一安装入口、运行时和配置域下的能力，应放在同一交付单元统一构建发布。
- 只有需要独立安装、独立版本或独立生命周期时，才创建新的 `tools/<slug>`。
- 仓库包含 Alfred Workflow、Chrome 扩展和 Web/CLI 等不同形态，因此不强制用
  一个根命令生成单一产物；每个交付单元提供自己的确定性构建入口。
- `go.work` 只用于本地协调多个 Go module，不改变各交付单元的依赖和发布边界。

更完整的判断规则见 [`docs/repository-structure.md`](docs/repository-structure.md)。

## 通用约定

- README 必须说明用途、平台要求、配置、构建、安装和产物位置。
- 密钥通过环境变量或本机配置注入，不得写入源码、日志或发布包。
- `bin/`、`build/`、`dist/`、`*.alfredworkflow` 等生成物不提交到 Git。
- 工具之间默认不共享代码；出现多个稳定消费者后再提取公共包。
