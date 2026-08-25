# Drill Sentinel

Drill Sentinel 是面向应急演练协调团队的 HTTP 服务。它维护演练、参与者、检查点、通知和现场事件，帮助协调员查看准备情况并推进执行阶段。

## 运行

```bash
go run ./cmd/drill-sentinel
```

默认地址为 `127.0.0.1:18082`，可用 `DRILL_SENTINEL_ADDR` 调整。

## 接口

- `GET /healthz` 返回服务状态。
- `GET /api/drills` 返回演练列表。
- `POST /api/drills` 创建演练。
- `POST /api/drills/{id}/participants` 登记参与者。
- `POST /api/drills/{id}/checkpoints` 增加检查点。
- `POST /api/drills/{id}/start` 启动演练。
- `POST /api/drills/{id}/checkpoints/{checkpointID}/confirm` 确认检查点。

## 测试

```bash
go test ./...
```
