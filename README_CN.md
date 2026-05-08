# go-sse

**Language / 语言:** [English](README.md) | 中文

---

基于 Go 实现的高性能、单机 **Server-Sent Events (SSE)** 推送服务。  
采用 Clean Architecture，支持分片 Topic 路由、断线重播、可选 gRPC 发布接口。

---

## 特性

- **实时推送** — 持久化 SSE 长连接，自动心跳保活
- **Topic 订阅路由** — 每个连接可订阅多个 Topic；支持在不断开连接的情况下动态订阅/取消订阅
- **断线重播** — 客户端重连时携带 `Last-Event-ID`，服务端自动补发遗漏的 Topic 消息
- **分片并发** — Topic 索引按 FNV 哈希分散到 N 个桶，每个桶独立加锁，不同 Topic 的并发广播互不干扰
- **慢客户端保护** — 可配置：断开慢客户端或静默丢弃消息
- **连接数限制** — 可配置每个 userId 的最大并发连接数
- **四种发布方式** — 按 Topic / 按 userId / 按 clientType / 指定 userId+clientType
- **gRPC 发布接口** — 可选，默认关闭
- **Clean Architecture** — domain / app / infra / adapter 分层，通过 Port 接口解耦

---

## 架构说明

```
cmd/server/main.go          程序入口
bootstrap/wire.go           依赖组装

internal/
  domain/                   Client 聚合根、Message 类型、哨兵错误
  app/
    port/                   入站 + 出站端口接口
    connect.go              ConnectionService（连接生命周期用例）
    publish.go              PublishService（消息扇出用例）
  infra/hub/
    registry.go             线程安全的客户端存储（按用户 / 按类型索引）
    shard.go                ShardedRouter — Topic 索引 + 回播环形缓冲区
  adapter/http/             SSE 处理器、发布处理器、订阅/状态处理器
  api/grpc/                 gRPC 适配器（proto 生成文件放在此处）

pkg/
  config/                   基于 Viper 的配置加载
  heartbeat/                周期性心跳广播
  id/                       原子全局 ID 生成器
```

**锁顺序：** `Registry.mu` 与各 `topicBucket.mu` 绝不同时持有，不存在死锁。  
**Channel 安全：** `domain.Client.ch` 永远不关闭；只有 `done` 会被 `Close()` 关闭，避免 send-on-closed-channel panic。

---

## 快速开始

**环境要求：** Go 1.23+

```bash
git clone https://github.com/your-username/go-sse.git
cd go-sse
go run ./cmd/server/
```

服务默认监听 `:8080`。  
用浏览器打开 `scripts/sse.html` 可使用可视化测试面板。

---

## HTTP 接口

所有接口均使用 **GET** 方法，参数通过 Query String 传递。

### SSE 连接

```
GET /sse?userId=<int>&clientType=<string>&topics=<逗号分隔>
```

- 返回 `text/event-stream` 长连接。
- 首个事件为 `event: connected`，携带 `{"clientId": <int>}`——请保存此 ID 用于后续订阅管理。
- 重连时携带 `Last-Event-ID: <n>` 可自动回播遗漏的 Topic 消息。
- 超出 `maxConnsPerUser` 时返回 **429**。

**Topics：** 逗号分隔，最多 50 个，每个最长 128 字符。

### 订阅 / 取消订阅

```
GET /subscribe?clientId=<int>&topics=<逗号分隔>
GET /unsubscribe?clientId=<int>&topics=<逗号分隔>
```

### 发布消息

| 接口 | 投递目标 | 关键参数 |
|------|---------|---------|
| `GET /publishByTopic` | 该 Topic 的所有订阅者 | `topic`, `message` |
| `GET /publishByUserId` | 该用户的所有连接 | `userId`, `message` |
| `GET /publishByClientType` | 该类型的所有连接 | `clientType`, `message` |
| `GET /publishToClient` | 匹配 userId **且** clientType 的连接 | `userId`, `clientType`, `message` |

Topic 广播会分配事件 ID（`id: <uint64>`）并写入回播缓冲区；用户/类型/直接发送无事件 ID，不存储。

### 连接状态

```
GET /status
```

返回所有活跃连接的 JSON 数组：

```json
[
  { "clientId": 1, "userId": 100, "type": "web", "topics": ["news", "alerts"] }
]
```

### SSE 事件格式

```
# Topic 广播（含回播 ID）
id: 42
data: hello world

# 心跳
event: ping
data: ping

# 初始连接事件
event: connected
data: {"clientId":1}
```

---

## 配置说明

配置文件默认路径：`config/config.yaml`。加载顺序：

1. `-config <路径>` 命令行参数
2. `CONFIG_FILE` 环境变量
3. 自动发现：从可执行文件目录向上查找 `config/config.yaml`

```yaml
server:
  addr: 8080

sse:
  heartbeatSec: 15      # 心跳间隔（秒）
  clientChanSize: 64    # 每个客户端的消息 Channel 缓冲大小

hub:
  shards: 256           # Topic 路由的 FNV 桶数量
  dropSlowClient: true  # true = 断开慢客户端；false = 记录日志并跳过
  maxConnsPerUser: 10   # 每个 userId 的最大并发连接数
  ringBufSize: 64       # 每个 Topic 的回播环形缓冲区容量

grpc:
  enabled: false        # 设为 true 可在 :50051 启动 gRPC 服务
```

---

## 开发指令

```bash
make run          # 启动服务
make build        # 编译到 bin/server
make test         # 运行测试
make test-race    # 带竞态检测运行测试
make fmt          # 格式化代码
make proto        # 从 service.proto 重新生成 gRPC 代码
```

---

## gRPC

将 `grpc.enabled` 设为 `true` 后，gRPC 服务在 `:50051` 启动。

Proto 定义：`internal/api/grpc/service.proto`

修改 proto 后执行 `make proto` 重新生成代码。

---

## 目录结构

```
go-sse/
├── cmd/server/        程序入口
├── bootstrap/         依赖组装
├── config/            默认配置文件
├── internal/
│   ├── adapter/http/  HTTP 处理器
│   ├── api/grpc/      gRPC 适配器 + 生成文件
│   ├── app/           用例层 + Port 接口
│   ├── domain/        核心类型与错误
│   └── infra/hub/     Registry + ShardedRouter
├── pkg/               通用包（配置、心跳、ID 生成）
├── scripts/           测试 UI（sse.html）
├── docs/              设计文档
└── Makefile
```

---

## 开源协议

MIT
