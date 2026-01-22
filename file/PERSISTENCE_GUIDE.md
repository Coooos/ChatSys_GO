# 消息持久化功能使用指南

## 📋 功能概述

为IM系统添加了消息持久化功能，所有聊天记录都会自动保存到SQLite数据库中。

---

## 🚀 快速开始

### 1. 安装依赖

```bash
go get github.com/mattn/go-sqlite3
```

### 2. 启动服务器

```bash
go run .
```

首次启动会自动创建 `im_system.db` 数据库文件。

### 3. 查看数据库

```bash
# 使用SQLite命令行工具
sqlite3 im_system.db

# 查看表结构
.schema messages

# 查询所有消息
SELECT * FROM messages;

# 查询公聊消息
SELECT * FROM messages WHERE message_type = 'public';

# 查询私聊消息
SELECT * FROM messages WHERE message_type = 'private';

# 退出
.quit
```

---

## 📊 数据库结构

### messages 表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | INTEGER | 消息ID（自增主键） |
| sender | TEXT | 发送者用户名 |
| receiver | TEXT | 接收者用户名（NULL表示公聊） |
| content | TEXT | 消息内容 |
| message_type | TEXT | 消息类型（public/private） |
| timestamp | DATETIME | 发送时间 |

---

## 💻 使用示例

### 查询历史消息

在客户端中添加历史消息查询功能：

```go
// 在 client.go 中添加
func (client *Client) GetHistory() {
	fmt.Println("===== 历史消息 =====")
	fmt.Println("1. 查看所有历史")
	fmt.Println("2. 查看私聊历史")
	fmt.Println("0. 返回")
	
	var choice int
	fmt.Scanln(&choice)
	
	switch choice {
	case 1:
		client.GetAllHistory()
	case 2:
		client.GetPrivateHistory()
	}
}

func (client *Client) GetAllHistory() {
	msg := "history|all\n"
	_, err := client.conn.Write([]byte(msg))
	if err != nil {
		fmt.Println("查询失败:", err)
	}
}

func (client *Client) GetPrivateHistory() {
	fmt.Print("请输入对方用户名: ")
	var username string
	fmt.Scanln(&username)
	
	msg := fmt.Sprintf("history|private|%s\n", username)
	_, err := client.conn.Write([]byte(msg))
	if err != nil {
		fmt.Println("查询失败:", err)
	}
}
```

在服务器中添加处理逻辑：

```go
// 在 User.DoMessage 中添加
func (this *User) DoMessage(msg string) {
	if msg == "who" {
		// ... 原有逻辑
	} else if len(msg) > 8 && msg[:8] == "history|" {
		parts := strings.Split(msg, "|")
		if parts[1] == "all" {
			this.GetAllHistory()
		} else if parts[1] == "private" {
			this.GetPrivateHistory(parts[2])
		}
	}
	// ... 其他逻辑
}

func (this *User) GetAllHistory() {
	messages, err := GetHistoryMessages(this.Name, 50)
	if err != nil {
		this.SendMsg("查询历史消息失败\n")
		return
	}
	
	this.SendMsg("=== 历史消息（最近50条）===\n")
	for _, msg := range messages {
		timeStr := msg.Timestamp.Format("2006-01-02 15:04:05")
		if msg.Receiver == "" {
			this.SendMsg(fmt.Sprintf("[%s] %s: %s\n", timeStr, msg.Sender, msg.Content))
		} else {
			this.SendMsg(fmt.Sprintf("[%s] %s -> %s: %s\n", timeStr, msg.Sender, msg.Receiver, msg.Content))
		}
	}
	this.SendMsg("=== 历史消息结束 ===\n")
}

func (this *User) GetPrivateHistory(username string) {
	messages, err := GetPrivateHistory(this.Name, username, 50)
	if err != nil {
		this.SendMsg("查询私聊历史失败\n")
		return
	}
	
	this.SendMsg(fmt.Sprintf("=== 与 %s 的私聊记录（最近50条）===\n", username))
	for _, msg := range messages {
		timeStr := msg.Timestamp.Format("2006-01-02 15:04:05")
		this.SendMsg(fmt.Sprintf("[%s] %s: %s\n", timeStr, msg.Sender, msg.Content))
	}
	this.SendMsg("=== 私聊记录结束 ===\n")
}
```

---

## 🔧 高级功能

### 1. 定期清理旧消息

```go
// 在 main.go 中添加定时清理
func main() {
	InitLogger()
	LogInfo("IM系统启动中...")

	err := InitDB()
	if err != nil {
		LogError("数据库初始化失败: %v", err)
		return
	}
	defer CloseDB()

	// 每天清理30天前的消息
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		
		for range ticker.C {
			err := CleanOldMessages(30)
			if err != nil {
				LogError("清理旧消息失败: %v", err)
			}
		}
	}()

	server := NewServer("127.0.0.1", 8888)
	server.Start()
}
```

### 2. 消息统计

