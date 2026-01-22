package main

func main() {
	InitLogger()
	LogInfo("IM系统启动中...")

	err := InitDB()
	if err != nil {
		LogError("数据库初始化失败: %v", err)
		return
	}
	//
	defer CloseDB()

	// 启动定时清理任务
	//go func() {
	//	ticker := time.NewTicker(24 * time.Hour) // 每天清理一次
	//	defer ticker.Stop()
	//
	//	// 立即执行一次
	//	CleanOldMessages(30)
	//
	//	for range ticker.C {
	//		err := CleanOldMessages(30)
	//		if err != nil {
	//			LogError("清理旧消息失败: %v", err)
	//		}
	//	}
	//}()

	server := NewServer("127.0.0.1", 8888)
	LogInfo("服务器创建成功，监听地址: %s:%d", server.Ip, server.Port)

	server.Start()
}
