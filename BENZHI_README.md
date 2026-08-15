# Shift Window CLI

Shift Window CLI 用于接收一份预约时段 JSON，并在本地内存中完成预约校验、冲突检查和确认信息输出。它不依赖网络或数据库，适合在可重复的容器环境中从源码编译和运行。

在仓库根目录执行：

```sh
go build ./...
go run ./cmd/shiftwindow -input examples/request.json
go test ./...
```

项目使用 `benzhi.Dockerfile` 提供完整 Go 工具链环境。`go.mod` 将语言版本固定为 Go 1.26，并用 `toolchain go1.26.2` 固定工具链；Dockerfile 使用 `golang:1.26.2-bookworm`，并设置 `GOTOOLCHAIN=local`，因此容器只使用镜像内已安装的 Go 工具链。镜像始终从仓库源码构建，不复制宿主机编译产物。

标准双架构验收命令如下。脚本会依次为 `linux/amd64` 和 `linux/arm64` 构建镜像，在每个容器中执行 `go build ./...`，然后启动实际的 CLI 入口并处理示例输入：

```sh
./build_benzhi_docker.sh
```

也可以逐步手工执行。将 `linux/amd64` 替换为 `linux/arm64` 可验证另一种架构：

```sh
docker buildx build --platform linux/amd64 --load -t shift-window-cli-20260815:benzhi -f benzhi.Dockerfile .
docker run --rm --platform linux/amd64 --entrypoint go shift-window-cli-20260815:benzhi build ./...
docker run --rm --platform linux/amd64 shift-window-cli-20260815:benzhi
docker run --rm --platform linux/amd64 --entrypoint go shift-window-cli-20260815:benzhi test ./...
```

命令以退出码 `0` 为通过标准。CLI 启动成功时会输出包含预约 ID、开始时间、结束时间和创建时间的 JSON；输入不合法或预约窗口冲突时会以非零退出码结束并在标准错误输出原因。
