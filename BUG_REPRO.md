# 修复前故障复现（Docker）

## 项目与标准命令
Shift Window CLI 接收预约时段 JSON，在内存中完成预约校验、冲突检查并输出确认信息。在仓库根目录执行：

```sh
go build ./...
go run ./cmd/shiftwindow -input examples/request.json
go test ./...
```

## 环境构建与编译
在修复前状态的仓库根目录，以下命令已分别在 `linux/amd64` 和 `linux/arm64` 构建镜像，并在容器内成功执行 `go build ./...`：

```sh
docker buildx build --platform linux/amd64 --load -t shift-window-cli-20260815:bug001-base-verify -f benzhi.Dockerfile .
docker run --rm --platform linux/amd64 --entrypoint go shift-window-cli-20260815:bug001-base-verify build ./...
docker buildx build --platform linux/arm64 --load -t shift-window-cli-20260815:bug001-base-verify-arm64 -f benzhi.Dockerfile .
docker run --rm --platform linux/arm64 --entrypoint go shift-window-cli-20260815:bug001-base-verify-arm64 build ./...
```

两个平台的镜像构建和容器内编译均成功；目标故障在以下测试命令中触发。

## 故障触发步骤
在修复前状态的仓库根目录执行：

```sh
docker run --rm --platform linux/amd64 --entrypoint go shift-window-cli-20260815:bug001-base-verify test ./...
```

## 实际错误输出
```text
?   	github.com/1260124186-cc/shift-window-cli-20260815/cmd/shiftwindow	[no test files]
--- FAIL: TestNewBookingDetachesAttributesFromCaller (0.00s)
    booking_test.go:23: booking attributes changed with caller data: map[string]string{"note":"changed"}
FAIL
FAIL	github.com/1260124186-cc/shift-window-cli-20260815/internal/domain	0.035s
--- FAIL: TestSchedulerRejectsOverlappingBooking (0.00s)
panic: assignment to entry in nil map [recovered, repanicked]

goroutine 19 [running]:
testing.tRunner.func1.2({0x564000, 0x6daca0})
	/usr/local/go/src/testing/testing.go:1974 +0x232
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1977 +0x349
panic({0x564000?, 0x6daca0?})
	/usr/local/go/src/runtime/panic.go:860 +0x13a
github.com/1260124186-cc/shift-window-cli-20260815/internal/service.(*Scheduler).Submit(0x2a3bb96bec8, {0x5a05b8, 0x705dc0}, {{0x58f383, 0x5}, {0x5904e7, 0xa}, {0x0, 0xee2137310, 0x0}, ...})
	/workspace/internal/service/scheduler.go:48 +0x40d
github.com/1260124186-cc/shift-window-cli-20260815/internal/service_test.TestSchedulerRejectsOverlappingBooking(0x2a3bb95e248)
	/workspace/internal/service/scheduler_test.go:19 +0x165
testing.tRunner(0x2a3bb95e248, 0x59d580)
	/usr/local/go/src/testing/testing.go:2036 +0xea
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:2101 +0x4c5
FAIL	github.com/1260124186-cc/shift-window-cli-20260815/internal/service	0.042s
ok  	github.com/1260124186-cc/shift-window-cli-20260815/internal/store	0.032s
ok  	github.com/1260124186-cc/shift-window-cli-20260815/internal/transport	0.035s
FAIL
exit status: 1
```

## 期望行为
同一类预约输入应正常产生确认结果，不应因未提供扩展属性而异常退出。预约创建后，调用方再修改本地扩展属性不应改变已预约的数据。
