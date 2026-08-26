基于 Go 实现的 PigFlow 项目，一款长输管道清管联控服务，负责清管器运行、阀室隔离、压力控制、跟踪证据与恢复状态。

运行 `go run ./cmd/pigflow` 后访问 `/healthz`、`/api/operations`、`/api/equipment`、`/api/interlocks` 和 `/api/incidents`。
