# Diag-SDK 架构对齐收官核查报告

**本地结论**　D1–D3 已由用户验收。D4 按[架构对齐规格第 4 节](Diag-SDK架构对齐与分阶段整改规格-20261220.md)完成本机验证，等待最终签收。数据来自隔离的本机试验台与公开样例，未接入真实设备或生产工程。

## 一、架构与业务边界

| 批次 | 实现与核查依据 |
|---|---|
| [D1 公共底座](../../SDK/.evidence/diag-d1-20261220/README.md) | SDK 负责函数、构造器和实例方法发现，提供受管接口、图框与嵌入配置、统一弹窗。沿用 D1 已验收的 MBSE 兼容性结论。 |
| [D2 后端合流](Batch-D2-验收索引.md) | Diag 利用 SDK 接入工程与解释器，管理接口试跑、审核、发布与版本绑定。Diag 保留诊断调度、缓存、人工待办、回退及纯 Python 生成。重跑目录、锁、事件、文件、授权和包校验。 |
| [D3 设计期](Batch-D3-验收索引.md) | 共用 SDK 工作台、画布及校验入口。重跑目录树、图形化槽位、八类参数、协同锁、受管与直连混合执行、发布与人工处置。 |
| D4 执行回放 | 仅在 Diag 接入 D2 的事件流与附件接口。使用 SDK 只读画布、端口标签和 DsDialog。回放选择、连接、缩放与指针状态均留在视图，未改调度、发布模型或草稿契约。 |

## 二、实测与证据

- [全链路日志](../.local/d4/verify.log)覆盖 Go vet、race 模式 21 个顶层测试与 5 个外部子测试、宿主构建、离线包、vue-tsc、Vite 生产构建与 4 个 Playwright 场景。外部样例为 category-showcase、slot-showcase、composed-basic、desktop-mvc、code-export-standalone。Vite 仍提示主包超过 500 kB。
- [独立交付包](../.local/d4/standalone.zip)在宿主退出且临时宿主、数据库和业务源码撤除后解压运行。串行与限额并行峰值分别为 1 和 2，在线与离线逐到访比对节点、出口和结果。[回退](../.local/d4/rollback-offline.json)进入第 2 代，配置篡改被拒绝。首轮遇到 [Windows 文件占用](../.local/d4/first-run-sharing-violation.log)，验证脚本只对临时宿主的 WinError 32 最多重试 5 秒，仍要求原目录彻底移除。完整复跑通过。首次失败遗留的 `%TEMP%\tmpdnhyxdf0` 单独清理被自动审批策略拒绝，未用于复跑。
- [浏览器专项](../.local/d4/ui.log)对首次 SSE 请求注入断线。包含初次载入共读取 2 次快照，建立流请求 2 次，其他会话答复和终止经事件同步。终态不再重连。连续断线时退避间隔从 1 秒增加到 15 秒。
- 复制试验台发布仅保留水温「是」出口的版本，人工选择「否」得到 `route/no-successor`，无待办。负数测量值触发 `execution/exception`，实测回退重选和无回退点时结束分支。两类状态均核对顶栏、到访表和详情。
- 通过隔离测试工程登记 Python 展示函数，运行已发布流程得到两图和九点曲线。核对换图、缩放、平移、重置，最小值 0.42、最大值 0.56、第 7 点悬停读数 0.56。实际打开 PNG、TXT、CSV 和 [PDF](../.local/d4/preview/pdf.png)，SVG、HTML、XML 仅下载。预览沿用服务端内容与扩展名双重校验。
- 逐条采样冷却回路画布的 SVG 折线路径，检查与四个「是 / 否」文字外框的交集。四组截图均无相交，凭据说明逐行位于弹窗内容区内。

## 三、32 张实景截图

| 场景 | 1440×900 | 1280×800 |
|---|---|---|
| 凭据说明完整换行 | [浅](../.local/d4/01-access-light-1440.png) · [深](../.local/d4/01-access-dark-1440.png) | [浅](../.local/d4/01-access-light-1280.png) · [深](../.local/d4/01-access-dark-1280.png) |
| 中文调用与端口避让 | [浅](../.local/d4/02-calls-light-1440.png) · [深](../.local/d4/02-calls-dark-1440.png) | [浅](../.local/d4/02-calls-light-1280.png) · [深](../.local/d4/02-calls-dark-1280.png) |
| 排查失败 · 分支结束 | [浅](../.local/d4/03-route-light-1440.png) · [深](../.local/d4/03-route-dark-1440.png) | [浅](../.local/d4/03-route-light-1280.png) · [深](../.local/d4/03-route-dark-1280.png) |
| 执行报错 · 回退或结束 | [浅](../.local/d4/04-execution-light-1440.png) · [深](../.local/d4/04-execution-dark-1440.png) | [浅](../.local/d4/04-execution-light-1280.png) · [深](../.local/d4/04-execution-dark-1280.png) |
| 附件预览与下载 | [浅](../.local/d4/05-files-light-1440.png) · [深](../.local/d4/05-files-dark-1440.png) | [浅](../.local/d4/05-files-light-1280.png) · [深](../.local/d4/05-files-dark-1280.png) |
| 多图切换 | [浅](../.local/d4/06-gallery-light-1440.png) · [深](../.local/d4/06-gallery-dark-1440.png) | [浅](../.local/d4/06-gallery-light-1280.png) · [深](../.local/d4/06-gallery-dark-1280.png) |
| 独立看图与平移 | [浅](../.local/d4/07-zoom-light-1440.png) · [深](../.local/d4/07-zoom-dark-1440.png) | [浅](../.local/d4/07-zoom-light-1280.png) · [深](../.local/d4/07-zoom-dark-1280.png) |
| 曲线刻度与悬停读数 | [浅](../.local/d4/08-curve-light-1440.png) · [深](../.local/d4/08-curve-dark-1440.png) | [浅](../.local/d4/08-curve-light-1280.png) · [深](../.local/d4/08-curve-dark-1280.png) |

## 四、变更与复验

[变更核对](../.local/d4/changes.log)以本批开始前的 Git 已跟踪和非忽略文件为范围。SDK 651 个文件、旧 Diag 188 个文件内容均未变动。本批未重跑 SDK 独立全量套件。

- 回放与弹窗涉及 `web/src/Instance.vue`、`runEvents.ts`、`ReadingPlot.vue`、`ResultImages.vue`、`Access.vue`、`app.css`。
- 验证涉及 `web/d4.mjs`、`web/playwright.config.mjs`、`web/check.mjs`、`web/d3.mjs`、`tools/check_offline.py`。旧场景的新截图写入 [regression](../.local/d4/regression/)，未覆盖 D2、D3 原始证据。

在 Diag 根目录执行以下命令。第一条只读检查 [D4 归档](../.local/d4/)。后两条会重新运行全链路并刷新本批证据。

```powershell
python -X utf8 -B .local/d4/check.py
$env:DIAG_EVIDENCE = 'd4'
.\verify.ps1 -Examples H:\code\Diag\examples
```
