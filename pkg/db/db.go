// 使用参数化查询，实现了 SQL 注入防护
/*
| 步骤 | 传统拼接 | 参数化查询 |
|------|--------|----------|
| 1. 构造 SQL | `"SELECT * FROM t WHERE name = '" + input + "'"` | `"SELECT * FROM t WHERE name = ?"` |
| 2. 发送给 DB | 整个字符串一次性发送 | 先发送 SQL 模板，再发送参数 |
| 3. DB 解析 | 把整个字符串当 SQL 代码解析 | 先解析 SQL 结构，再把参数当数据绑定 |
| 4. 执行 | 恶意输入可能改变逻辑 | 恶意输入只是“值”，不影响逻辑 |
*/
package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"ChatSys_GO/pkg/logger"
)

var db *sql.DB

// 初始化数据库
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

	logger.LogInfo("数据库连接成功")

	err = createTables()
	if err != nil {
		return fmt.Errorf("创建表失败: %v", err)
	}

	// 在 InitDB 中配置连接池
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return nil
}

// 创建数据表
func createTables() error {
	createMessagesTable := `
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sender TEXT NOT NULL,
		receiver TEXT,
		content TEXT NOT NULL,
		message_type TEXT NOT NULL,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := db.Exec(createMessagesTable)
	if err != nil {
		return err
	}

	logger.LogInfo("数据表创建成功")
	return nil
}

// 消息结构体
type Message struct {
	ID          int
	Sender      string
	Receiver    string
	Content     string
	MessageType string
	Timestamp   time.Time
}

// 保存消息到数据库
func SaveMessage(msg *Message) error {
	query := `
		INSERT INTO messages (sender, receiver, content, message_type)
		VALUES (?, ?, ?, ?)
	`

	result, err := db.Exec(query, msg.Sender, msg.Receiver, msg.Content, msg.MessageType)
	if err != nil {
		return fmt.Errorf("保存消息失败: %v", err)
	}

	id, _ := result.LastInsertId()
	logger.LogDebug("消息已保存到数据库，ID: %d", id)

	return nil
}

// 查询历史消息
func GetHistoryMessages(username string, limit int) ([]Message, error) {
	query := `
		SELECT id, sender, receiver, content, message_type, timestamp
		FROM messages
		WHERE sender = ? OR receiver = ? OR receiver IS NULL
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := db.Query(query, username, username, limit)
	if err != nil {
		return nil, fmt.Errorf("查询历史消息失败: %v", err)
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

// 查询私聊历史
func GetPrivateHistory(username1, username2 string, limit int) ([]Message, error) {
	query := `
		SELECT id, sender, receiver, content, message_type, timestamp
		FROM messages
		WHERE (sender = ? AND receiver = ?) OR (sender = ? AND receiver = ?)
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := db.Query(query, username1, username2, username2, username1, limit)
	if err != nil {
		return nil, fmt.Errorf("查询私聊历史失败: %v", err)
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var msg Message
		err := rows.Scan(
			&msg.ID,
			&msg.Sender,
			&msg.Receiver,
			&msg.Content,
			&msg.MessageType,
			&msg.Timestamp,
		)
		if err != nil {
			return nil, err
		}

		messages = append(messages, msg)
	}

	return messages, nil
}

// 统计消息数量
func GetMessageCount(username string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM messages
		WHERE sender = ? OR receiver = ? OR receiver IS NULL
	`

	var count int
	err := db.QueryRow(query, username, username).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// 清理旧消息（保留最近N天）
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
	logger.LogInfo("清理了 %d 条旧消息", rowsAffected)

	return nil
}

// 关闭数据库连接
func CloseDB() {
	if db != nil {
		db.Close()
		logger.LogInfo("数据库连接已关闭")
	}
}
