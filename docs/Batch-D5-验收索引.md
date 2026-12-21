# Batch D5 已发布业务接口画布图元化验收索引

2026-12-21　本地验证通过，等待人工验收。依据[第 2、3 节](Batch-D5-已发布接口画布图元化规格-20261221.md)。使用本机独立检修试验台、测试身份和临时工程，未接入现场设备。

## 核查结果

| 范围 | 实测与证据 |
|---|---|
| 受管发布 | 在真实 Chrome 中以管理员身份封装、试跑，换独立凭据审批，再由管理员发布。构造器未声明槽位，按类型推断为构造。实例方法显式选拉取。展示类型五选项、判定推断和非法组合见 [Go 专项](../.local/d5/go-focus.log)与[完整复验](../.local/d5/verify.log)。 |
| 公开目录 | [受管投影](../.local/d5/directory.json)显示版本、工程、形态、对象句柄及公开端口。只从已发布公开输入恢复允许填入的默认值，不拿试跑样本补必填项。授权直连目录保持原边界。 |
| SDK 图元 | 设计页复用 WorkbenchShell、FlowEditorView、allDefinitions 和 insertDefinition。新发布、撤权通过同源标签页通知刷新，重新进入设计页或窗口恢复焦点也重新核对。验证基础与工程已发布作用域、中文名称、工程、版本检索和悬停提示。 |
| 插入与协同 | 拖放、点击、端口接续统一生成标准排查节点。试验台验证唯一构造器随同接续边一步撤销、重做。单独挂载构造器只更新开始节点，同名时保留作者已改的 88。初次修改自动取锁和暂存，核对 [Working](../.local/d5/working.json) 与[提交后的 Head](../.local/d5/head.json)，不保存目录或运行现场。 |
| 边界与规则 | 9 类节点 81 对规则由 Go 穷举。Chrome 实测排查直连问题解决被拒、构造器不可作下游、非法源插入不改变模型。缺失、多候选、异工程同名均不借用，缺开始节点时只创建一个，撤权后当前图元消失。见[专项边界日志](../.local/d5/edges.log)。 |
| 在线与独立包 | 从图元创建节点后填写说明与连线，受管对象读取 82 ℃，授权直连判定上限 75 ℃，进入「是」分支，确认处置后已解决。下载[纯 Python 包](../.local/d5/palette.zip)，浏览器宿主退出后在全新目录再执行一次。[在线](../.local/d5/online.json)与[离线](../.local/d5/offline.json)同修订，5 次到访的节点、类型、出口、状态、结果一致。见[停服后复验](../.local/d5/independent.log)。 |

## 全量门禁

[verify.ps1 完整日志](../.local/d5/verify.log)中 Go vet 通过，race 通过 23 个顶层测试和 5 个外部样例子测试，无跳过。样例包括 category-showcase、slot-showcase、composed-basic、desktop-mvc、code-export-standalone。通用离线包串行、并行、回退和篡改阻断通过。vue-tsc、Vite 和 6 个 Playwright 场景均通过。Vite 仍提示主包超过 500 kB。

[只读复核](../.local/d5/check.log)覆盖静态约束、截图、日志与文件摘要。[变更核对](../.local/d5/changes.log)按 Git 跟踪及非忽略文件计，SDK 651 个、旧 Diag 188 个文件保持不变。完整回归前后，D2–D4 既有 169 个证据文件内容一致。本次旧场景截图单独进入 [regression](../.local/d5/regression/)。

## 实景截图

| 场景 | 1440×900 | 1280×800 |
|---|---|---|
| 封装与默认槽位 | [浅色](../.local/d5/01-role-light-1440.png) · [深色](../.local/d5/01-role-dark-1440.png) | [浅色](../.local/d5/01-role-light-1280.png) · [深色](../.local/d5/01-role-dark-1280.png) |
| 原生图元分组 | [浅色](../.local/d5/02-groups-light-1440.png) · [深色](../.local/d5/02-groups-dark-1440.png) | [浅色](../.local/d5/02-groups-light-1280.png) · [深色](../.local/d5/02-groups-dark-1280.png) |
| 工程已发布筛选 | [浅色](../.local/d5/03-published-light-1440.png) · [深色](../.local/d5/03-published-dark-1440.png) | [浅色](../.local/d5/03-published-light-1280.png) · [深色](../.local/d5/03-published-dark-1280.png) |
| 插入与节点摘要 | [浅色](../.local/d5/04-summary-light-1440.png) · [深色](../.local/d5/04-summary-dark-1440.png) | [浅色](../.local/d5/04-summary-light-1280.png) · [深色](../.local/d5/04-summary-dark-1280.png) |
| 接入与公开默认值 | [浅色](../.local/d5/05-arguments-light-1440.png) · [深色](../.local/d5/05-arguments-dark-1440.png) | [浅色](../.local/d5/05-arguments-light-1280.png) · [深色](../.local/d5/05-arguments-dark-1280.png) |
| 挂载至开始节点 | [浅色](../.local/d5/06-constructor-light-1440.png) · [深色](../.local/d5/06-constructor-dark-1440.png) | [浅色](../.local/d5/06-constructor-light-1280.png) · [深色](../.local/d5/06-constructor-dark-1280.png) |
| 同名对象保留已编辑值 | [浅色](../.local/d5/07-duplicate-light-1440.png) · [深色](../.local/d5/07-duplicate-dark-1440.png) | [浅色](../.local/d5/07-duplicate-light-1280.png) · [深色](../.local/d5/07-duplicate-dark-1280.png) |
| 发布 v1 | [浅色](../.local/d5/08-release-light-1440.png) · [深色](../.local/d5/08-release-dark-1440.png) | [浅色](../.local/d5/08-release-light-1280.png) · [深色](../.local/d5/08-release-dark-1280.png) |
| 自动执行与调用记录 | [浅色](../.local/d5/09-result-light-1440.png) · [深色](../.local/d5/09-result-dark-1440.png) | [浅色](../.local/d5/09-result-light-1280.png) · [深色](../.local/d5/09-result-dark-1280.png) |

01–07 是发布接口与设计中的中间状态。排查字段及必选后继待填时，SDK 显示校验提示。08–09 是补齐后的发布与结果。示例按插入顺序摆放，回放中「否」分支的长连线与同排节点重叠，实际路由以到访表和导出的图数据为准。

## 变更文件

- 受管接口与目录涉及 `managed.go`、`directory.go`、`projects.go`。`bridge.py` 补充受管判定在多返回字段中识别唯一布尔判定值，保留原 result 键优先级。
- 设计期涉及 `web/src/` 下的 `palette.ts`、`Design.vue`、`Projects.vue`、`WrapperForm.vue`、`Slots.vue`、`SlotCard.vue`、`ui.ts`、`app.css`。
- 专项与回归涉及 `palette_test.go`、`tools/check_palette.py`、`web/d5.mjs`、`web/playwright.config.mjs`。`web/check.mjs`、`web/d3.mjs`、`web/d4.mjs`、`tools/check_offline.py` 调整验收产物目录，保留既有验证。
- 本文档及本地[证据目录](../.local/d5/)。

在 Diag 根目录执行 `python -X utf8 -B .local/d5/check.py` 可只读复核。重新执行全量验证会刷新 D5 实物和截图，命令如下。

```powershell
$env:DIAG_EVIDENCE = 'd5'
.\verify.ps1 -Examples H:\code\Diag\examples
python -X utf8 -B tools/check_palette.py
```
