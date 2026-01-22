// 限流保护
package main

import (
	"sync"
	"time"
)

type RateLimiter struct {
	requests map[string]int
	mu       sync.Mutex
	window   time.Duration
	limit    int
}

var rateLimiter = &RateLimiter{
	requests: make(map[string]int),
	window:   time.Minute,
	limit:    100,
}

func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	count, exists := rl.requests[ip]
	if !exists {
		rl.requests[ip] = 1
		go rl.reset(ip)
		return true
	}

	if count >= rl.limit {
		LogError("IP %s 超过限流限制", ip)
		return false
	}

	rl.requests[ip]++
	return true
}

func (rl *RateLimiter) reset(ip string) {
	time.Sleep(rl.window)
	rl.mu.Lock()
	delete(rl.requests, ip)
	rl.mu.Unlock()
}

type MessageLimiter struct {
	messages map[string][]time.Time
	mu       sync.Mutex
	window   time.Duration
	limit    int
}

var messageLimiter = &MessageLimiter{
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
		LogError("用户 %s 消息发送过快", username)
		return false
	}

	validTimes = append(validTimes, now)
	ml.messages[username] = validTimes
	return true
}
