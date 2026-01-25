// 限流保护
package security

import (
	"ChatSys_GO/pkg/logger"
	"sync"
	"time"
)

// =============== 连接限流器（基于 IP）===============

type RateLimiter struct {
	requests map[string]int // key: IP, value: 当前窗口内请求数
	mu       sync.RWMutex   // 使用 RWMutex 提升读性能（可选，但推荐）
	window   time.Duration  // 时间窗口
	limit    int            // 最大请求数
}

// 全局连接限流器（100 次/分钟/IP）
var ConnectionLimiter = &RateLimiter{
	requests: make(map[string]int),
	window:   time.Minute,
	limit:    100,
}

// Allow 判断是否允许来自 ip 的新连接
func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	count := rl.requests[ip]
	if count >= rl.limit {
		logger.LogError("IP %s 超过限流限制", ip)
		return false
	}

	// 增加计数
	rl.requests[ip] = count + 1

	// ⚠️ 只在第一次访问时启动清理 goroutine
	if count == 0 {
		// 启动一个 goroutine，在窗口结束后清理该 IP
		go func(ip string) {
			time.Sleep(rl.window)
			rl.mu.Lock()
			delete(rl.requests, ip)
			rl.mu.Unlock()
		}(ip) // 立即传入 ip，避免闭包陷阱
	}

	return true
}

// 注意：不再需要 Reset 方法（已内联到 Allow 中）

// =============== 消息限流器（基于用户名）===============

type MessageLimiterStruct struct { // ⚠️ 改名！避免和全局变量冲突
	messages map[string][]time.Time
	mu       sync.Mutex
	window   time.Duration
	limit    int
}

// 全局消息限流器（30 条消息/分钟/用户）
var MessageLimiter = &MessageLimiterStruct{ // 类型改名后，这里也要对应
	messages: make(map[string][]time.Time),
	window:   time.Minute,
	limit:    30,
}

// Allow 判断用户是否可以发送新消息
func (ml *MessageLimiterStruct) Allow(username string) bool {
	ml.mu.Lock()
	defer ml.mu.Unlock()

	now := time.Now()
	times := ml.messages[username]

	// 清理过期时间戳（滑动窗口）
	var validTimes []time.Time
	for _, t := range times {
		//计算“当前时间 - 历史消息时间” = 消息已过去多久
		if now.Sub(t) < ml.window {
			//如果 消息发送时间距现在 < 1 分钟 → 它还在限流窗口内，算作“有效请求”
			//把有效时间戳加入新列表
			validTimes = append(validTimes, t)
		}
	}

	//如果有效消息数 ≥ 上限
	if len(validTimes) >= ml.limit {
		logger.LogError("用户 %s 消息发送过快", username)
		return false
	}

	// 添加当前时间
	validTimes = append(validTimes, now)
	ml.messages[username] = validTimes
	return true
}
