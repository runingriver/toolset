# 超级效率

`alfred-super-tools` 是一个统一构建、统一发布的 Alfred Workflow。项目参考原
Python `supertool` 的工具分发方式，以 Go 重新实现，并把每个能力作为可注册工具
纳入同一个 Workflow。

当前版本包含：

| 关键字 | 功能 |
| --- | --- |
| `otp` | 为多个命名账户生成 6 位 TOTP 验证码 |
| `ts` | 在时间表达式、Unix 时间戳和多时区时间之间转换 |

两个能力共享同一个运行入口、配置域和发布包，不提供独立 Workflow 或独立
二进制。

## 环境要求

- macOS arm64 或 amd64
- Alfred 4.8 或更高版本，并启用 Powerpack
- Go 1.20 或更高版本（仅构建时需要）
- macOS 自带的 `plutil`、`file`、`zip` 和 `open`

安装后的 Workflow 不依赖 Go、Python 或其他解释器。

## 构建与安装

在当前目录执行：

```bash
make dist
```

构建会同时生成 darwin/arm64 和 darwin/amd64 二进制，并输出：

```text
dist/Alfred-Super-Tools.alfredworkflow
```

直接构建并打开安装包：

```bash
make install
```

其他入口：

```bash
make build   # 生成 build/package，不创建发布包
make verify  # 构建后校验 plist、脚本权限和二进制架构
make clean   # 删除 build 和 dist
```

`build/`、`dist/` 和 `.alfredworkflow` 都是生成物，不提交到 Git。

## OTP

在 Alfred Workflow Environment Variables 中配置：

```text
OTP_SECRET=cloud-shell:JBSWY3DPEHPK3P,prod:KRSXG5DSNFXGOIDB
```

规则：

- 每项必须使用 `key:secret`，多项用英文逗号分隔；不兼容只有 Secret 的旧格式。
- `key` 不能为空或重复，且不能包含冒号和逗号。
- Secret 使用 Base32；解析时忽略空白，兼容大小写和末尾 padding。
- 每个账户独立生成或报错，一个错误账户不会阻断其他账户。
- 结果标题展示 `key: 验证码`，按下 Enter 只复制 6 位验证码。
- Secret 不会出现在 Alfred 结果、程序日志或错误信息中。

输入 `otp` 即可生成验证码。算法保持原工具的默认参数：SHA-1、6 位数字、
30 秒周期。

## 时间戳

输入 `ts` 显示当前时间的秒、毫秒和微秒时间戳。其他常见用法：

```text
ts 1664679405
ts 1664679405000
ts 20260505
ts 20260505123045
ts 2026-05-05 12:30:45
ts 2026年5月5日 12点30分
ts 明天 9点
ts next friday at 18:00
ts 3天前
ts in 30 minutes
ts 1664679405 +1d
ts 2026-01-31 +1M
ts 2026-05-05 12:00 Asia/Shanghai
```

### 解析顺序

时间解析不是无约束猜测，而是按固定优先级执行：

1. 识别末尾的 `+/-` 偏移；
2. 将合法的 8、12、14 位纯数字优先识别为 `yyyyMMdd`、
   `yyyyMMddHHmm`、`yyyyMMddHHmmss`；
3. 其余纯数字按位数识别为秒、毫秒、微秒或纳秒时间戳；
4. 识别中文日期、当天时间、今天/昨天/明天等确定表达式；
5. 使用 `dateparse` 识别常见绝对日期格式；
6. 使用 `when` 识别完整的中英文自然语言时间表达式。

自然语言解析只接受整个输入都是时间表达式，不会从任意长文本中静默抽取一个
日期。`3/4/2026` 这类月/日有歧义的格式会直接报错，建议改为 `2026-03-04`。

### 时间偏移

支持的单位区分大小写：

| 单位 | 含义 |
| --- | --- |
| `Y` | 年 |
| `M` | 月 |
| `d` | 天 |
| `h` | 小时 |
| `m` | 分钟 |
| `s` | 秒 |

省略基准时间时以当前时间为准，例如 `ts +3h`。月份和年份采用月底截断语义：
`2026-01-31 +1M` 得到 `2026-02-28`，不会滚动到三月。

### 输出格式和时区

保留原 Workflow 的环境变量：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `SUPER_TIMESTAMP_FORMAT` | `%Y-%m-%d %H:%M:%S` | Python `strftime` 风格输出格式 |
| `SUPER_TIMESTAMP_TIMEZONE` | `EST,UTC,Asia/Shanghai` | 时间戳输入时额外展示的时区，按配置顺序输出 |

格式支持 `%Y`、`%m`、`%d`、`%H`、`%M`、`%S`、`%f`、`%z`、
`%Z` 和 `%%`。时区名称使用 IANA Time Zone Database 形式；无效时区会单独
报错，不影响其他时区。

## 架构

```text
cmd/alfred-super-tools/  # 唯一运行入口
cmd/workflowgen/         # 根据 Registry 生成 info.plist
internal/alfred/         # Alfred Script Filter JSON 模型
internal/framework/      # Tool、Spec、Runtime 和 Registry
internal/catalog/        # 所有工具的唯一注册入口
internal/tools/otp/      # OTP 领域逻辑
internal/tools/timestamp/# 时间解析与输出逻辑
internal/workflow/       # Workflow 图和 plist 生成逻辑
_workflow/assets/        # Workflow 总图标和各工具结果图标
_workflow/run.sh         # 按 CPU 架构选择二进制
```

运行时分发和 Workflow 生成器共用 `Tool.Spec()` 元数据。这样工具名称、关键字、
参数模式、图标和环境变量只有一个事实来源。所有工具由同一入口分发，并连接到
同一个复制动作。

## 新增工具

1. 在 `internal/tools/<name>` 实现 `framework.Tool`；
2. 在 `Tool.Spec()` 声明关键字、参数模式、图标和环境变量；
3. 在 `internal/catalog/catalog.go` 注册工具；
4. 如果使用新图标，将资源加入 `_workflow/assets` 并纳入 Makefile 的打包步骤；
5. 执行 `make dist`，验证完整 Workflow。

生成器会自动创建 Script Filter 节点、环境变量和复制连接，无需手工修改
`info.plist`。新增能力仍随 `alfred-super-tools` 统一构建发布；只有需要非复制类
Alfred 动作时，才需要扩展 Workflow 生成模型。

## 与原 Python 版本的差异

- 不再嵌入 Python 环境或运行时安装依赖。
- 修正超长时间戳按字符串长度截断的问题，按秒/毫秒/微秒/纳秒精度换算。
  纳秒只作为输入精度兼容，不再生成纳秒输出项。
- 时区输出保持配置顺序；单个错误时区不再导致整个查询失败。
- OTP 改用明确的 `key:secret` 配置，并对每个 key 独立报告错误。
- 不再接受任意文本中的模糊日期片段，避免返回看似成功但含义错误的结果。

## 开源依赖

- [`github.com/araddon/dateparse`](https://github.com/araddon/dateparse)，MIT License
- [`github.com/olebedev/when`](https://github.com/olebedev/when)，Apache License 2.0

发布包同时包含以上依赖及其运行时依赖的许可证文本。

项目实现参考的原 Python `supertool` 使用 MIT License，版权归原作者所有。
