# Chrome History Plus

面向 Apple Silicon 和 Alfred 4.8 的 Chrome 历史记录智能搜索工作流。

本项目基于 pasela/alfred-chrome-history 重构，重点解决原项目直接把 Chrome
活动数据库声明为 immutable 的一致性风险，并改进搜索相关度、模糊召回、
URL 去重和 favicon 展示。

## 功能

- 搜索标题、域名和完整 URL
- 多个关键词可无序分布在标题或 URL 中
- 精确结果优先，结果不足时进行有界模糊搜索
- 综合相关度、访问次数、手输次数和最近访问时间排序
- 移除 URL fragment 后去重
- 自动过滤 Chrome 隐藏记录
- 显示并缓存网站 favicon；失败时自动降级
- 支持 Default、Profile 1 等多个 Chrome Profile
- 回车使用 Google Chrome 打开，Option + 回车复制 URL

## 环境要求

- Apple Silicon Mac，当前构建目标为 arm64
- Alfred 4.8 Powerpack
- Google Chrome
- Go 1.20 或更高版本
- Xcode Command Line Tools；SQLite 驱动需要 CGO

安装构建工具：

    xcode-select --install
    brew install go

## 构建与安装

在项目目录执行：

    make dist
    open Chrome-History-Plus.alfredworkflow

Makefile 会明确以 darwin/arm64 构建，并在打包前检查二进制架构。

## 使用

在 Alfred 中输入：

    ch github alfred

关键词不要求相邻，也不要求出现在同一个字段。精确匹配不足时，类似
gthb 这样的缩写或少量拼写偏差也可以召回 GitHub。

## 配置

在 Alfred Preferences → Workflows → Chrome History Plus 右上角的
Workflow Environment Variables 中修改：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| CHROME_PROFILE | Default | Profile 目录名称，也可以填写绝对路径 |
| LIMIT | 50 | 返回数量，程序会限制在 1–200 |
| ENABLE_FAVICONS | true | 是否尝试显示网站图标；失败时自动使用 Chrome 图标 |
| SNAPSHOT_TTL_SECONDS | 120 | 快照刷新间隔，限制在 15–3600 秒 |
| FAVICON_SNAPSHOT_TTL_DAYS | 10 | Favicons 数据库复制尝试间隔，限制在 1–3650 天 |

常见 Profile 名称包括 Default、Profile 1、Profile 2。可以在以下目录查看：

    ~/Library/Application Support/Google/Chrome/

## 代码结构

- `main.go`：识别后台刷新、Alfred 和命令行三种运行入口。
- `alfred.go`：读取 Workflow 配置并生成 Alfred 展示结果。
- `query.go`：编排快照、历史搜索和可选 favicon，不包含排序细节。
- `refresh.go`：启动和执行一次性后台刷新进程。
- `history/snapshot.go`：管理 TTL、last-known-good 生命周期、刷新锁和降级策略。
- `history/snapshot_database.go`：通用 SQLite 备份、文件复制、校验与原子发布管线。
- `history/search.go`：候选召回、URL 去重、相关度评分与确定性排序。
- `history/favicon.go`：从 Favicons 快照提取并缓存图片。
- `profile/profile.go`：解析 Chrome Profile 名称或绝对路径。

## 数据安全与缓存

工作流不会上传浏览记录，也不会修改 Chrome 数据。

History 快照先短暂尝试 SQLite Online Backup API；Chrome 使用独占锁而无法在线备份时，
自动改为复制 SQLite 主文件。该复制不依赖 DELETE、WAL 或特定 journal 文件：WAL
中的未 checkpoint 数据可能暂时不可见，rollback 模式下也可能存在少量事务不一致，
但不会修改 Chrome 原数据库。

History 复制前后会比较源文件的大小和高精度修改时间，发生变化时有限重试。macOS/APFS
优先使用 copy-on-write clone，不支持时自动退回普通流式复制。副本只进行文件头、
schema、关键表和代表性查询检查，避免 `quick_check` 全库扫描带来的额外 I/O。

默认情况下，History 快照在 120 秒后被视为过期。
查询遇到过期快照时会立即使用上一份 last-known-good 结果，同时启动一个一次性后台
进程刷新；同一 Profile 同时最多只有一个刷新任务。进程完成或超时后立即退出，不会
安装或运行常驻服务。新快照通过轻量校验后才会原子替换旧快照，刷新失败不影响搜索。

Favicons 与 History 共用同一套通用快照管线：短暂尝试 SQLite Online Backup，失败后
使用 APFS clone 或普通流式复制，并执行复制稳定性检查、轻量数据库校验和原子替换。
两者只保留业务策略差异：Favicons 默认每 10 天最多尝试刷新一次，间隔可通过
`FAVICON_SNAPSHOT_TTL_DAYS` 调整；尝试无论成功或失败都会记录时间，避免随 History
刷新频繁重试。源文件不存在、刷新失败或副本无法读取时，搜索结果立即使用工作流内置
的 Chrome 图标，不会阻塞或中断历史搜索。

首次运行还没有 last-known-good 快照时，程序会同步尝试初始化。若初始化失败，
Alfred 会提示后台继续尝试；稍后重新查询即可。
缓存文件位于 Alfred 为本工作流分配的缓存目录，新的 Bundle ID
com.hzz.alfred.chrome-history 与原版缓存完全隔离。

从 Favicons 数据库提取成功的图标使用内容寻址缓存。找不到图标、图标格式不兼容或
Favicons 数据库暂时不可用时，只会回退到工作流默认图标，不会中断历史搜索。

## 常见问题

### 提示无法读取 Chrome 历史记录

先确认 CHROME_PROFILE 配置正确。如果错误中包含 Operation not permitted，
请在 macOS 系统设置 → 隐私与安全性中检查 Alfred 的文件访问权限，然后
完全退出并重新打开 Alfred。

### 搜索结果不是刚刚访问的页面

快照默认每 120 秒按需刷新，而且刷新发生在后台；触发刷新时的当前查询仍会使用
上一份快照。因此刚访问的页面通常会在下一次快照成功后出现。可以减小
SNAPSHOT_TTL_SECONDS，但不建议低于默认值，否则会增加锁竞争和进程启动次数。

### 不需要网站图标

将 ENABLE_FAVICONS 设置为 false。这样不会创建 Favicons 快照，也不会进行
图标查询。

## 范围

当前版本只面向 Apple Silicon、Alfred 4.8 和 Google Chrome。暂不提供
Intel/Universal Binary、签名、公证、自动更新或其他 Chromium 浏览器支持。

## 致谢与许可

本项目衍生自 pasela/alfred-chrome-history，保留 MIT License。
