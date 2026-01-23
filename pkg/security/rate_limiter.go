// 限流保护
package security

import (
	"ChatSys_GO/pkg/logger"
	"sync"
	"time"
)

type RateLimiter struct {
	requests map[string]int // key: IP, value: 当前窗口内请求数
	mu       sync.Mutex     // 保护并发读写
	window   time.Duration  // 时间窗口（如 1 分钟）
	limit    int            // 最大允许请求数（如 100 次/分钟）
}

// 使用了这些函数但没有 import：
ValidateMessage()
SanitizeMessage()
ValidateUsername()
SaveMessage()// 全局实例
var ConnectionLimiter = &RateLimiter{
	requests: make(map[string]int),
	window:   time.Minute,
	limit:    100,
}

// 判断是否允许请求
func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	count, exists := rl.requests[ip]
	if !exists {
		// 第一次访问：记录 1 次，并启动一个 goroutine 在 window 后清理
		rl.requests[ip] = 1
		go rl.reset(ip) // ⚠️ 注意：这里启动 goroutine
		return true
	}

	if count >= rl.limit {
		logger.LogError("IP %s 超过限流限制", ip)
		return false
	}

	rl.requests[ip]++
	return true
}

// 定时清理计数
func (rl *RateLimiter) Reset(ip string) {
	time.Sleep(rl.window) // 等待一个完整窗口
	rl.mu.Lock()
	delete(rl.requests, ip) // 直接删除该 IP 的记录
	rl.mu.Unlock()
}

type MessageLimiter struct {
	messages map[string][]time.Time
	mu       sync.Mutex
	window   time.Duration
	limit    int
}

var MessageLimiter = &MessageLimiter{
	messages: make(map[string][]time.Time),
	window:   time.Minute,
	limit:    30,
}

func (ml *MessageLimiter) Allow(username string) bool {
	ml.mu.Lock()
	defer ml.mu.Unlock()

	now := time.Now()
	times, exists := ml.messages[username]
	if !exists {
		ml.messages[username] = []time.Time{now}
		return true
	}

	var validTimes []time.Time
	for _, t := range times {
		if now.Sub(t) < ml.window {
			validTimes = append(validTimes, t)
		}
	}

	if len(validTimes) >= ml.limit {
		logger.LogError("用户 %s 消息发送过快", username)
		return false
	}

	validTimes = append(validTimes, now)
	ml.messages[username] = validTimes
	return true
}
