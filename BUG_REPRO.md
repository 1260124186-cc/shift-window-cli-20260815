# 修复前故障复现（Docker）

## 项目与标准命令
Shift Window CLI 接收预约时段 JSON，在本地内存中完成预约校验、冲突检查并输出确认信息。在仓库根目录可执行：

```sh
go build ./...
go run ./cmd/shiftwindow -input examples/request.json
go test ./...
```

## 环境构建与编译
已实际验证下列两个平台均可构建镜像，并能在容器内执行 `go build ./...`：

```sh
docker buildx build --platform linux/amd64 --load -t shift-window-cli-20260815:base-003-repro-amd64 -f benzhi.Dockerfile .
docker run --rm --platform linux/amd64 --entrypoint go shift-window-cli-20260815:base-003-repro-amd64 build ./...
docker buildx build --platform linux/arm64 --load -t shift-window-cli-20260815:base-003-repro-arm64 -f benzhi.Dockerfile .
docker run --rm --platform linux/arm64 --entrypoint go shift-window-cli-20260815:base-003-repro-arm64 build ./...
```

两个平台的镜像构建和容器内编译均成功。

## 故障触发步骤
在仓库根目录先按上节构建 `linux/amd64` 镜像，然后执行：

```sh
docker run --rm --platform linux/amd64 --entrypoint go shift-window-cli-20260815:base-003-repro-amd64 test ./...
```

## 实际错误输出
```text
?   	github.com/1260124186-cc/shift-window-cli-20260815/cmd/shiftwindow	[no test files]
?   	github.com/1260124186-cc/shift-window-cli-20260815/internal/domain	[no test files]
--- FAIL: TestSchedulerPreservesDuplicateBookingError (0.00s)
    scheduler_test.go:50: expected duplicate booking to remain classifiable, got save booking: booking ID already exists: same-id
FAIL
FAIL	github.com/1260124186-cc/shift-window-cli-20260815/internal/service	0.050s
ok  	github.com/1260124186-cc/shift-window-cli-20260815/internal/store	0.045s
ok  	github.com/1260124186-cc/shift-window-cli-20260815/internal/transport	0.054s
FAIL
exit=1
```

## 期望行为
同一预约编号被再次提交时，系统应返回调用方可识别的预约不可用业务拒绝，而不是只能按普通保存失败处理的错误。
