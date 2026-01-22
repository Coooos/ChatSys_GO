# IM 即时通讯系统 - 架构设计文档

## 目录

- [架构概述](#架构概述)
- [核心组件详解](#核心组件详解)
- [技术栈说明](#技术栈说明)
- [模块交互流程](#模块交互流程)
- [部署架构](#部署架构)
- [扩展性设计](#扩展性设计)
- [维护指南](#维护指南)

---

## 架构概述

### 系统简介

IM即时通讯系统是一个基于Go语言开发的轻量级多人在线聊天平台，采用经典的客户端-服务器（C/S）架构。系统支持实时消息广播、私密聊天、用户管理、在线状态监控等核心功能，是学习Go并发编程和网络编程的典型案例。

### 架构设计理念

1. **并发优先**：充分利用Go语言的goroutine特性，实现高并发处理
2. **解耦设计**：通过channel实现组件间的异步通信，降低耦合度
3. **状态管理**：集中管理在线用户状态，确保数据一致性
4. **轻量高效**：无第三方依赖，仅使用Go标准库，部署简单

### 整体架构图

```
┌─────────────────────────────────────────────────────────────────┐
│                         客户端层 (Client Layer)                   │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐        │
│  │ 客户端 A │  │ 客户端 B │  │ 客户端 C │  │  客户端 N │        │
│  │ (Client) │  │ (Client) │  │ (Client) │  │ (Client) │        │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘        │
└───────┼─────────────┼─────────────┼─────────────┼──────────────┘
        │             │             │             │
        │ TCP 连接     │ TCP 连接     │ TCP 连接     │ TCP 连接
        ▼             ▼             ▼             ▼
┌─────────────────────────────────────────────────────────────────┐
│                      服务器层 (Server Layer)                      │
│                                                                  │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │                    Server 实例                          │    │
│  │  ┌──────────────────────────────────────────────────┐  │    │
│  │  │              TCP Listener (8888)                 │  │    │
│  │  └──────────────────────────────────────────────────┘  │    │
│  │                         │                                 │    │
│  │                         ▼                                 │    │
│  │  ┌──────────────────────────────────────────────────┐  │    │
│  │  │              Handler Goroutine Pool              │  │    │
│  │  │  ┌─────┐  ┌─────┐  ┌─────┐  ┌─────┐             │  │    │
│  │  │  │UserA│  │UserB│  │UserC│  │UserN│             │  │    │
│  │  │  └──┬──┘  └──┬──┘  └──┬──┘  └──┬──┘             │  │    │
│  │  └─────┼─────────┼─────────┼─────────┼──────────────┘  │    │
│  │        │         │         │         │                  │    │
│  │        ▼         ▼         ▼         ▼                  │    │
│  │  ┌──────────────────────────────────────────────────┐  │    │
│  │  │           ListenMessage Goroutine                │  │    │
│  │  │              (消息广播分发)                       │  │    │
│  │  └──────────────────────────────────────────────────┘  │    │
│  │                         │                                 │    │
│  │                         ▼                                 │    │
│  │  ┌──────────────────────────────────────────────────┐  │    │
│  │  │              Message Channel                     │  │    │
│  │  │         (异步消息队列，缓冲广播消息)              │  │    │
│  │  └──────────────────────────────────────────────────┘  │    │
│  │                                                          │    │
│  │  ┌──────────────────────────────────────────────────┐  │    │
│  │  │              OnlineMap (用户状态表)               │  │    │
│  │  │         map[string]*User (线程安全)               │  │    │
│  │  └──────────────────────────────────────────────────┘  │    │
│  └─────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
```

### 系统特性

| 特性 | 说明 |
|------|------|
| **实时通信** | 基于TCP长连接，支持实时消息推送 |
| **并发处理** | 每个用户独立goroutine，支持高并发 |
| **消息广播** | 支持公共聊天，消息实时推送给所有在线用户 |
| **私密聊天** | 支持点对点私聊，消息仅发送给指定用户 |
| **用户管理** | 支持用户重命名、在线状态查询 |
| **心跳检测** | 自动检测不活跃用户，超时自动踢出 |
| **线程安全** | 使用读写锁保护共享资源 |

---

## 核心组件详解

### 1. Server 服务器组件

#### 组件职责

Server 是整个系统的核心，负责：
- 监听TCP端口，接受客户端连接
- 管理在线用户状态
- 消息广播分发
- 用户连接生命周期管理

#### 数据结构

```go
type Server struct {
    Ip   string              // 服务器监听IP
    Port int                 // 服务器监听端口
    
    OnlineMap map[string]*User  // 在线用户映射表
    mapLock   sync.RWMutex      // 读写锁，保护OnlineMap
    
    Message chan string         // 广播消息channel
}
```

#### 核心方法

| 方法名 | 功能描述 | 关键技术点 |
|--------|----------|------------|
| `NewServer()` | 构造函数，初始化服务器 | 创建channel和map |
| `Start()` | 启动TCP监听 | `net.Listen()` + `goroutine` |
| `ListenMessage()` | 监听广播channel | `for` + `<-channel` |
| `BroadCast()` | 广播消息 | channel异步发送 |
| `Handler()` | 处理客户端连接 | `select` + 超时检测 |

#### 工作流程

```
Start()
  │
  ├─► 创建 TCP Listener
  │
  ├─► 启动 ListenMessage goroutine
  │
  └─► 循环接受连接
        │
        ├─► Accept() 成功
        │
        └─► 启动 Handler goroutine
              │
              ├─► 创建 User 对象
              │
              ├─► User.Online()
              │
              ├─► 启动消息接收 goroutine
              │
              └─► 心跳检测循环
```

### 2. User 用户组件

#### 组件职责

User 代表一个在线用户，负责：
- 封装用户信息和连接
- 处理用户消息
- 接收服务器推送的消息
- 管理用户上下线状态

#### 数据结构

```go
type User struct {
    Name   string        // 用户名
    Addr   string        // 用户地址 (IP:Port)
    C      chan string   // 消息接收channel
    conn   net.Conn      // TCP连接对象
    server *Server       // 所属服务器引用
}
```

#### 核心方法

| 方法名 | 功能描述 | 关键技术点 |
|--------|----------|------------|
| `NewUser()` | 构造函数，创建用户 | 启动 `ListenMessage` goroutine |
| `Online()` | 用户上线 | 加锁 + 广播 |
| `Offline()` | 用户下线 | 加锁 + 删除 + 广播 |
| `SendMsg()` | 发送消息给客户端 | `conn.Write()` |
| `DoMessage()` | 处理用户消息 | 命令模式解析 |
| `ListenMessage()` | 监听消息channel | 后台goroutine阻塞等待 |

#### 消息协议

| 命令格式 | 功能 | 示例 |
|---------|------|------|
| `who` | 查询在线用户 | `who` |
| `rename\|新名字` | 重命名 | `rename|张三` |
| `to\|目标用户\|消息` | 私聊 | `to|李四|你好` |
| 普通文本 | 公聊 | `大家好` |

### 3. Client 客户端组件

#### 组件职责

Client 是用户交互界面，负责：
- 建立与服务器的TCP连接
- 提供用户交互菜单
- 发送用户消息
- 接收并显示服务器消息

#### 数据结构

```go
type Client struct {
    ServerIp   string    // 服务器IP
    ServerPort int       // 服务器端口
    Name       string    // 用户名
    conn       net.Conn  // TCP连接
    flag       int       // 当前菜单选项
}
```

#### 核心方法

| 方法名 | 功能描述 |
|--------|----------|
| `NewClient()` | 构造函数，建立连接 |
| `menu()` | 显示交互菜单 |
| `PublicChat()` | 公聊模式 |
| `PrivateChat()` | 私聊模式 |
| `UpdateName()` | 更新用户名 |
| `DealResponse()` | 处理服务器响应 |

#### 交互流程

```
启动客户端
    │
    ├─► 建立TCP连接
    │
    ├─► 启动 DealResponse goroutine (接收消息)
    │
    └─► 进入主循环
          │
          ├─► 显示菜单
          │
          ├─► 用户选择功能
          │
          ├─► 执行对应操作
          │
          └─► 循环继续
```

### 4. 组件关系图

```
┌─────────────────────────────────────────────────────────────┐
│                        Server                                │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  OnlineMap (map[string]*User)                        │   │
│  │  ┌─────────┐  ┌─────────┐  ┌─────────┐             │   │
│  │  │ User A  │  │ User B  │  │ User C  │             │   │
│  │  └────┬────┘  └────┬────┘  └────┬────┘             │   │
│  │       │             │             │                 │   │
│  └───────┼─────────────┼─────────────┼─────────────────┘   │
│          │             │             │                     │
│          │ owns        │ owns        │ owns               │
│          ▼             ▼             ▼                     │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  Message Channel (chan string)                      │   │
│  │  BroadCast() ─────────────────────────────────────► │   │
│  └─────────────────────────────────────────────────────┘   │
│          │             │             │                     │
│          │ receives    │ receives    │ receives           │
│          ▼             ▼             ▼                     │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  ListenMessage Goroutine                            │   │
│  │  分发消息到每个 User.C                               │   │
│  └─────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

---

## 技术栈说明

### 核心技术选型

| 技术组件 | 选型 | 版本 | 选型理由 |
|---------|------|------|----------|
| **编程语言** | Go | 1.14.4+ | 原生支持并发，性能优异，部署简单 |
| **网络协议** | TCP | - | 可靠传输，适合即时通讯场景 |
| **并发模型** | Goroutine + Channel | - | Go特色，轻量级，高效 |
| **并发控制** | sync.RWMutex | - | 读写分离，提高并发性能 |
| **网络库** | net | 标准库 | 无需第三方依赖，稳定可靠 |

### Go 标准库使用

#### 1. net 包 - 网络编程

```go
// TCP监听
listener, err := net.Listen("tcp", "127.0.0.1:8888")

// 接受连接
conn, err := listener.Accept()

// 建立连接
conn, err := net.Dial("tcp", "127.0.0.1:8888")

// 读取数据
n, err := conn.Read(buf)

// 写入数据
n, err := conn.Write([]byte(msg))
```

#### 2. sync 包 - 并发控制

```go
// 读写锁
var mapLock sync.RWMutex

// 读锁（共享）
mapLock.RLock()
// ... 读取操作
mapLock.RUnlock()

// 写锁（独占）
mapLock.Lock()
// ... 写入操作
mapLock.Unlock()
```

#### 3. time 包 - 定时器

```go
// 超时检测
case <-time.After(time.Second * 1000):
    // 超时处理
```

#### 4. strings 包 - 字符串处理

```go
// 字符串分割
parts := strings.Split(msg, "|")

// 字符串切片
prefix := msg[:7]
```

### 架构设计决策

#### 决策1：为什么选择 Goroutine + Channel？

**理由：**
- **轻量级**：每个goroutine仅占用几KB内存，可轻松创建数万个
- **通信安全**：channel提供类型安全的通信机制
- **避免竞态**：通过channel通信替代共享内存，减少锁的使用
- **易于理解**：CSP模型代码逻辑清晰

**对比方案：**
- 传统线程模型：开销大，创建数量有限
- 回调模式：代码复杂，难以维护
- 事件驱动：学习曲线陡峭

#### 决策2：为什么使用 RWMutex 而非 Mutex？

**理由：**
- **读多写少**：在线用户查询频率远高于更新频率
- **性能优化**：读操作可并发执行，提高吞吐量
- **线程安全**：写操作仍然独占，保证数据一致性

**性能对比：**
```
场景：100个读操作 + 1个写操作

Mutex:     串行执行，耗时 100ms
RWMutex:   读操作并发，耗时 10ms
```

#### 决策3：为什么使用 Channel 广播？

**理由：**
- **解耦**：消息发送者和接收者解耦
- **异步**：不阻塞发送者
- **缓冲**：channel可缓冲，平滑流量峰值
- **可靠**：保证消息不丢失（有接收者时）

**实现对比：**
```go
// 方案1：直接遍历发送（阻塞）
for _, user := range users {
    user.SendMsg(msg)  // 串行发送，慢
}

// 方案2：Channel广播（异步）
Message <- msg  // 非阻塞，快
```

---

## 模块交互流程

### 1. 用户上线流程

```
客户端                    服务器                  在线用户列表
   │                        │                         │
   │  1. 建立TCP连接        │                         │
   ├──────────────────────►│                         │
   │                        │                         │
   │                        │  2. 创建User对象        │
   │                        │  3. User.Online()      │
   │                        │                         │
   │                        │  4. 加锁                │
   │                        │  5. 加入OnlineMap       │
   │                        │  6. 解锁                │
   │                        │                         │
   │                        │  7. BroadCast("已上线") │
   │                        │                         │
   │  8. 广播上线消息       │                         │
   │◄──────────────────────┤                         │
   │                        │                         │
```

### 2. 公聊消息流程

```
用户A                    服务器                    用户B、C、N
   │                        │                         │
   │  1. 发送消息"大家好"    │                         │
   ├──────────────────────►│                         │
   │                        │                         │
   │                        │  2. DoMessage(msg)       │
   │                        │  3. BroadCast(msg)      │
   │                        │                         │
   │                        │  4. Message <- msg       │
   │                        │                         │
   │                        │  5. ListenMessage()     │
   │                        │  6. 遍历OnlineMap       │
   │                        │  7. 发送给每个用户       │
   │                        │                         │
   │  8. 接收广播消息       │  9. 接收广播消息         │
   │◄──────────────────────┤◄────────────────────────┤
   │                        │                         │
```

### 3. 私聊消息流程

```
用户A                    服务器                    用户B
   │                        │                         │
   │  1. 发送"to|B|你好"     │                         │
   ├──────────────────────►│                         │
   │                        │                         │
   │                        │  2. DoMessage(msg)       │
   │                        │  3. 解析目标用户B        │
   │                        │  4. 查找OnlineMap        │
   │                        │                         │
   │                        │  5. 找到用户B            │
   │                        │  6. userB.SendMsg()      │
   │                        │                         │
   │                        │  7. 发送"A对您说:你好"    │
   │                        │─────────────────────────►│
   │                        │                         │
   │  8. 返回"发送成功"      │                         │
   │◄──────────────────────┤                         │
   │                        │                         │
```

### 4. 心跳检测流程

```
用户连接                    服务器
   │                        │
   │  1. 启动心跳检测        │
   │                        │
   │  2. 启动消息接收goroutine
   │                        │
   │  3. 发送消息            │
   ├──────────────────────►│
   │                        │  4. isLive <- true
   │                        │     (重置定时器)
   │                        │
   │  5. 超时1000秒无消息    │
   │                        │  6. time.After触发
   │                        │  7. 发送"你被踢了"
   │                        │  8. 关闭连接
   │◄──────────────────────┤
   │  9. 连接关闭            │
   │                        │
```

### 5. 消息广播内部流程

```
BroadCast(user, msg)
        │
        ▼
   构造发送消息
   "[用户地址]用户名:消息"
        │
        ▼
   Message <- msg
   (发送到广播channel)
        │
        ▼
   ListenMessage goroutine
        │
        ├─► 从Message读取
        │
        ├─► 加锁
        │
        ├─► 遍历OnlineMap
        │
        ├─► 发送给每个用户
        │   user.C <- msg
        │
        └─► 解锁
```

---

## 部署架构

### 开发环境部署

#### 环境要求

| 组件 | 要求 |
|------|------|
| Go版本 | 1.14.4+ |
| 操作系统 | Windows/Linux/macOS |
| 端口 | 8888（可配置） |

#### 快速启动

**1. 启动服务器**

```bash
# 进入项目目录
cd IMIsystem-master

# 启动服务器
go run main.go
```

服务器将监听 `127.0.0.1:8888`

**2. 启动客户端（可启动多个）**

```bash
# 方式1：使用默认配置
go run client.go

# 方式2：自定义IP和端口
go run client.go -ip 127.0.0.1 -port 8888
```

### 生产环境部署

#### 部署架构图

```
┌─────────────────────────────────────────────────────────┐
│                      负载均衡层 (可选)                    │
│                   Nginx / HAProxy                       │
└────────────────────────┬────────────────────────────────┘
                         │
         ┌───────────────┼───────────────┐
         │               │               │
         ▼               ▼               ▼
┌──────────────┐  ┌──────────────┐  ┌──────────────┐
│  Server 1    │  │  Server 2    │  │  Server N    │
│  :8888       │  │  :8889       │  │  :8890       │
└──────────────┘  └──────────────┘  └──────────────┘
         │               │               │
         └───────────────┴───────────────┘
                         │
                         ▼
              ┌──────────────────┐
              │   客户端集群      │
              │  (成千上万)       │
              └──────────────────┘
```

#### 部署步骤

**1. 编译二进制文件**

```bash
# 编译服务器
go build -o im-server main.go

# 编译客户端
go build -o im-client client.go
```

**2. 配置系统服务（Linux）**

创建 `/etc/systemd/system/im-server.service`:

```ini
[Unit]
Description=IM Server
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/im-system
ExecStart=/opt/im-system/im-server
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

启动服务：

```bash
systemctl daemon-reload
systemctl enable im-server
systemctl start im-server
systemctl status im-server
```

**3. 使用 Docker 部署（可选）**

创建 `Dockerfile`:

```dockerfile
FROM golang:1.14-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o im-server main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/im-server .
EXPOSE 8888
CMD ["./im-server"]
```

构建和运行：

```bash
docker build -t im-system:latest .
docker run -d -p 8888:8888 --name im-server im-system:latest
```

**4. 使用 Docker Compose（推荐）**

创建 `docker-compose.yml`:

```yaml
version: '3.8'
services:
  im-server:
    build: .
    ports:
      - "8888:8888"
    restart: unless-stopped
    environment:
      - GIN_MODE=release
    volumes:
      - ./logs:/app/logs
```

启动：

```bash
docker-compose up -d
```

### 监控和日志

#### 日志收集

```go
// 建议添加日志记录
import "log"

log.Println("Server started on", ip, port)
log.Println("User online:", user.Name)
```

#### 性能监控

使用 Go 内置 pprof：

```go
import _ "net/http/pprof"

// 在main.go中添加
go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()
```

访问 `http://localhost:6060/debug/pprof/` 查看性能数据。

---

## 扩展性设计

### 1. 水平扩展

#### 多服务器部署

**问题**：单服务器连接数有限

**解决方案**：

```go
// 使用多个服务器实例
// Server 1: 127.0.0.1:8888
// Server 2: 127.0.0.1:8889
// Server 3: 127.0.0.1:8890

// 客户端随机选择服务器
servers := []string{"127.0.0.1:8888", "127.0.0.1:8889", "127.0.0.1:8890"}
server := servers[rand.Intn(len(servers))]
```

#### 负载均衡

**Nginx 配置示例**：

```nginx
upstream im_backend {
    server 127.0.0.1:8888;
    server 127.0.0.1:8889;
    server 127.0.0.1:8890;
}

server {
    listen 80;
    server_name im.example.com;
    
    location / {
        proxy_pass http://im_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### 2. 功能扩展

#### 消息持久化

**需求**：保存聊天记录

**实现方案**：

```go
// 添加数据库支持
import "database/sql"

type Message struct {
    ID        int
    Sender    string
    Receiver  string
    Content   string
    Timestamp time.Time
}

// 保存消息到数据库
func SaveMessage(msg *Message) error {
    _, err := db.Exec(
        "INSERT INTO messages (sender, receiver, content, timestamp) VALUES (?, ?, ?, ?)",
        msg.Sender, msg.Receiver, msg.Content, msg.Timestamp,
    )
    return err
}
```

#### 用户认证

**需求**：用户登录验证

**实现方案**：

```go
// 添加认证逻辑
func (this *User) Authenticate(password string) bool {
    // 从数据库查询用户密码
    hashedPassword := getUserPassword(this.Name)
    
    // 验证密码
    err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
    return err == nil
}
```

#### 离线消息

**需求**：离线用户接收消息

**实现方案**：

```go
// 离线消息存储
type OfflineMessage struct {
    Receiver string
    Content  string
}

var offlineMessages = make(map[string][]OfflineMessage)

// 用户上线时发送离线消息
func (this *User) Online() {
    // ... 原有逻辑
    
    // 发送离线消息
    if msgs, ok := offlineMessages[this.Name]; ok {
        for _, msg := range msgs {
            this.SendMsg(msg.Content)
        }
        delete(offlineMessages, this.Name)
    }
}
```

#### 文件传输

**需求**：支持发送文件

**实现方案**：

```go
// 文件传输协议
// 格式：file|文件名|文件大小|base64编码内容

func (this *User) HandleFileTransfer(msg string) {
    parts := strings.Split(msg, "|")
    if len(parts) != 4 || parts[0] != "file" {
        this.SendMsg("文件格式错误\n")
        return
    }
    
    filename := parts[1]
    content := parts[3]
    
    // 保存文件
    err := os.WriteFile("./files/"+filename, []byte(content), 0644)
    if err != nil {
        this.SendMsg("文件保存失败\n")
        return
    }
    
    this.SendMsg("文件接收成功: " + filename + "\n")
}
```

### 3. 性能优化

#### 连接池优化

```go
// 使用对象池复用连接
var connPool = sync.Pool{
    New: func() interface{} {
        return make([]byte, 4096)
    },
}

func (this *User) readFromConn() {
    buf := connPool.Get().([]byte)
    defer connPool.Put(buf)
    
    n, err := this.conn.Read(buf)
    // ...
}
```

#### 批量消息发送

```go
// 批量发送消息，减少系统调用
func (this *Server) BatchBroadcast(users []*User, msg string) {
    for _, user := range users {
        user.C <- msg
    }
}
```

#### 消息压缩

```go
import "compress/gzip"

// 压缩大消息
func compressMessage(msg string) ([]byte, error) {
    var buf bytes.Buffer
    gz := gzip.NewWriter(&buf)
    _, err := gz.Write([]byte(msg))
    if err != nil {
        return nil, err
    }
    gz.Close()
    return buf.Bytes(), nil
}
```

### 4. 安全性增强

#### TLS加密

```go
import "crypto/tls"

// 启用TLS
func (this *Server) Start() {
    config := &tls.Config{
        MinVersion: tls.VersionTLS12,
    }
    
    listener, err := tls.Listen("tcp", 
        fmt.Sprintf("%s:%d", this.Ip, this.Port), 
        config)
    // ...
}
```

#### 消息签名

```go
import "crypto/sha256"

// 消息签名验证
func SignMessage(msg string, secret string) string {
    h := sha256.New()
    h.Write([]byte(msg + secret))
    return fmt.Sprintf("%x", h.Sum(nil))
}
```

#### 防止DDoS攻击

```go
// 限制连接速率
type RateLimiter struct {
    requests map[string]int
    mutex    sync.Mutex
}

func (rl *RateLimiter) Allow(ip string) bool {
    rl.mutex.Lock()
    defer rl.mutex.Unlock()
    
    if rl.requests[ip] > 100 { // 每分钟最多100次请求
        return false
    }
    
    rl.requests[ip]++
    return true
}
```

---

## 维护指南

### 1. 日常运维

#### 健康检查

```bash
# 检查服务器是否运行
netstat -an | grep 8888

# 检查进程
ps aux | grep im-server

# 检查日志
tail -f /var/log/im-server.log
```

#### 性能监控

```bash
# CPU使用率
top -p $(pgrep im-server)

# 内存使用
ps -p $(pgrep im-server) -o pid,vsz,rss,cmd

# 连接数
netstat -an | grep 8888 | wc -l
```

#### 日志管理

```bash
# 日志轮转配置 /etc/logrotate.d/im-server
/var/log/im-server/*.log {
    daily
    rotate 7
    compress
    delaycompress
    missingok
    notifempty
    create 0644 root root
}
```

### 2. 故障排查

#### 常见问题

**问题1：客户端连接失败**

```bash
# 检查服务器是否启动
systemctl status im-server

# 检查端口是否被占用
netstat -tuln | grep 8888

# 检查防火墙
iptables -L -n | grep 8888
```

**问题2：消息发送失败**

```bash
# 检查网络连接
ping 127.0.0.1

# 检查服务器日志
tail -f /var/log/im-server.log

# 检查goroutine数量
curl http://localhost:6060/debug/pprof/goroutine?debug=1
```

**问题3：内存泄漏**

```bash
# 使用pprof分析
go tool pprof http://localhost:6060/debug/pprof/heap

# 生成火焰图
go tool pprof -http=:8080 http://localhost:6060/debug/pprof/heap
```

### 3. 版本升级

#### 升级流程

```bash
# 1. 备份当前版本
cp im-server im-server.backup

# 2. 停止服务
systemctl stop im-server

# 3. 部署新版本
cp im-server-new im-server

# 4. 启动服务
systemctl start im-server

# 5. 验证
systemctl status im-server
```

#### 回滚方案

```bash
# 如果升级失败，快速回滚
systemctl stop im-server
cp im-server.backup im-server
systemctl start im-server
```

### 4. 数据备份

#### 配置备份

```bash
# 备份配置文件
tar -czf im-config-backup-$(date +%Y%m%d).tar.gz /opt/im-system/config/

# 定期备份脚本
#!/bin/bash
BACKUP_DIR="/backup/im-system"
DATE=$(date +%Y%m%d)
tar -czf $BACKUP_DIR/im-config-$DATE.tar.gz /opt/im-system/config/
find $BACKUP_DIR -name "*.tar.gz" -mtime +7 -delete
```

#### 日志归档

```bash
# 归档旧日志
find /var/log/im-system -name "*.log" -mtime +30 -exec gzip {} \;

# 移动到归档目录
mv /var/log/im-system/*.gz /archive/im-system/
```

### 5. 性能调优

#### 系统参数优化

```bash
# /etc/sysctl.conf
net.core.somaxconn = 65535
net.ipv4.tcp_max_syn_backlog = 65535
net.ipv4.tcp_tw_reuse = 1
net.ipv4.tcp_fin_timeout = 30

# 应用配置
sysctl -p
```

#### Go运行时调优

```go
// 设置GOMAXPROCS
import "runtime"
runtime.GOMAXPROCS(runtime.NumCPU())

// 设置GC参数
debug.SetGCPercent(100)
```

#### 连接参数优化

```go
// 优化TCP连接
conn.SetKeepAlive(true)
conn.SetKeepAlivePeriod(30 * time.Second)
conn.SetNoDelay(true)
```

### 6. 监控告警

#### Prometheus监控

```go
// 添加Prometheus指标
import "github.com/prometheus/client_golang/prometheus"

var (
    onlineUsers = prometheus.NewGauge(prometheus.GaugeOpts{
        Name: "im_online_users",
        Help: "Number of online users",
    })
    
    messagesSent = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "im_messages_sent_total",
        Help: "Total number of messages sent",
    })
)

func init() {
    prometheus.MustRegister(onlineUsers)
    prometheus.MustRegister(messagesSent)
}
```

#### Grafana仪表盘

创建Grafana仪表盘，监控：
- 在线用户数
- 消息发送速率
- 连接数
- CPU/内存使用率
- 响应时间

#### 告警规则

```yaml
# alerting.yml
groups:
  - name: im-system
    rules:
      - alert: HighOnlineUsers
        expr: im_online_users > 10000
        for: 5m
        annotations:
          summary: "在线用户数过高"
      
      - alert: HighMemoryUsage
        expr: process_resident_memory_bytes / 1024 / 1024 > 1024
        for: 10m
        annotations:
          summary: "内存使用超过1GB"
```

---

## 附录

### A. 项目文件结构

```
IMIsystem-master/
├── main.go          # 服务器入口
├── server.go        # 服务器核心逻辑
├── user.go          # 用户模型
├── client.go        # 客户端实现
├── README.md        # 项目说明
└── .gitignore       # Git忽略文件
```

### B. API文档

#### 服务器API

| 方法 | 说明 |
|------|------|
| `NewServer(ip, port)` | 创建服务器实例 |
| `Start()` | 启动服务器 |
| `BroadCast(user, msg)` | 广播消息 |

#### 用户API

| 方法 | 说明 |
|------|------|
| `NewUser(conn, server)` | 创建用户 |
| `Online()` | 用户上线 |
| `Offline()` | 用户下线 |
| `DoMessage(msg)` | 处理消息 |

#### 客户端API

| 方法 | 说明 |
|------|------|
| `NewClient(ip, port)` | 创建客户端 |
| `PublicChat()` | 公聊 |
| `PrivateChat()` | 私聊 |
| `UpdateName()` | 更新用户名 |

### C. 配置参数

| 参数 | 默认值 | 说明 |
|------|--------|------|
| 服务器IP | 127.0.0.1 | 监听地址 |
| 服务器端口 | 8888 | 监听端口 |
| 缓冲区大小 | 2096 | TCP读取缓冲区 |
| 心跳超时 | 1000秒 | 用户超时时间 |

### D. 参考资料

- [Go官方文档](https://golang.org/doc/)
- [Go网络编程](https://golang.org/pkg/net/)
- [Go并发编程](https://golang.org/doc/effective_go.html#concurrency)
- [CSP模型](https://en.wikipedia.org/wiki/Communicating_sequential_processes)

---

## 版本历史

| 版本 | 日期 | 说明 |
|------|------|------|
| 1.0.0 | 2024-01-20 | 初始版本 |

---

## 联系方式

- 项目地址：[GitHub](https://github.com/yourusername/IMIsystem)
- 问题反馈：[Issues](https://github.com/yourusername/IMIsystem/issues)

---

**文档版本**：1.0.0  
**最后更新**：2024-01-20  
**维护者**：IM System Team
