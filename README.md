# ChatSys_GO

一个基于 Go 语言开发的即时通信系统，支持实时聊天、私聊、群聊、消息持久化和安全防护功能。

## 项目简介

ChatSys_GO 是一个轻量级的即时通信系统，采用 C/S 架构，使用 TCP 协议实现客户端与服务器之间的通信。系统具备完善的安全防护机制，包括 XSS 防护、SQL 注入防护、敏感词过滤和限流保护，同时支持消息持久化存储。

## 核心特性

### 实时通信
- ✅ 公聊模式 - 所有在线用户可见
- ✅ 私聊模式 - 点对点私密通信
- ✅ 用户在线状态管理
- ✅ 实时消息广播

### 安全防护
- ✅ XSS 攻击防护（HTML 标签过滤）
- ✅ SQL 注入防护（参数化查询 + 关键词过滤）
- ✅ 敏感词过滤（可配置敏感词列表）
- ✅ 特殊字符过滤（控制字符移除）
- ✅ 用户名格式验证（3-20位，支持中文）

### 性能优化
- ✅ 连接限流（100 次/分钟/IP）
- ✅ 消息限流（30 条消息/分钟/用户）
- ✅ 心跳检测机制（1000秒超时断开）
- ✅ 数据库连接池管理

### 数据持久化
- ✅ SQLite3 数据库存储
- ✅ 消息历史记录查询
- ✅ 私聊记录查询
- ✅ 自动清理旧消息

## 快速开始

### 环境要求

- Go 1.20+
- SQLite3
- Windows/Linux/macOS

### 安装依赖

```bash
# 克隆项目
git clone <repository-url>
cd ChatSys_GO

# 安装依赖
go mod download
go mod tidy
```

### 编译项目

#### 使用 Makefile（推荐）

```bash
# 编译所有
make build

# 编译服务器
make build-server

# 编译客户端
make build-client
```

#### 手动编译

```bash
# 编译服务器
go build -o bin/server.exe cmd/server/main.go

# 编译客户端
go build -o bin/client.exe cmd/client/main.go
```

### 运行项目

#### 方式1：使用 Makefile

```bash
# 终端1：启动服务器
make run-server

# 终端2：启动客户端
make run-client
```

#### 方式2：手动运行

```bash
# 终端1：启动服务器
go run cmd/server/main.go

# 终端2：启动客户端（使用默认参数）
go run cmd/client/main.go

# 终端2：启动客户端（自定义参数）
go run cmd/client/main.go -ip 127.0.0.1 -port 8888
```

#### 方式3：运行编译后的可执行文件

```bash
# 终端1：启动服务器
bin\server.exe

# 终端2：启动客户端
bin\client.exe -ip 127.0.0.1 -port 8888
```

## 使用指南

### 客户端命令

连接成功后，客户端会显示菜单：

```
1. 公聊模式
2. 私聊模式
3. 更换用户名
0. 退出
```

### 功能说明

#### 公聊模式
- 选择菜单 `1` 进入公聊模式
- 输入消息内容，所有在线用户可见
- 输入 `exit` 退出公聊模式

#### 私聊模式
- 选择菜单 `2` 进入私聊模式
- 输入 `who` 查看在线用户列表
- 输入目标用户名开始私聊
- 输入消息内容发送给指定用户
- 输入 `exit` 退出私聊模式

#### 更换用户名
- 选择菜单 `3` 进入用户名修改
- 输入新用户名（3-20位，支持中文、字母、数字、下划线）
- 如果用户名已存在，会提示错误

#### 查看在线用户
- 在任何模式下输入 `who` 查看在线用户列表

## 项目结构

```
ChatSys_GO/
├── cmd/                    # 应用入口
│   ├── server/            # 服务器入口
│   │   └── main.go
│   └── client/            # 客户端入口
│       └── main.go
├── internal/              # 内部包
│   ├── server/            # 服务器核心逻辑
│   │   ├── server.go      # 服务器实现
│   │   └── user.go        # 用户管理
│   └── client/            # 客户端核心逻辑
│       └── client.go      # 客户端实现
├── pkg/                   # 公共包
│   ├── db/                # 数据库操作
│   │   └── db.go
│   ├── logger/            # 日志系统
│   │   └── logger.go
│   └── security/          # 安全防护
│       ├── filter.go      # 消息过滤
│       └── limiter.go     # 限流保护
├── bin/                   # 编译输出目录
├── Makefile              # 构建脚本
├── go.mod                # Go 模块定义
└── README.md             # 项目文档
```

## 配置说明

### 服务器配置

服务器默认监听地址：`127.0.0.1:8888`

可在 [cmd/server/main.go](cmd/server/main.go) 中修改：

```go
server := server.NewServer("127.0.0.1", 8888)
```

### 客户端配置

客户端支持命令行参数：

```bash
# 使用默认配置
client.exe

# 自定义服务器地址
client.exe -ip 192.168.1.100 -port 8888
```

### 限流配置

可在 [pkg/security/limiter.go](pkg/security/limiter.go) 中调整：

```go
// 连接限流：100 次/分钟/IP
var ConnectionLimiter = &RateLimiter{
    requests: make(map[string]int),
    window:   time.Minute,
    limit:    100,
}

// 消息限流：30 条消息/分钟/用户
var MessageLimiter = &MessageLimiterStruct{
    messages: make(map[string][]time.Time),
    window:   time.Minute,
    limit:    30,
}
```

### 数据库配置

数据库文件：`im_system.db`（自动创建）

可在 [pkg/db/db.go](pkg/db/db.go) 中配置连接池：

```go
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

## 开发指南

### 代码规范

- 遵循 Go 官方代码规范
- 使用有意义的变量名和函数名
- 每个函数只做一件事
- 保持代码简洁易读

### 测试

```bash
# 运行测试
make test

# 或手动运行
go test -v ./...
```

### 代码检查

```bash
# 格式化代码
make fmt

# 代码检查
make vet
```

### 清理编译产物

```bash
# 清理编译产物
make clean
```

## 常见问题

### CGO 编译错误

如果遇到 `cc1.exe: sorry, unimplemented: 64-bit mode not compiled in` 错误：

1. 安装 MinGW-w64 或 TDM-GCC
2. 将编译器 bin 目录添加到系统 PATH
3. 重启终端，重新编译

### 数据库连接失败

确保项目目录有写权限，数据库文件会自动创建。

### 客户端无法连接服务器

检查：
1. 服务器是否已启动
2. 防火墙是否阻止连接
3. 服务器地址和端口是否正确

## 技术栈

- **语言**：Go 1.20+
- **数据库**：SQLite3
- **网络协议**：TCP
- **并发模型**：Goroutine + Channel
- **日志**：标准库 log 包
- **构建工具**：Makefile


## 更新日志

### v1.0.0 (2024-01-25)
- 初始版本发布
- 实现基础聊天功能
- 添加安全防护机制
- 支持消息持久化

