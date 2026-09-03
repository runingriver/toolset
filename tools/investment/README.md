# Investment

面向个人价值投资分析的估值工具，当前包含 DCF 和 WACC 计算能力。

## DCF 计算模块
## 概述
一个DCF（自由现金流折现算法）程序：
1. 采用 Golang 实现 DCF 算法部分；股票数据模块预留接口，后续实现。
2. 自由现金流折现算法：
 - 输入参数：fcf 下一年自由现金流，单位：亿。总股本，单位：亿。贴现率：百分比。永续增长率：百分比。一阶段的年数N。未来N年的自由现金流年均增长率：百分比。
 - 输出：按照dcf计算过程输出每一步的结果：
  - 第一步：预测N年的自由现金流
  - 第二步：把这N年自由现金流折现成现值
  - 第三步：计算永续年金价值并把它折现成现值
  - 第四步：计算出企业价值，也就是N年的折现现金流加永续年金的折现值。
  - 第五步：计算每股价值
3. 支持多种交互方式：
 - 支持命令行交互；
 - 支持Web页面；
4. 系统架构设计：
 - 系统架构分两部分：前台展示，后台算法实现；
 - 请适当的加上注释，方便理解和维护；

## 整体说明
- 已在项目中实现完整的自由现金流折现（DCF）程序：后端使用 Golang 编写算法与交互，前端提供 Web 页面展示，亦支持命令行交互。
- 算法输出严格按照您要求的五步流程，包含每一步的数值结果与必要的校验（如 贴现率 > 永续增长率 ）。
- 代码已包含适当中文注释，便于理解与维护；同时附带基础单元测试验证关键逻辑。

## 使用方式
- 命令行交互：
  - 交互式输入： go run ./cmd/dcfcli
  - 使用参数直接计算： ./bin/dcfcli -fcf 10 -shares 100 -r 10 -gp 3 -n 5 -g 8
    - 参数含义： fcf 当前自由现金流（亿）， shares 总股本（亿）， r 贴现率（%）， gp 永续增长率（%）， n 一阶段年数， g 未来 N 年年均增长率（%）
- Web 页面：
  - 启动 Web 服务： go run ./cmd/server
  - 已启动本地服务：打开 http://localhost:8080/ 在浏览器输入参数并查看分步结果
  - 页面包含表单与详细计算过程，易于可视化分析
- 生成可执行文件
    - 生成 CLI 可执行文件： go build -o bin/dcfcli ./cmd/dcfcli
    - 生成 Web 服务可执行文件： go build -o bin/server ./cmd/server
    - 一次生成两者： go build -o bin/dcfcli ./cmd/dcfcli && go build -o bin/server ./cmd/server
- 独立估值面板：`web/dcf+wacc.html` 同时保留 JavaScript 版 DCF 与 WACC 计算。启动 Go Web 服务后可访问 `http://localhost:8080/static/dcf+wacc.html`，也可通过静态文件服务器打开。
## 算法说明

- 输入参数：
  - FCFBase : 当前自由现金流（亿）
  - TotalShares : 总股本（亿）
  - DiscountRatePct : 贴现率（%）
  - PerpetualGrowthPct : 永续增长率（%）
  - Years : 一阶段年数 N
  - AvgGrowthRatePct : 未来 N 年自由现金流年均增长率（%）
- 计算流程（均已实现且可视化输出）：
  - 第一步：预测 N 年自由现金流
    - FCF_t = FCF_{t-1} * (1 + g)
  - 第二步：折现 N 年自由现金流为现值
    - PV_t = FCF_t / (1 + r)^t
  - 第三步：计算永续年金价值并折现至现值
    - TV = FCF_N * (1 + gp) / (r - gp) ， PV_TV = TV / (1 + r)^N
  - 第四步：企业价值
    - FirmValue = Sum(PV_t) + PV_TV
  - 第五步：每股价值
    - PerShare = FirmValue / TotalShares
- 校验与边界：
  - 要求 r > gp ，否则返回错误
  - Years >= 1 ， TotalShares > 0

## 系统架构
- 分层设计：
  - 后台算法实现（Golang）： internal/dcf 包提供纯算法逻辑，独立且可复用
  - 前台展示：
    - 命令行应用： cmd/dcfcli 支持交互与参数两种模式
    - Web 服务：`cmd/server` 提供 HTTP 服务，模板渲染 `web/dcf.html`
    - 独立估值面板：`web/dcf+wacc.html` 保留浏览器端 DCF 与 WACC 计算
- 依赖与实现：
  - 完全使用标准库（ net/http 、 html/template / text/template ），无需额外第三方依赖
  - 模板中提供函数 add 用于便捷地显示年序号

## 关键代码位置

- DCF 核心算法入口： internal/dcf/dcf.go:37 Compute(in Input) (StepResult, error)
- 参数结构体与结果结构体： internal/dcf/dcf.go:10 、 internal/dcf/dcf.go:21
- 预测与折现计算： internal/dcf/dcf.go:58 、 internal/dcf/dcf.go:66
- 永续年金与企业价值： internal/dcf/dcf.go:75 、 internal/dcf/dcf.go:79
- 每股价值： internal/dcf/dcf.go:82
- CLI 交互与输出： cmd/dcfcli/main.go:48 （交互）， cmd/dcfcli/main.go:95 （分步打印）
- Web 服务路由与模板： cmd/server/main.go:26 （路由）， cmd/server/main.go:19 （模板函数）， cmd/server/main.go:46 （计算与渲染）
- 服务端模板：`web/dcf.html`
- 独立估值面板：`web/dcf+wacc.html`

