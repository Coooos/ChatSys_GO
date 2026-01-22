package main

func main() {
	Initlogger() //初始化日志系统
	LogInfo("IM系统启动中...")

	server := NewServer("127.0.0.1", 8888)
	LogInfo("服务器创建成功，监听地址: %s:%d", server.Ip, server.Port)

	server.Start()
}
