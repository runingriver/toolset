# Toolset

个人自定义工具的 monorepo。仓库按“工具”组织，而不是按语言或交付形态组织；每个工具可以独立包含 Web、Chrome 扩展、Alfred Workflow、CLI 或后台服务。

## 工具目录

| 工具 | 类型 | 说明 |
| --- | --- | --- |
| [`investment`](tools/investment) | Web、CLI | DCF 与 WACC 估值工具 |
| [`alfred-chrome-history`](tools/alfred-chrome-history) | Alfred Workflow | 搜索 Chrome 历史记录 |
| [`alfred-super-tools`](tools/alfred-super-tools) | Alfred Workflow | 统一构建发布的效率工具集合，当前包含 OTP 与时间戳工具 |

## 仓库结构

```text
toolset/
├── tools/                     # 可独立使用、构建和发布的工具
│   ├── investment/
│   └── alfred-chrome-history/
├── docs/                      # monorepo 级设计与协作说明
├── go.work                    # 本仓库中的 Go module 工作区
├── .gitignore                 # 跨工具通用忽略规则
└── README.md                  # 工具索引
```

结构原则及新增工具约定见 [`docs/repository-structure.md`](docs/repository-structure.md)。

## 基本约定

- 每个工具放在 `tools/<slug>`，自行维护 README、依赖、构建和发布配置。
- 工具之间默认不共享代码；只有出现两个以上稳定消费者时，才提取公共包。
- 构建产物、密钥和本机配置不得提交。
- 根目录只放跨工具配置，不为不同技术栈强行提供统一构建命令。
