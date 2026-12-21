# Diag 工程契约

- 以 docs/Diag-SDK架构对齐与分阶段整改规格-20261220.md 和用户已验收批次为准。每批交付后等待验收。不得提前启动下一批。
- Go 宿主通过 go.mod 引用相邻 SDK。优先使用公开的 catalog、studiocatalog、studiobridge、runstate、target 和 packaging。业务扩展仅放在 Diag，未经授权不得修改 SDK、冻结证据或旧工程。外部样例仅作公开契约测试。
- Vue 与 TypeScript 使用 pnpm，通过 prepare.ps1 同步 SDK 包。保留共用工作台与画布。持久化草稿严禁混入运行现场、探针及凭据。
- 本地数据按事务提交，文件按内容摘要存储。工程接入和源码导出分别授权。离线包只依赖 Python 和已声明业务依赖，不携带宿主程序。修改槽位或调度时联验在线与离线。
- 执行 ./verify.ps1 -Examples H:/code/Diag/examples 复验。单独运行 Go 前先点入 tools/go-env.ps1。仅格式化改动文件，不自动提交或推送。
