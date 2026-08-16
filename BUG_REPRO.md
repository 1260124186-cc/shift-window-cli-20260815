# 修复前故障复现（Docker）

## 项目与标准命令

Shift Window CLI 从预约时段 JSON 创建并确认本地内存预约。在仓库根目录可执行以下标准命令：

```sh
go build ./...
go run ./cmd/shiftwindow -input examples/request.json
go test ./...
```

其中 `go test ./...` 会稳定触发本题故障；`go run ./cmd/shiftwindow -input examples/request.json` 正常情况下会输出预约确认 JSON。

## 环境构建与编译

已在 linux/amd64 和 linux/arm64 构建镜像，并在每个平台的容器内执行 `go build ./...`，均成功。

```sh
docker buildx build --platform linux/amd64 --load -t shift-window-cli-20260815-bug-004-base:amd64 -f benzhi.Dockerfile .
docker run --rm --platform linux/amd64 --entrypoint go shift-window-cli-20260815-bug-004-base:amd64 build ./...
docker buildx build --platform linux/arm64 --load -t shift-window-cli-20260815-bug-004-base:arm64 -f benzhi.Dockerfile .
docker run --rm --platform linux/arm64 --entrypoint go shift-window-cli-20260815-bug-004-base:arm64 build ./...
```

## 故障触发步骤

在仓库根目录先按上节构建 linux/amd64 镜像，再执行：

```sh
docker run --rm --platform linux/amd64 --entrypoint go shift-window-cli-20260815-bug-004-base:amd64 test ./...
```

## 实际错误输出

```text
?   	github.com/1260124186-cc/shift-window-cli-20260815/cmd/shiftwindow	[no test files]
?   	github.com/1260124186-cc/shift-window-cli-20260815/internal/domain	[no test files]
--- FAIL: TestSchedulerStopsWhenRequestIsCancelledAfterAvailabilityCheck (0.00s)
    scheduler_test.go:49: expected cancelled request error, got <nil>
FAIL
FAIL	github.com/1260124186-cc/shift-window-cli-20260815/internal/service	0.041s
--- FAIL: TestMemoryRepositoryRejectsCancelledSave (0.00s)
    memory_test.go:57: expected cancellation error, got <nil>
FAIL
FAIL	github.com/1260124186-cc/shift-window-cli-20260815/internal/store	0.038s
ok  	github.com/1260124186-cc/shift-window-cli-20260815/internal/transport	0.039s
FAIL
```

该命令退出码为 `1`。

## 期望行为

当请求已经取消时，预约流程应返回取消错误且不产生新的预约记录；直接使用已取消请求保存预约时，也应返回取消错误而不是接受保存。
