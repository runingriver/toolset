# Toolset 仓库协作指南

仓库内各工具独立维护。先读目标工具的 README，检查工作区已有改动，验证范围以受影响的工具为主。

## Chrome 扩展

- 设计、开发、排查或发布 Chrome 扩展时，先读 [.agents/skills/chrome-extensions/SKILL.md](.agents/skills/chrome-extensions/SKILL.md)，按需查阅其中的 references。涉及 HTML、CSS、客户端 JS 时，同时读 [.agents/skills/modern-web-guidance/SKILL.md](.agents/skills/modern-web-guidance/SKILL.md)，按其 search → retrieve 流程查询相关指南。
- 两项技能来自 [GoogleChrome/modern-web-guidance](https://github.com/GoogleChrome/modern-web-guidance/tree/f86bda736bdb4cf7391e097b74adb0c2c8b700d0)，以项目快照形式放在 .agents/skills 下。更新时在临时目录安装这两项，审阅差异后同步。不要把技能打进扩展包。
- 使用 Manifest V3，按需申请权限。Chrome API 行为不明确时查阅[官方文档](https://developer.chrome.com/docs/extensions/reference/api)。在顶层注册事件监听器，考虑 service worker 重启和异步读取配置的时序。
- 新建或修改扩展实现时，按 [商店模板](.agents/skills/chrome-extensions/references/webstore/chromewebstore-template.md) 在 manifest.json 同级创建或更新 CHROMEWEBSTORE.md。逐项核实权限用途、数据保存与外部传输，未知信息标为待确认。发布包排除该文件。

## tools/greplogid

- 无构建步骤。background.js 监听请求并提取响应头 x-tt-logid，popup.html、popup.js 和 styles.css 实现 Chrome 侧栏。变更存储结构时兼容已有 urlRules、keywords 和 requests，避免在界面、日志或测试样例中泄露真实查询参数和 LogID。
- 修改后从仓库根目录执行 `node --check tools/greplogid/background.js && node --check tools/greplogid/popup.js`，有新增模块或测试时一并验证。
- 在 chrome://extensions 加载或重新加载 tools/greplogid，点击工具栏图标打开侧栏。用模拟请求检查命中、排除、缺失响应头、规则保存、重启恢复、清空记录和 SimpleLog / Argos 跳转。说明哪些检查已执行，哪些尚未验证。
