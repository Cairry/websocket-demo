# websocket-demo

一个基于 Go 和 [gorilla/websocket](https://github.com/gorilla/websocket) 的 WebSocket 长连接服务示例。

## 项目结构

- `main.go`：服务入口，处理 WebSocket 连接和消息收发
- `controller/connection.go`：连接管理，读写消息的协程实现
- `Dockerfile`：容器化部署配置

## 启动方法

### 本地启动

1. 安装 Go 1.23.3 及以上版本
2. 拉取依赖

   ```sh
   go mod download
   go mod tidy
   ```

3. 启动服务

   ```sh
   go run main.go
   ```

   服务默认监听 `0.0.0.0:7777`，WebSocket 路径为 `/ws`

### Docker 启动

1. 构建镜像

   ```sh
   docker build -t websocket-demo .
   ```

2. 运行容器

   ```sh
   docker run -p 7777:7777 websocket-demo
   ```

## 测试方法

你可以使用 [websocat](https://github.com/vi/websocat) 或浏览器控制台进行测试：

### 使用 websocat

```sh
websocat ws://localhost:7777/ws
```

- 每秒会收到服务端心跳 `"heartbeat"`
- 发送任意消息，服务端会原样返回