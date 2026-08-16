# 修复前故障复现（Docker）

## 项目与标准命令
Shift Window CLI 接收预约时段 JSON，在本地内存中执行预约校验、冲突检查并输出确认信息。在仓库根目录执行以下标准命令：

```sh
go build ./...
go run ./cmd/shiftwindow -input examples/request.json
go test ./...
```

## 环境构建与编译
已在 linux/amd64 和 linux/arm64 平台实际构建镜像，并在各自容器内成功执行 `go build ./...`。使用的命令如下：

```sh
docker buildx build --platform linux/amd64 --load -t shift-window-cli-20260815:bug-005-base -f benzhi.Dockerfile .
docker run --rm --platform linux/amd64 --entrypoint go shift-window-cli-20260815:bug-005-base build ./...
docker buildx build --platform linux/arm64 --load -t shift-window-cli-20260815:bug-005-base -f benzhi.Dockerfile .
docker run --rm --platform linux/arm64 --entrypoint go shift-window-cli-20260815:bug-005-base build ./...
```

## 故障触发步骤
在仓库根目录执行：

```sh
go test ./...
```

## 实际错误输出
```text
?   	github.com/1260124186-cc/shift-window-cli-20260815/cmd/shiftwindow	[no test files]
?   	github.com/1260124186-cc/shift-window-cli-20260815/internal/domain	[no test files]
--- FAIL: TestSchedulerReleasesOperationContextAfterListFailure (0.00s)
    scheduler_test.go:52: operation context remained active after list failure
FAIL
FAIL	github.com/1260124186-cc/shift-window-cli-20260815/internal/service	0.701s
--- FAIL: TestMemoryRepositoryReleasesReadLockAfterCancelledList (0.10s)
    memory_test.go:67: cancelled list left the repository read lock held
FAIL
FAIL	github.com/1260124186-cc/shift-window-cli-20260815/internal/store	2.229s
ok  	github.com/1260124186-cc/shift-window-cli-20260815/internal/transport	1.457s
FAIL

COMMAND_EXIT=1
```

## 期望行为
库存查询失败或查询被取消后，本次预约操作应立即结束；后续预约保存不应持续等待，并应能按正常流程完成。
