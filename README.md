# ChatSys_GO - Go即时通讯系统

一个基于 Go 语言开发的轻量级即时通讯系统，采用 C/S 架构，支持实时消息广播、私密聊天、用户管理等功能。

## 功能特性

### 核心功能
- 实时消息广播（公聊模式）
- 点对点私密聊天
- 用户在线状态管理
- 用户重命名功能
- 在线用户查询
- 心跳检测与超时处理

### 安全特性
- TLS 加密通信支持
- 连接限流保护（100次/分钟）
- 消息发送限流（30条/分钟）
- 输入验证与过滤
  - 用户名格式验证
  - 消息长度限制
  - HTML 标签过滤（防XSS）
  - 敏感词过滤
  - 特殊字符过滤
- SQL 注入防护（参数化查询）

### 数据持久化
- SQLite3 数据库存储
- 消息历史记录
- 公聊/私聊消息分类
- 支持历史消息查询
- 自动清理旧消息

### 日志系统
- 分级日志（INFO、ERROR、DEBUG）
- 文件持久化
- 控制台实时输出

## 技术栈

- **语言**：Go 1.25.1
- **数据库**：SQLite3
- **网络协议**：TCP
- **并发模型**：Goroutine + Channel
- **加密**：TLS 1.2+

## 项目结构

### 当前结构
```
ChatSys_GO/
├── main.go          # 服务器入口
├── server.go        # 服务器核心逻辑
├── client.go        # 客户端实现
├── user.go          # 用户管理
├── database.go      # 数据库操作
├── security.go      # 安全验证与过滤
├── rate_limiter.go  # 限流保护
├── logger.go        # 日志系统
├── tls_config.go    # TLS配置
├── go.mod           # Go模块依赖
├── go.sum           # 依赖校验
└── file/            # 文档目录
    ├── README.md
    ├── 数据库.md
    ├── 日志.md
    └── 安全.md
```

### 推荐的扩展结构
```
ChatSys_GO/
├── cmd/                    # 命令行入口
│   ├── server/            # 服务器启动
│   │   └── main.go
│   └── client/            # 客户端启动
│       └── main.go
├── internal/              # 内部业务逻辑
│   ├── server/           # 服务器核心
│   │   ├── server.go
│   │   └── handler.go
│   ├── client/           # 客户端核心
│   │   └── client.go
│   ├── user/             # 用户模块
│   │   ├── user.go
│   │   ├── auth.go       # 认证相关
│   │   └── profile.go    # 用户资料
│   ├── message/          # 消息模块
│   │   ├── message.go
│   │   ├── types.go      # 消息类型
│   │   └── handler.go    # 消息处理
│   ├── group/            # 群组模块
│   │   ├── group.go
│   │   └── member.go
│   ├── friend/           # 好友模块
│   │   └── friend.go
│   ├── file/             # 文件传输模块
│   │   └── transfer.go
│   ├── notification/     # 通知模块
│   │   └── notification.go
│   └── search/           # 搜索模块
│       └── search.go
├── pkg/                  # 公共包
│   ├── database/         # 数据库
│   │   ├── db.go
│   │   ├── models.go     # 数据模型
│   │   └── migrations/   # 数据库迁移
│   ├── security/         # 安全
│   │   ├── validator.go
│   │   ├── filter.go
│   │   └── crypto.go     # 加密相关
│   ├── limiter/          # 限流
│   │   └── rate_limiter.go
│   ├── logger/           # 日志
│   │   └── logger.go
│   ├── config/           # 配置
│   │   └── config.go
│   └── utils/            # 工具函数
│       └── utils.go
├── api/                  # API接口（如需Web端）
│   └── http/
│       └── router.go
├── config/               # 配置文件
│   ├── config.yaml
│   └── config.dev.yaml
├── scripts/              # 脚本
│   ├── migrate.sh       # 数据库迁移
│   └── build.sh         # 构建脚本
├── docs/                 # 文档
│   ├── README.md
│   ├── API.md
│   └── ARCHITECTURE.md
├── test/                 # 测试
│   └── integration/
├── go.mod
├── go.sum
└── Makefile
```

