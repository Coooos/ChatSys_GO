package user

import (
	"ChatSys_GO/internal/server"
	"ChatSys_GO/pkg/db"
	"ChatSys_GO/pkg/logger"
	"ChatSys_GO/pkg/security"
	"net"
	"strings"
)

type User struct {
	Name string
	Addr string
	C    chan string //消息channel（用于接收服务器消息）
	conn net.Conn    //TCP连接（与客户端的socket连接）

	server *Server //所属服务器（反向引用）
}

// 创建一个用户API
func NewUser(conn net.Conn, server *Server) *User {
	userAddr := conn.RemoteAddr().String()
	user := &User{
		Name:   userAddr,
		Addr:   userAddr,
		C:      make(chan string),
		conn:   conn,
		server: server,
	}
	//启动监听当前新用户的channel的goroutine
	go user.ListenMessage()

	return user
}

// 用户的上线业务
func (this *User) Online() {
	this.server.mapLock.Lock()
	this.server.OnlineMap[this.Name] = this
	this.server.mapLock.Unlock()

	logger.LogInfo("用户上线: %s (当前在线: %d)", this.Name, len(this.server.OnlineMap))

	this.server.BroadCast(this, "已上线")
}

func (this *User) Offline() {
	this.server.mapLock.Lock()
	delete(this.server.OnlineMap, this.Name)
	this.server.mapLock.Unlock()

	logger.LogInfo("用户下线: %s (当前在线: %d)", this.Name, len(this.server.OnlineMap))

	//将用户下线消息加进行广播
	this.server.BroadCast(this, "下线")
}

// 服务器 → 客户端 （这个方法做的）
func (this *User) SendMsg(msg string) {
	this.conn.Write([]byte(msg))
}

// 用户处理消息的业务
func (this *User) DoMessage(msg string) {
	if !security.ValidateMessage(msg) {
		this.SendMsg("消息格式不正确\n")
		return
	}

	msg = security.SanitizeMessage(msg)

	if msg == "who" {
		this.server.mapLock.Lock()
		for _, user := range this.server.OnlineMap {
			onLineMsg := "[" + user.Addr + "]" + user.Name + ":" + "在线...\n"
			this.SendMsg(onLineMsg)
		}
		this.server.mapLock.Unlock()
	} else if len(msg) > 7 && msg[:7] == "rename|" {
		newName := strings.Split(msg, "|")[1]

		if !security.ValidateUsername(newName) {
			this.SendMsg("用户名格式不正确（3-20位，支持中文、字母、数字、下划线）\n")
			return
		}

		_, ok := this.server.OnlineMap[newName]
		if ok {
			this.SendMsg("当前用户名已存在\n")
		} else {
			this.server.mapLock.Lock()
			delete(this.server.OnlineMap, this.Name)
			this.server.OnlineMap[newName] = this
			this.server.mapLock.Unlock()

			this.Name = newName
			this.SendMsg("您已更新用户名：" + this.Name + "\n")
		}
	} else if len(msg) > 4 && msg[:3] == "to|" { //私聊功能
		//私聊功能
		//消息模型：“to|张三|...”
		remoteName := strings.Split(msg, "|")[1]
		if remoteName == "" {
			this.SendMsg("消息格式不正确，请使用\"to|张三|你好啊\"格式,\n")
			return
		}

		toMessage := strings.Split(msg, "|")[2]
		if toMessage == "" {
			this.SendMsg("无消息内容，请重发\n")
			return
		}

		remoteUser, ok := this.server.OnlineMap[remoteName]
		if ok {
			remoteUser.SendMsg(this.Name + "对您说:" + toMessage + "\n")
			this.SendMsg("发送成功\n")

			message := &db.Message{
				Sender:      this.Name,
				Receiver:    remoteName,
				Content:     toMessage,
				MessageType: "private",
			}
			db.SaveMessage(message)
		} else {
			this.SendMsg("找不到该用户\n")
			return
		}
	} else {
		this.server.BroadCast(this, msg)

		message := &db.Message{
			Sender:      this.Name,
			Receiver:    "",
			Content:     msg,
			MessageType: "public",
		}
		db.SaveMessage(message)
	}
}

// 监听当前User channel,一有消息就发送给对端客户端
func (this *User) ListenMessage() {
	for {
		msg := <-this.C

		this.conn.Write([]byte(msg + "\n"))
	}
}
