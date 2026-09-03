# Toolset 仓库结构设计

## 设计目标

本仓库要长期容纳不同交付形态的个人工具，例如：

- Web 页面或 Web 服务；
- Chrome 浏览器扩展；
- Alfred Workflow；
- CLI、脚本和桌面辅助工具。

这些形态可能同时出现在同一个工具中，因此仓库以“工具”作为边界，而不是建立互斥的 `web/`、`chrome/`、`alfred/` 一级目录。

## 目录约定

```text
tools/<tool-slug>/
├── README.md             # 用途、运行方法、权限及数据安全说明
├── src/ 或现有源码结构    # 由工具自身技术栈决定
├── manifest.json         # Chrome 扩展需要时提供
├── _workflow/            # Alfred Workflow 需要时提供
└── Makefile 等            # 工具自己的构建入口
```

一个工具应满足：

1. 可以从自己的目录独立理解、构建和发布；
2. 不依赖仓库外的相对路径；
3. 密钥通过环境变量或本机配置注入；
4. 生成物不进入 Git，发布物优先由 Release 或 CI 产出；
5. README 明确支持的平台、运行时和所需权限。
## 新增工具

新增工具时只需：

1. 创建 `tools/<tool-slug>`；
2. 补齐工具自己的 README；
3. 将工具加入根 README 的索引表；
4. 如果是新的 Go module，将路径加入根目录 `go.work`；
5. 只有需要跨工具协作时，才增加根级脚本或 CI。

## 共享代码

暂不创建 `packages/` 或 `libs/`。单一消费者的抽象会增加迁移和版本耦合；当相同代码已有至少两个稳定消费者，再提取到 `packages/<name>`，并明确兼容性与负责人。

## 发布边界

monorepo 不代表统一发布。每个工具独立版本、独立构建、独立产物：

- Chrome 扩展发布 ZIP 或商店包；
- Alfred Workflow 发布 `.alfredworkflow`；
- Web/CLI 工具发布对应二进制或部署产物。

根目录只负责索引、协作规则和必要的跨工具自动化。