## 验证与质量

- 单元测试： internal/dcf/dcf_test.go 覆盖基础正确性（长度、首年预测、每股价值一致性、异常条件）
- 构建与运行：
  - 运行测试： go test ./... （已通过）
  - 构建 CLI 与服务端： go build -o bin/dcfcli ./cmd/dcfcli && go build -o bin/server ./cmd/server
  - 启动服务： ./bin/server （已启动，预览地址如上）
- 晨星提供的验证：http://www.zhongguosou.com/zonghe/xianjinliu_guzhi.aspx

# WACC 计算模块
根据加权平均资本成本（WACC）的原理，制作一个计算某只股票WACC的Web页面，具体要求如下：
## 页面设计
- Web页面分为上下两个部分：
 - 上面部分是根据用户输入的参数计算WACC；
 - 下面是股票信息展示部分，根据用户输入的股票，查询股票的相关信息，以帮助用户填充WACC计算所需的参数；
 - 下面部分需要分三个Tab，分别是美股、A股、港股的数据展示页。因为美股、A股、港股的数据标准不一样，展示也会有差别；
## WACC 计算部分
- 根据WACC的计算原理，确定需要用户输入哪些参数，需要注意公式中的部分参数也需要进行计算，比如：Cost of Equity，需要使用CAPM模型定，那CAPM模型又需要哪些参数才能算出来；
- 当鼠标聚焦在某个参数的Input框时，下面要展示出这个参数的含义以及解释；


# 股票信息展示模块

- 股票范围包括：美股、A股、港股；所以需要你根据不同的API获取；
- 你需要确定，计算WACC 需要哪些股票信息数据，严谨的考虑从哪里获取；
- 除此之外，你需要展示出每支股票的基本信息，近5年的财报数据（注：只需要年报维度，不需要季度报）；
 - 财报数据，也会因为美股、A股、港股的API不同有区别，主要范展示范围是：营业收入（Revenue）,净利润（Net Income）,毛利率（Gross Margin）,资产负债率（Debt to Asset）,现金类资产占比（Cash / Total Assets）,经营现金流（OCF）,自由现金流（FCF）,ROE（净资产收益率）,ROIC（投入资本回报率）等等；当你获取不到，或者无法通过计算获取时，可以不展示；
 - 基本信息包括：总股本（亿）,PE（市盈率）,PB（市净率）,股息率TTM（%）；

## 数据源凭证

- 仓库中不得保存账号、API Key 或 Token。
- Alpha Vantage Key 使用环境变量 `ALPHA_VANTAGE_API_KEY` 注入。
- Tushare Token 使用环境变量 `TUSHARE_TOKEN` 注入。
- 曾写入本文件的旧凭证应在对应平台吊销并重新生成。

## 需要获取的数据细节
- 目的: 作为价值投资者，为了进行DCF分析，需要获取股票的基础数据和财报数据。其中财报数据主要获取年报数据，用于计算自由现金流。
- 通过财报数据分析公司是否是一家具有持续性高 ROE、低负债、高现金流、且管理层理性可信的“好生意”。
- 注意：A股、港股、美股的报表数据存在差异，请对应处理。
- 基础数据:
  - 股票代码
  - 股票名称
  - 上市日期
  - 上市地点
  - 股票类型
  - 总股本（亿）
  - 股票当前价格（元）
  - PE（市盈率）
  - PB（市净率）
  - 股息率TTM（%）
- 财报数据（年报）:
  - 营业收入（Revenue）
  - 净利润（Net Income）
  - 毛利率（Gross Margin）
  - 资产负债率（Debt to Asset）
  - 现金类资产占比（Cash / Total Assets）
  - 经营现金流（OCF）
  - 自由现金流（FCF）
  - ROE（净资产收益率）
  - ROIC（投入资本回报率）
- 财报数据获取注意事项：
  - 有些指标部分财报中没有，请列出计算其指标的相关指标，比如：部分财报中没有自由现金流，我们可以根据：自由现金流 = 经营现金流 - CAPEX（资本开支），展示出经营现金流和资本开始，进一步计算出自由现金流。
  - 针对上述财报指标的每一项，计算出同比增长率（%）


# 指标理解
- 净利润增长率（Net Income YoY），表达的是“稳定性”，连续 5 年为正，是非常好的信号
- 现金类资产占比（Cash / Total Assets），优秀公司喜欢“囤现金”
- 经营现金流（OCF），最硬核的数据，现金不会造假，经营现金流 > 净利润 → 利润高质量
- ROE（净资产收益率），表达的是“盈利能力”，衡量公司赚钱效率,连续 10 年 ROE >15% → 巴菲特心中的好股
- ROIC（投入资本回报率），表达的是“效率”，ROIC > 10% 长期稳定
