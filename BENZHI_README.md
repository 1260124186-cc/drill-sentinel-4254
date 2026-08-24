# drill-sentinel-4254 Docker 交付说明

## 项目概览
- Drill Sentinel 是面向应急演练协调团队的 HTTP 服务。它维护演练、参与者、检查点、通知和现场事件，帮助协调员查看准备情况并推进执行阶段。
- Go module: `example.com/drill-sentinel`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/drill-sentinel
```

## Docker 构建

```bash
./build_benzhi_docker.sh drill-sentinel-4254-benzhi linux/amd64
docker run --rm -it drill-sentinel-4254-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `18082`
