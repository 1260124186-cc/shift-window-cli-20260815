# 修复前故障复现（Docker）

## 项目与标准命令

Shift Window CLI 接收预约时段 JSON，在本地内存中校验和确认预约。仓库根目录的标准命令如下：

```sh
go build ./...
go run ./cmd/shiftwindow -input examples/request.json
go test ./...
```

## 环境构建与编译

基线状态下，两个平台的镜像构建和容器内 `go build ./...` 均成功：

```sh
docker buildx build --platform linux/amd64 --load -t shift-window-cli-20260815:repro-amd64 -f benzhi.Dockerfile .
docker run --rm --platform linux/amd64 --entrypoint go shift-window-cli-20260815:repro-amd64 build ./...
docker buildx build --platform linux/arm64 --load -t shift-window-cli-20260815:repro-arm64 -f benzhi.Dockerfile .
docker run --rm --platform linux/arm64 --entrypoint go shift-window-cli-20260815:repro-arm64 build ./...
```

## 故障触发步骤

在仓库根目录执行以下命令：

```sh
docker run --rm --platform linux/amd64 --entrypoint go shift-window-cli-20260815:repro-amd64 test ./...
```

## 实际错误输出

```text
?   	github.com/1260124186-cc/shift-window-cli-20260815/cmd/shiftwindow	[no test files]
?   	github.com/1260124186-cc/shift-window-cli-20260815/internal/domain	[no test files]
ok  	github.com/1260124186-cc/shift-window-cli-20260815/internal/service	0.081s
--- FAIL: TestMemoryRepositoryReturnsDetachedBookings (0.00s)
    memory_test.go:39: repository state leaked through list: domain.Booking{ID:"one", CustomerID:"customer", Start:time.Date(2026, time.August, 16, 9, 0, 0, 0, time.UTC), End:time.Date(2026, time.August, 16, 10, 0, 0, 0, time.UTC), Tags:[]string{"changed"}, Attributes:map[string]string{"channel":"cli"}, CreatedAt:time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC)}
--- FAIL: TestMemoryRepositoryDetachesBookingPassedToSave (0.00s)
    memory_test.go:63: stored tags changed with caller data: []string{"changed"}
FAIL
FAIL	github.com/1260124186-cc/shift-window-cli-20260815/internal/store	0.092s
ok  	github.com/1260124186-cc/shift-window-cli-20260815/internal/transport	0.080s
FAIL
```

命令退出码：1

## 期望行为

预约保存后，标签应保持为保存时的数据。修改页面侧对象或查询返回对象的标签后，再次读取同一预约仍应得到未被修改的已保存标签。