```go
// 查询用户消息统计
func (this *User) GetMessageStats() {
	count, err := GetMessageCount(this.Name)
	if err != nil {
		this.SendMsg("查询消息统计失败\n")
		return
	}
	
	this.SendMsg(fmt.Sprintf("您共发送了 %d 条消息\n", count))
}
```

### 3. 关键词搜索

```go
// 在 database.go 中添加
func SearchMessages(keyword string, limit int) ([]Message, error) {
	query := `
		SELECT id, sender, receiver, content, message_type, timestamp
		FROM messages
		WHERE content LIKE ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := db.Query(query, "%"+keyword+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var msg Message
		var receiver sql.NullString
		
		err := rows.Scan(
			&msg.ID,
			&msg.Sender,
			&receiver,
			&msg.Content,
			&msg.MessageType,
			&msg.Timestamp,
		)
		if err != nil {
			return nil, err
		}
		
		if receiver.Valid {
			msg.Receiver = receiver.String
		}
		
		messages = append(messages, msg)
	}

	return messages, nil
}
```

---

## 📈 性能优化建议

### 1. 添加索引

```sql
-- 为常用查询字段添加索引
CREATE INDEX idx_sender ON messages(sender);
CREATE INDEX idx_receiver ON messages(receiver);
CREATE INDEX idx_timestamp ON messages(timestamp);
CREATE INDEX idx_type ON messages(message_type);
```

### 2. 批量插入

```go
// 批量保存消息
func BatchSaveMessages(messages []*Message) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(`
		INSERT INTO messages (sender, receiver, content, message_type)
		VALUES (?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, msg := range messages {
		_, err = stmt.Exec(msg.Sender, msg.Receiver, msg.Content, msg.MessageType)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}
```

### 3. 连接池配置

```go
// 在 InitDB 中添加连接池配置
func InitDB() error {
	var err error
	
	db, err = sql.Open("sqlite3", "./im_system.db")
	if err != nil {
		return fmt.Errorf("打开数据库失败: %v", err)
	}

	err = db.Ping()
	if err != nil {
		return fmt.Errorf("连接数据库失败: %v", err)
	}

	// 配置连接池
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	LogInfo("数据库连接成功")

	err = createTables()
	if err != nil {
		return fmt.Errorf("创建表失败: %v", err)
	}

	return nil
}
```

---

## 🔍 故障排查

### 问题1：数据库文件被锁定

```bash
# 检查是否有其他进程在使用数据库
lsof im_system.db

# 如果有，关闭相关进程
kill -9 <PID>
```

### 问题2：查询速度慢

```sql
-- 检查索引是否生效
EXPLAIN QUERY PLAN SELECT * FROM messages WHERE sender = '张三';

-- 如果没有使用索引，添加索引
CREATE INDEX idx_sender ON messages(sender);
```

### 问题3：数据库文件过大

```go
// 定期清理旧数据
func CleanOldMessages(days int) error {
	query := `
		DELETE FROM messages
		WHERE timestamp < datetime('now', '-' || ? || ' days')
	`

	result, err := db.Exec(query, days)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	LogInfo("清理了 %d 条旧消息", rowsAffected)

	return nil
}

// 执行清理
CleanOldMessages(30)  // 清理30天前的消息
```

---

## 📝 最佳实践

### 1. 错误处理

```go
// 始终检查错误
err := SaveMessage(message)
if err != nil {
    LogError("保存消息失败: %v", err)
    // 不要因为保存失败而中断消息发送
}
```

### 2. 异步保存

```go
// 使用goroutine异步保存，不阻塞消息发送
go func() {
    err := SaveMessage(message)
    if err != nil {
        LogError("保存消息失败: %v", err)
    }
}()
```

### 3. 数据备份

```bash
# 定期备份数据库
cp im_system.db im_system_backup_$(date +%Y%m%d).db

# 使用脚本自动备份
#!/bin/bash
BACKUP_DIR="/backup/im"
DATE=$(date +%Y%m%d)
cp im_system.db $BACKUP_DIR/im_system_$DATE.db
find $BACKUP_DIR -name "*.db" -mtime +7 -delete
```

---

## 🎯 总结

### 已实现的功能

✅ 自动保存所有聊天记录到SQLite数据库  
✅ 区分公聊和私聊消息  
✅ 支持查询历史消息  
✅ 支持查询私聊记录  
✅ 消息统计功能  
✅ 定期清理旧消息  

### 后续可扩展功能

🔲 用户认证系统  
🔲 离线消息推送  
🔲 消息加密  
🔲 文件传输记录  
🔲 群组消息记录  

---

## 📞 常见问题

**Q: 数据库文件在哪里？**  
A: 在项目根目录下，文件名为 `im_system.db`

**Q: 如何查看数据库内容？**  
A: 使用 `sqlite3 im_system.db` 命令

**Q: 数据库会自动创建吗？**  
A: 是的，首次启动服务器时会自动创建

**Q: 如何迁移到MySQL？**  
A: 修改 database.go 中的驱动和连接字符串即可

**Q: 消息会丢失吗？**  
A: 不会，所有消息都会保存到数据库

---

**文档版本**: 1.0.0  
**最后更新**: 2024-01-21
