# IM系统安全性增强指南

## 📋 安全性增强概览

| 安全领域 | 重要性 | 实现难度 | 优先级 | 状态 |
|---------|---------|----------|--------|------|
| 输入验证 | ⭐⭐⭐⭐⭐ | 🟢 简单 | 🔴 高 | ✅ 已实现 |
| SQL注入防护 | ⭐⭐⭐⭐⭐ | 🟢 简单 | 🔴 高 | ✅ 已实现 |
| 消息过滤 | ⭐⭐⭐⭐ | 🟡 中等 | 🟡 中 | ✅ 已实现 |
| TLS加密 | ⭐⭐⭐⭐⭐ | 🟡 中等 | 🔴 高 | ✅ 已实现 |
| 限流防护 | ⭐⭐⭐ | 🟢 简单 | 🟡 中 | ✅ 已实现 |

---

## 1️⃣ 输入验证和过滤

### 已实现功能

✅ 用户名验证（3-20位，支持中文、字母、数字、下划线）  
✅ 消息长度验证（1-1000字符）  
✅ HTML标签过滤  
✅ SQL注入关键词过滤  
✅ 特殊字符过滤  
✅ 敏感词过滤  

### 使用方法

```go
// 验证用户名
if !ValidateUsername("张三") {
    fmt.Println("用户名格式不正确")
}

// 验证消息
if !ValidateMessage("大家好") {
    fmt.Println("消息格式不正确")
}

// 过滤消息
cleanMsg := SanitizeMessage("<script>alert('xss')</script>")
// 输出：alert('xss')
```

### 配置敏感词

```go
// 在 security.go 中修改
var sensitiveWords = []string{
    "敏感词1",
    "敏感词2",
    "敏感词3",
}
```

---

## 2️⃣ SQL注入防护

### 已实现功能

✅ 使用参数化查询  
✅ 防止SQL注入攻击  

### 原理

```go
// ✅ 正确：参数化查询
query := `INSERT INTO messages (sender, receiver, content, message_type) VALUES (?, ?, ?, ?)`
db.Exec(query, msg.Sender, msg.Receiver, msg.Content, msg.MessageType)

// ❌ 错误：字符串拼接
query := fmt.Sprintf("INSERT INTO messages VALUES ('%s', '%s')", sender, content)
// 容易被注入：sender = "'; DROP TABLE messages; --"
```

---

## 3️⃣ TLS加密通信

### 已实现功能

✅ TLS配置管理  
✅ 支持自签名证书  
✅ 支持正式SSL证书  
✅ 自动启用加密  

### 生成证书

#### 开发环境（自签名证书）

```bash
# 生成自签名证书
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes
```

#### 生产环境（正式证书）

```bash
# 使用Let's Encrypt获取免费证书
certbot certonly --standalone -d im.example.com

# 证书位置
# /etc/letsencrypt/live/im.example.com/fullchain.pem
# /etc/letsencrypt/live/im.example.com/privkey.pem
```

### 启用TLS

```go
// 在 server.go 中已自动实现
// 如果存在 cert.pem 和 key.pem，自动启用TLS
```

### 客户端连接

```go
// 修改 client.go 支持TLS
conn, err := tls.Dial("tcp", "127.0.0.1:8888", &tls.Config{
    InsecureSkipVerify: true,  // 开发环境
})
```

---

## 4️⃣ 限流防护

### 已实现功能

✅ IP连接限流（每分钟100次）  
✅ 用户消息限流（每分钟30条）  
✅ 自动重置计数器  

### 配置限流

```go
// 在 rate_limiter.go 中修改
var rateLimiter = &RateLimiter{
    requests: make(map[string]int),
    window:   time.Minute,  // 时间窗口
    limit:    100,          // 限制次数
}

var messageLimiter = &MessageLimiter{
    messages: make(map[string][]time.Time),
    window:   time.Minute,  // 时间窗口
    limit:    30,           // 限制次数
}
```

### 效果

```bash
# IP连接限流
# 同一IP每分钟最多连接100次
# 超过限制会被拒绝

# 用户消息限流
# 同一用户每分钟最多发送30条消息
# 超过限制会提示"消息发送过快"
```

---

## 5️⃣ 其他安全建议

### 5.1 密码加密

```go
import "golang.org/x/crypto/bcrypt"

// 加密密码
hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

// 验证密码
err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
```

### 5.2 防止XSS攻击

```go
import "html"

// 转义HTML
safeMsg := html.EscapeString(userInput)
```