## 功能拓展方案

### 1. 用户系统增强

#### 1.1 用户注册与登录
**功能描述**：实现完整的用户注册、登录、登出流程

**实现要点**：
- 密码加密存储（bcrypt）
- JWT Token 认证
- 登录状态保持
- 多设备登录管理

**数据库设计**：
```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    email TEXT UNIQUE,
    phone TEXT UNIQUE,
    avatar TEXT,
    signature TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    last_login DATETIME
);

CREATE TABLE sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    token TEXT UNIQUE NOT NULL,
    device_info TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    expires_at DATETIME NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

**新增文件**：
- `internal/user/auth.go` - 认证逻辑
- `pkg/security/crypto.go` - 密码加密

#### 1.2 用户资料管理
**功能描述**：支持用户头像、个性签名等资料管理

**实现要点**：
- 头像上传与存储
- 资料修改权限控制
- 资料缓存机制

**新增文件**：
- `internal/user/profile.go` - 资料管理
- `pkg/storage/` - 文件存储

#### 1.3 好友系统
**功能描述**：添加好友、删除好友、好友列表、好友分组

**实现要点**：
- 好友申请流程
- 好友状态管理（待确认、已添加、已拉黑）
- 好友分组功能

**数据库设计**：
```sql
CREATE TABLE friendships (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    friend_id INTEGER NOT NULL,
    status TEXT DEFAULT 'pending',
    group_name TEXT DEFAULT '默认分组',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (friend_id) REFERENCES users(id),
    UNIQUE(user_id, friend_id)
);

