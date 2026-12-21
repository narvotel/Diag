# Batch D3 设计期工作台验收索引

验收范围为 Diag 设计页、流程库、工程接口工作台、SDK 弹窗和附件控件。使用 D1 公开扩展与 D2 写入契约。执行回放页仅替换终止确认及共用输入组件，未实施 D4 的回放、图表或 SSE 界面。

## 实测入口

本机归档为 [Diag/.local/d3](../.local/d3/)。下表每组列出浅色与深色实景，主页面另有同名前缀的 1280×720 版。弹窗以 1440×900 截取。

| 场景 | 浅色 | 深色 |
|---|---|---|
| 流程库与目录筛选 | [流程库](../.local/d3/01-library-light-1440.png) | [流程库](../.local/d3/01-library-dark-1440.png) |
| 目录输入弹窗 | [新建目录](../.local/d3/02-dialog-light.png) | [新建目录](../.local/d3/02-dialog-dark.png) |
| 管理与审核凭据 | [凭据设置](../.local/d3/03-access-light.png) | [凭据设置](../.local/d3/03-access-dark.png) |
| 工程管理与在线探测 | [接口目录](../.local/d3/04-projects-light-1440.png) | [接口目录](../.local/d3/04-projects-dark-1440.png) |
| 受管封装及试跑输入 | [端口映射](../.local/d3/05-wrap-light-1440.png) | [端口映射](../.local/d3/05-wrap-dark-1440.png) |
| 独立审核 | [复核](../.local/d3/06-review-light-1440.png) | [复核](../.local/d3/06-review-dark-1440.png) |
| 无凭据作者 | [发布目录](../.local/d3/07-public-light-1440.png) | [发布目录](../.local/d3/07-public-dark-1440.png) |
| 开始节点参数与构造器 | [受管接口](../.local/d3/08-constructor-light-1440.png) | [受管接口](../.local/d3/08-constructor-dark-1440.png) |
| 诊断图框与槽位实参 | [判定](../.local/d3/09-slots-light-1280.png) | [判定](../.local/d3/09-slots-dark-1280.png) |
| 第二会话只读与接管 | [编辑锁](../.local/d3/10-locked-light-1440.png) | [编辑锁](../.local/d3/10-locked-dark-1440.png) |

## 交互与边界

- 进入设计页不写入。首次修改先检出，停止编辑 2 秒后自动暂存。「保存」保留工作副本，「提交」通过检查后释放锁。另一会话只读，管理员可代存或丢弃。冲突时可先导出本地副本。
- 通过 SDK WorkbenchShell 的 diagramFrame 与 embeddedOptions 设置图框、工具栏、图元和底栏。图校验、命令历史及原生草稿继续由 SDK 承接。参数值、复合成员、实参来源与路径均使用控件编辑。
- 新增只读 GET /api/directory 和按工程、模块及授权符号查询的签名接口。普通作者只见公开类型、形参、必填与默认值存在标志。流程响应新增当前会话持锁标志 Mine，不返回锁密钥。管理或审核请求按用途附带各自的凭据。
- 受管接口使用 D2 版本契约，已登记版本通过「编辑新版」建立新版本，退回项可「编辑重提」。试跑使用真实 Python。凭据保存在 sessionStorage，关闭标签页或留空保存可清除。
- 复验流程在本地独立工作区登记、探测、封装和试跑构造器，经独立审核后发布。普通作者将受管构造器与直连判定组合，切换槽位并重新打开，现场验证阈值 78。未对真实客户工程或组织身份系统作现场签收。

## 复验命令与文件

在 Diag 根目录运行下列 PowerShell 命令。重新执行会更新 D3 本机日志和测试截图。

```powershell
$env:DIAG_EVIDENCE = 'd3'
.\verify.ps1 -Examples H:\code\Diag\examples *> .local/d3/verify.log
if ($LASTEXITCODE) { throw 'verify failed' }
'PASS verify.ps1' | Add-Content .local/d3/verify.log
python -X utf8 -B .local/d3/check.py
```

- [全量日志](../.local/d3/verify.log) 包含 Go vet 后的竞态测试、外部样例、离线执行、vue-tsc、Vite 及 Chrome 测试。Vite 提示主包大于 500 kB。
- [只读核对](../.local/d3/check.py) 检查原生弹窗、文件输入、脆弱 CSS、截图分辨率、源码变动范围和独立包摘要。[结果与变更清单](../.local/d3/check.log)
- [浏览器专项](../web/d3.mjs) 与 [原有回归](../web/check.mjs)。[权限与持锁专项](../directory_test.go)
- [修复前对照](../.local/d3/before-signature-wait.log) 记录签名加载期间阈值误存文本的问题。修复后先核对形参再呈现实参输入，专项断言数值控件及正式调用结果。
