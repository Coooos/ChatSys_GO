package main

import (
	"crypto/tls"
	"fmt"
	"io"   //
	"net"  //网络库
	"sync" //
	"time"
)

type Server struct {
	Ip   string
	Port int

	//在线用户列表
	OnlineMap map[string]*User
	mapLock   sync.RWMutex

	//消息广播channel
	Message chan string
}

func NewServer(ip string, port int) *Server {
	server := &Server{
		Ip:        ip,
		Port:      port,
		OnlineMap: make(map[string]*User),
		Message:   make(chan string),
	}

	return server
}

// 监听Message的消息，一旦有消息则进行广播
func (this *Server) ListenMessage() {
	LogInfo("消息广播监听器启动")
	for {
		msg := <-this.Message

		LogDebug("广播消息: %s", msg)

		this.mapLock.Lock()
		for _, cli := range this.OnlineMap {
			cli.C <- msg
		}
		this.mapLock.Unlock()
	}
}

// 将用户信息广播
func (this *Server) BroadCast(user *User, msg string) {
	//将消息加入到channel
	sendMsg := "[" + user.Addr + "]" + user.Name + ":" + msg

	this.Message <- sendMsg
}

// 处理每个客户端连接，包含心跳检测
func (this *Server) Handler(conn net.Conn) {
	clientIP := conn.RemoteAddr().String()

	if !rateLimiter.Allow(clientIP) {
		LogError("IP %s 超过连接限制", clientIP)
		conn.Close()
		return
	}

	LogInfo("新客户端连接: %s", clientIP)

	user := NewUser(conn, this)
	user.Online()

	isLive := make(chan bool)

	go func() {
		buf := make([]byte, 2096)
		for {
			n, err := conn.Read(buf)
			if n == 0 {
				LogInfo("客户端断开连接: %s", user.Name)
				user.Offline()
				return
			}

			if err != nil && err != io.EOF {
				LogError("连接读取错误 [%s]: %v", user.Name, err)
				return
			}

			msg := string(buf[:n-1])
			LogDebug("收到消息 [%s]: %s", user.Name, msg)

			if !messageLimiter.Allow(user.Name) {
				user.SendMsg("消息发送过快，请稍后再试\n")
				continue
			}

			user.DoMessage(msg)
			isLive <- true
		}
	}()

	for {
		select {
		case <-isLive:
		case <-time.After(time.Second * 1000):
			LogInfo("用户超时被踢出: %s", user.Name)
			user.SendMsg("你被踢了")

			close(user.C)

			conn.Close()

			return
		}
	}

}

func (this *Server) Start() {
	tlsConfig, err := CreateTLSConfig("cert.pem", "key.pem", "")
	if err != nil {
		LogError("TLS配置失败: %v", err)
		return
	}

	var listener net.Listener
	if tlsConfig != nil {
		listener, err = tls.Listen("tcp", fmt.Sprintf("%s:%d", this.Ip, this.Port), tlsConfig)
		LogInfo("TLS加密已启用")
	} else {
		listener, err = net.Listen("tcp", fmt.Sprintf("%s:%d", this.Ip, this.Port))
	}

	if err != nil {
		LogError("监听失败: %v", err)
		return
	}

	LogInfo("服务器启动成功，监听 %s:%d", this.Ip, this.Port)
	defer listener.Close()

	go this.ListenMessage()

	for {
		conn, err := listener.Accept()
		if err != nil {
			LogError("接受连接失败: %v", err)
			continue
		}

		go this.Handler(conn)
	}
}