CREATE TABLE friend_requests (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    from_user_id INTEGER NOT NULL,
    to_user_id INTEGER NOT NULL,
    message TEXT,
    status TEXT DEFAULT 'pending',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (from_user_id) REFERENCES users(id),
    FOREIGN KEY (to_user_id) REFERENCES users(id)
);
```

**新增文件**：
- `internal/friend/friend.go` - 好友管理

### 2. 消息功能增强

#### 2.1 消息撤回
**功能描述**：支持发送者在一定时间内撤回消息

**实现要点**：
- 撤回时间限制（如2分钟）
- 撤回消息标记
- 已读消息不可撤回

**数据库设计**：
```sql
ALTER TABLE messages ADD COLUMN is_revoked BOOLEAN DEFAULT 0;
ALTER TABLE messages ADD COLUMN revoked_at DATETIME;
```

**消息协议**：
```
revoke|消息ID
```

#### 2.2 消息已读回执
**功能描述**：显示消息是否已被对方阅读

**实现要点**：
- 已读状态记录
- 实时推送已读状态
- 已读回执去重

**数据库设计**：
```sql
CREATE TABLE message_reads (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    message_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    read_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (message_id) REFERENCES messages(id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    UNIQUE(message_id, user_id)
);
```

**消息协议**：
```
read|消息ID
```

#### 2.3 消息类型扩展
**功能描述**：支持多种消息类型

**消息类型**：
- 文本消息（已有）
- 图片消息
- 语音消息
- 文件消息
- 表情消息
- 位置消息
- 引用回复消息

**数据库设计**：
```sql
ALTER TABLE messages ADD COLUMN msg_type TEXT DEFAULT 'text';
ALTER TABLE messages ADD COLUMN extra_data TEXT;
```

**消息协议**：
```
msg|类型|内容|额外数据
```

**新增文件**：
- `internal/message/types.go` - 消息类型定义

#### 2.4 表情包系统
**功能描述**：支持自定义表情包和系统表情

**实现要点**：
- 表情包上传
- 表情分类管理
- 表情缓存

**数据库设计**：
```sql
CREATE TABLE emojis (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    category TEXT DEFAULT 'default',
    user_id INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

#### 2.5 文件传输
**功能描述**：支持文件上传、下载、传输

**实现要点**：
- 文件分片传输
- 断点续传
- 传输进度显示
- 文件类型限制
- 文件大小限制

**数据库设计**：
```sql
CREATE TABLE files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL,
    file_path TEXT NOT NULL,
    file_size INTEGER NOT NULL,
    file_type TEXT NOT NULL,
    uploader_id INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (uploader_id) REFERENCES users(id)
);
```

**消息协议**：
```
file|文件ID|文件名|文件大小
```

**新增文件**：
- `internal/file/transfer.go` - 文件传输
- `pkg/storage/` - 文件存储

#### 2.6 消息搜索
**功能描述**：支持按关键词、时间、发送者搜索消息

**实现要点**：
- 全文索引
- 搜索结果分页
- 搜索历史记录

**数据库设计**：
```sql
CREATE VIRTUAL TABLE messages_fts USING fts5(
    content,
    sender,
    tokenize='porter unicode61'
);

CREATE TRIGGER messages_fts_insert AFTER INSERT ON messages BEGIN
    INSERT INTO messages_fts(rowid, content, sender)
    VALUES (new.id, new.content, new.sender);
END;
```

**新增文件**：
- `internal/search/search.go` - 搜索功能

#### 2.7 消息转发
**功能描述**：支持将消息转发给其他用户或群组

**实现要点**：
- 转发消息标记
- 转发次数限制
- 转发历史记录

**消息协议**：
```
forward|原消息ID|目标用户
```

#### 2.8 引用回复
**功能描述**：支持引用某条消息进行回复

**实现要点**：
- 引用消息存储
- 引用消息展示
- 引用消息跳转

**数据库设计**：
```sql
ALTER TABLE messages ADD COLUMN reply_to_id INTEGER;
ALTER TABLE messages ADD COLUMN reply_to_content TEXT;
```

**消息协议**：
```
reply|被回复消息ID|回复内容
```

### 3. 群组功能

#### 3.1 群组管理
**功能描述**：创建群组、解散群组、群组设置

**实现要点**：
- 群组权限管理（群主、管理员、成员）
- 群组公告
- 群组头像
- 群组二维码

**数据库设计**：
```sql
CREATE TABLE groups (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    avatar TEXT,
    description TEXT,
    owner_id INTEGER NOT NULL,
    max_members INTEGER DEFAULT 500,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (owner_id) REFERENCES users(id)
);

CREATE TABLE group_members (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    role TEXT DEFAULT 'member',
    nickname TEXT,
    joined_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (group_id) REFERENCES groups(id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    UNIQUE(group_id, user_id)
);

CREATE TABLE group_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id INTEGER NOT NULL,
    sender_id INTEGER NOT NULL,
    content TEXT NOT NULL,
    message_type TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (group_id) REFERENCES groups(id),
    FOREIGN KEY (sender_id) REFERENCES users(id)
);
```

**消息协议**：
```
group|群组ID|消息内容
create_group|群组名称|群组描述
join_group|群组ID
leave_group|群组ID
```

**新增文件**：
- `internal/group/group.go` - 群组管理
- `internal/group/member.go` - 成员管理

#### 3.2 群组权限
**功能描述**：群主和管理员的不同权限

**权限列表**：
- 群主：所有权限
- 管理员：踢人、禁言、发布公告
- 成员：发言、查看消息

#### 3.3 群组禁言
**功能描述**：管理员可以禁言群成员

**数据库设计**：
```sql
CREATE TABLE group_mutes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    muted_by INTEGER NOT NULL,
    reason TEXT,
    muted_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    expire_at DATETIME,
    FOREIGN KEY (group_id) REFERENCES groups(id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (muted_by) REFERENCES users(id)
);
```

### 4. 系统功能

#### 4.1 系统公告
**功能描述**：管理员发布系统公告

**数据库设计**：
```sql
CREATE TABLE announcements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    type TEXT DEFAULT 'info',
    created_by INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    expires_at DATETIME,
    FOREIGN KEY (created_by) REFERENCES users(id)
);
```

**消息协议**：
```
announcement|公告ID
```

#### 4.2 敏感词动态管理
**功能描述**：支持动态添加、删除敏感词

**数据库设计**：
```sql
CREATE TABLE sensitive_words (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    word TEXT UNIQUE NOT NULL,
    level INTEGER DEFAULT 1,
    created_by INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (created_by) REFERENCES users(id)
);
```

**新增文件**：
- `pkg/security/word_filter.go` - 敏感词过滤

#### 4.3 黑名单功能
**功能描述**：用户可以拉黑其他用户

**数据库设计**：
```sql
CREATE TABLE blacklist (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    blocked_user_id INTEGER NOT NULL,
    reason TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (blocked_user_id) REFERENCES users(id),
    UNIQUE(user_id, blocked_user_id)
);
```

#### 4.4 消息审核
**功能描述**：对敏感消息进行审核

**数据库设计**：
```sql
CREATE TABLE message_audit (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    message_id INTEGER NOT NULL,
    status TEXT DEFAULT 'pending',
    reviewer_id INTEGER,
    reviewed_at DATETIME,
    reason TEXT,
    FOREIGN KEY (message_id) REFERENCES messages(id),
    FOREIGN KEY (reviewer_id) REFERENCES users(id)
);
```

### 5. 实时交互增强

#### 5.1 正在输入提示
**功能描述**：显示对方正在输入状态

**消息协议**：
```
typing|目标用户|状态
```

**新增文件**：
- `internal/notification/notification.go` - 通知系统

#### 5.2 在线状态展示
**功能描述**：显示用户的详细在线状态

**状态类型**：
- 在线
- 离开
- 忙碌
- 隐身
- 离线

**数据库设计**：
```sql
ALTER TABLE users ADD COLUMN status TEXT DEFAULT 'offline';
ALTER TABLE users ADD COLUMN status_message TEXT;
```

#### 5.3 用户活动追踪
**功能描述**：记录用户登录、登出等操作

**数据库设计**：
```sql
CREATE TABLE user_activities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    activity_type TEXT NOT NULL,
    ip_address TEXT,
    device_info TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

### 6. 数据分析

#### 6.1 用户统计
**功能描述**：统计用户活跃度、在线时长等

**数据库设计**：
```sql
CREATE TABLE user_statistics (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    date DATE NOT NULL,
    online_duration INTEGER DEFAULT 0,
    messages_sent INTEGER DEFAULT 0,
    messages_received INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    UNIQUE(user_id, date)
);
```

#### 6.2 系统监控
**功能描述**：监控系统性能、连接数等指标

**新增文件**：
- `pkg/monitor/` - 监控模块

### 7. 移动端适配

#### 7.1 移动端客户端
**功能描述**：开发移动端客户端

**技术选型**：
- Flutter（跨平台）
- React Native（跨平台）
- 原生开发（iOS/Android）

#### 7.2 离线消息推送
**功能描述**：用户离线时推送消息

**实现要点**：
- 离线消息存储
- 消息推送服务（如极光推送、个推）
- 推送去重

### 8. 安全性提升

#### 8.1 多因素认证
**功能描述**：支持短信验证码、邮箱验证码等

**数据库设计**：
```sql
CREATE TABLE verification_codes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER,
    code TEXT NOT NULL,
    type TEXT NOT NULL,
    expires_at DATETIME NOT NULL,
    used BOOLEAN DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

#### 8.2 端到端加密
**功能描述**：消息端到端加密

**实现要点**：
- 密钥交换协议
- 消息加密/解密
- 密钥管理

#### 8.3 安全审计日志
**功能描述**：记录所有安全相关操作

**数据库设计**：
```sql
CREATE TABLE security_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER,
    action TEXT NOT NULL,
    ip_address TEXT,
    user_agent TEXT,
    result TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

## 快速开始

### 环境要求
- Go 1.25.1 或更高版本
- Windows/Linux/macOS

### 安装依赖

```bash
go mod download
```

### 启动服务器

```bash
go run main.go server.go user.go database.go security.go rate_limiter.go logger.go tls_config.go
```

服务器默认监听 `127.0.0.1:8888`

### 启动客户端

```bash
go run client.go -ip 127.0.0.1 -port 8888
```

参数说明：
- `-ip`：服务器IP地址（默认 127.0.0.1）
- `-port`：服务器端口（默认 8888）

### TLS 加密配置（可选）

如需启用 TLS 加密，需要准备证书文件：

```bash
# 生成自签名证书（开发环境）
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes
```

将 `cert.pem` 和 `key.pem` 放在项目根目录即可自动启用 TLS。

## 使用说明

### 客户端菜单

启动客户端后，会显示以下菜单：

```
1.公聊模式
2.私聊模式
3.更换用户名
0.退出
```

### 公聊模式
- 选择 `1` 进入公聊模式
- 输入消息内容，所有在线用户都能看到
- 输入 `exit` 退出公聊

### 私聊模式
- 选择 `2` 进入私聊模式
- 输入 `who` 查看在线用户列表
- 输入目标用户名开始私聊
- 输入消息内容，仅目标用户可见
- 输入 `exit` 退出当前私聊

### 更换用户名
- 选择 `3` 更换用户名
- 用户名规则：3-20位，支持中文、字母、数字、下划线

### 查询在线用户
- 在任意模式下输入 `who` 查看所有在线用户

## 消息协议

### 当前协议

| 命令格式 | 功能 | 示例 |
|---------|------|------|
| `who` | 查询在线用户 | `who` |
| `rename\|新名字` | 重命名 | `rename|张三` |
| `to\|目标用户\|消息` | 私聊 | `to|李四|你好` |
| 普通文本 | 公聊 | `大家好` |

### 扩展协议

#### 用户认证
```
login|用户名|密码
register|用户名|密码|邮箱
logout
```

#### 好友系统
```
add_friend|用户名|验证消息
accept_friend|用户ID
reject_friend|用户ID
delete_friend|用户ID
friend_list
```

#### 群组系统
```
create_group|群组名称|群组描述
join_group|群组ID
leave_group|群组ID
group_list
group_members|群组ID
group_msg|群组ID|消息内容
```

#### 消息功能
```
revoke|消息ID
read|消息ID
forward|消息ID|目标用户
reply|被回复消息ID|回复内容
typing|目标用户|状态
search|关键词|时间范围
```

#### 文件传输
```
upload|文件路径
download|文件ID
file|文件ID|文件名|文件大小
```

#### 系统功能
```
announcement|公告ID
blacklist_add|用户ID
blacklist_remove|用户ID
blacklist_list
```

## 安全机制

### 限流保护
- **连接限流**：每个 IP 每分钟最多 100 次连接请求
- **消息限流**：每个用户每分钟最多发送 30 条消息

### 输入验证
- 用户名：3-20字符，仅支持中文、字母、数字、下划线
- 消息：1-1000字符

### 内容过滤
- 自动过滤 HTML 标签
- 自动过滤敏感词
- 移除特殊控制字符

## 数据库

### 当前数据表结构

```sql
CREATE TABLE messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sender TEXT NOT NULL,
    receiver TEXT,
    content TEXT NOT NULL,
    message_type TEXT NOT NULL,
    timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### 扩展数据表

详见各功能模块的数据库设计部分。

### 数据库配置
- 连接池：最大25个连接
- 空闲连接：5个
- 连接生命周期：5分钟

## 日志

日志文件：`app.log`

日志级别：
- `INFO`：一般信息
- `ERROR`：错误信息
- `DEBUG`：调试信息（控制台输出）

## 开发说明

### 代码规范
- 遵循 Go 官方代码规范
- 函数命名采用驼峰命名法
- 公共函数添加注释说明
- 每行代码不超过 80 字符

### 并发模型
- 使用 Goroutine 处理并发连接
- 使用 Channel 实现异步通信
- 使用 RWMutex 保护共享资源

### 开发流程建议

#### 阶段一：基础功能完善（1-2周）
1. 用户注册登录系统
2. 密码加密存储
3. JWT Token 认证
4. 用户资料管理

#### 阶段二：消息功能增强（2-3周）
1. 消息撤回
2. 消息已读回执
3. 表情包系统
4. 文件传输

#### 阶段三：社交功能（2-3周）
1. 好友系统
2. 群组功能
3. 黑名单功能

#### 阶段四：高级功能（3-4周）
1. 消息搜索
2. 消息转发
3. 引用回复
4. 系统公告

#### 阶段五：优化与扩展（持续）
1. 性能优化
2. 安全加固
3. 移动端适配
4. 监控告警

### 重构建议

#### 步骤1：创建新目录结构
```bash
mkdir -p cmd/server cmd/client
mkdir -p internal/{server,client,user,message,group,friend,file,notification,search}
mkdir -p pkg/{database,security,limiter,logger,config,utils}
mkdir -p config scripts docs test
```

#### 步骤2：迁移现有代码
将现有文件按功能模块移动到对应目录

#### 步骤3：添加配置管理
创建 `config/config.yaml`：
```yaml
server:
  ip: "127.0.0.1"
  port: 8888
  tls:
    enabled: false
    cert_file: "cert.pem"
    key_file: "key.pem"

database:
  path: "./im_system.db"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 300

security:
  password_min_length: 6
  token_expire_hours: 24

limiter:
  connection:
    limit: 100
    window: 60
  message:
    limit: 30
    window: 60

logger:
  level: "info"
  file: "app.log"
```

#### 步骤4：添加Makefile
```makefile
.PHONY: run-server run-client build clean test migrate

run-server:
	go run cmd/server/main.go

run-client:
	go run cmd/client/main.go

build:
	go build -o bin/server cmd/server/main.go
	go build -o bin/client cmd/client/main.go

clean:
	rm -rf bin/

test:
	go test ./...

migrate:
	go run scripts/migrate.go
```

## 扩展路线图

### 短期目标（1-3个月）
- [ ] 用户注册登录系统
- [ ] 好友系统
- [ ] 消息撤回功能
- [ ] 表情包系统
- [ ] 文件传输功能

### 中期目标（3-6个月）
- [ ] 群组功能
- [ ] 消息已读回执
- [ ] 消息搜索
- [ ] 消息转发
- [ ] 引用回复
- [ ] 系统公告

### 长期目标（6-12个月）
- [ ] 移动端客户端
- [ ] 离线消息推送
- [ ] 端到端加密
- [ ] 语音/视频通话
- [ ] 多语言支持
- [ ] 国际化

## 常见问题

### Q: 如何修改服务器监听地址和端口？
A: 修改 `config/config.yaml` 中的 server 配置，或修改代码中的 `NewServer()` 参数

### Q: 如何调整限流阈值？
A: 修改 `config/config.yaml` 中的 limiter 配置

### Q: 数据库文件在哪里？
A: 默认在项目根目录下生成 `im_system.db`

### Q: 如何清理历史消息？
A: 调用 `CleanOldMessages(days)` 函数，或配置定时任务

### Q: 如何添加新的消息类型？
A: 在 `internal/message/types.go` 中定义新类型，并在 `DoMessage()` 中添加处理逻辑

### Q: 如何实现群组功能？
A: 参考"群组功能"章节的数据库设计和消息协议

### Q: 如何部署到生产环境？
A: 参考"部署架构"章节，建议使用 Docker 容器化部署

## 许可证

本项目仅供学习和研究使用。

## 作者

ChatSys_GO 开发团队

## 更新日志

### v1.0.0 (2024)
- 初始版本发布
- 实现基础聊天功能
- 添加数据库持久化
- 实现安全防护机制
- 添加限流保护
- 支持 TLS 加密

### v2.0.0 (规划中)
- 用户注册登录系统
- 好友系统
- 群组功能
- 消息撤回
- 文件传输