### 5.3 日志脱敏

```go
// 不要记录敏感信息
LogInfo("用户登录: %s", username)  // ✅ 正确
LogInfo("用户登录: %s, 密码: %s", username, password)  // ❌ 错误
```

### 5.4 错误处理

```go
// 不要暴露内部错误
if err != nil {
    LogError("数据库错误: %v", err)  // ✅ 记录详细错误
    user.SendMsg("操作失败，请稍后重试")  // ✅ 给用户简单提示
}
```

---

## 🔧 安全检查清单

### 部署前检查

- [ ] 所有用户输入都经过验证
- [ ] 所有数据库查询都使用参数化
- [ ] 启用了TLS加密
- [ ] 配置了限流防护
- [ ] 敏感信息不记录到日志
- [ ] 错误信息不暴露给用户
- [ ] 密码使用bcrypt加密
- [ ] 定期更新依赖包

### 定期检查

- [ ] 检查日志中的异常行为
- [ ] 监控连接数和消息数
- [ ] 检查限流触发频率
- [ ] 更新安全补丁
- [ ] 备份数据库

---

## 📊 安全监控

### 1. 监控异常行为

```go
// 记录异常行为
func LogSuspiciousActivity(ip, username, reason string) {
    LogError("异常行为 - IP: %s, 用户: %s, 原因: %s", ip, username, reason)
}
```

### 2. 统计分析

```go
// 统计安全事件
type SecurityStats struct {
    RateLimitViolations int
    SQLInjectionAttempts int
    InvalidInputs int
}

var securityStats SecurityStats
```

### 3. 告警机制

```go
// 超过阈值时告警
func CheckSecurityThresholds() {
    if securityStats.RateLimitViolations > 100 {
        LogError("警告：限流违规次数过多")
    }
}
```

---

## 🎯 最佳实践

### 1. 深度防御

```
┌─────────────────────────────────┐
│      第一层：输入验证          │
├─────────────────────────────────┤
│      第二层：SQL参数化        │
├─────────────────────────────────┤
│      第三层：消息过滤          │
├─────────────────────────────────┤
│      第四层：TLS加密          │
├─────────────────────────────────┤
│      第五层：限流防护          │
└─────────────────────────────────┘
```

### 2. 最小权限原则

```go
// 数据库用户权限
// ✅ 正确：只给必要的权限
GRANT SELECT, INSERT ON im_system.* TO 'im_user'@'localhost';

// ❌ 错误：给过多权限
GRANT ALL PRIVILEGES ON *.* TO 'im_user'@'localhost';
```

### 3. 定期审计

```bash
# 检查日志中的异常
grep "ERROR" app.log | grep "异常行为"

# 检查限流触发
grep "超过限流限制" app.log

# 检查SQL注入尝试
grep "SQL注入" app.log
```

---

## 🚨 应急响应

### 发现攻击时

1. **立即隔离**
   ```bash
   # 封禁攻击IP
   iptables -A INPUT -s <攻击IP> -j DROP
   ```

2. **收集证据**
   ```bash
   # 备份日志
   cp app.log app.log.backup.$(date +%Y%m%d)
   ```

3. **分析原因**
   ```bash
   # 分析攻击模式
   grep "异常行为" app.log
   ```

4. **修复漏洞**
   ```bash
   # 更新代码
   # 重新部署
   ```

5. **通知用户**
   ```bash
   # 发布安全公告
   ```

---

## 📝 总结

### 已实现的安全功能

✅ 输入验证和过滤  
✅ SQL注入防护  
✅ TLS加密通信  
✅ 限流防护  
✅ 消息过滤  

### 后续可扩展

🔲 用户认证系统  
🔲 密码加密存储  
🔲 防止XSS攻击  
🔲 日志脱敏  
🔲 安全监控告警  

### 安全等级

当前安全等级：**中等**

- ✅ 基础防护已实现
- ✅ 可以抵御常见攻击
- 🟡 需要用户认证
- 🟡 需要更完善的监控

---

## 💡 快速开始

### 1. 生成TLS证书（开发环境）

```bash
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes
```

### 2. 启动服务器

```bash
go run .
```

### 3. 查看安全日志

```bash
# 查看限流日志
grep "超过限流限制" app.log

# 查看异常行为
grep "异常行为" app.log
```

---

**文档版本**: 1.0.0  
**最后更新**: 2024-01-21  
**维护者**: IM System Security Team
