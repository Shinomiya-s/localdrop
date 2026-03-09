# LocalDrop

WebRTC P2P 文件传输工具 - 局域网内点对点直传，不经过服务器中转。

## 特性

- 📡 **P2P 直传** - WebRTC DataChannel，文件不经过服务器
- 🔒 **端到端加密** - WebRTC 内置 DTLS 加密
- 📱 **扫码配对** - 二维码快速连接
- 🚀 **流控传输** - 大文件分片，内存优化
- 💻 **跨平台** - 浏览器即可使用

## 快速开始

```bash
cd server
go mod tidy
go run .
```

浏览器打开 `http://localhost:8080`

## 使用方法

1. 发送方点击"发送文件"，创建房间
2. 接收方扫描二维码或输入房间号加入
3. 选择文件，自动开始传输
4. 接收方自动下载文件

## 技术栈

- Backend: Go + Gorilla WebSocket
- Frontend: Vanilla JavaScript
- Protocol: WebRTC + DataChannel

## 注意事项

- 需要同一局域网内（或配置 TURN 服务器）
- 大文件传输有流控保护，避免内存溢出
- 部分网络环境可能需要 STUN/TURN 服务器

## License

MIT
