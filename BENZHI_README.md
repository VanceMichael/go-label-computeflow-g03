# BENZHI_README

## 项目说明

- 项目：VanceMichael/go-label-computeflow-g03
- 项目用途：ComputeFlow is a Go backend for operating a regional compute bank and compute marketplace. It models demand waves, three-stage resource attestation, compute jobs and pools, risk checks, emergency response, inter-agency notifications, capacity snapshots and audit history.
- Go 工具链：`golang:1.24`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-175-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-175-arm64 linux/arm64
docker run -it benzhi-task-175-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-175-arm64:latest
```

## 题目验证命令

1. 预期退出码 1：`go test ./internal/storage/sqlite -run '^TestResourceGraphCreationIsAtomic$' -count=1`
