//go:build mage

package main

import (
	"fmt"
	"os"
	"os/exec"
)

var Default = Build

// 编译所有
func Build() error {
	fmt.Println("编译服务器...")
	if err := run("go", "build", "-o", "bin/server.exe", "cmd/server/main.go"); err != nil {
		return err
	}

	fmt.Println("编译客户端...")
	if err := run("go", "build", "-o", "bin/client.exe", "cmd/client/main.go"); err != nil {
		return err
	}

	fmt.Println("编译完成！")
	return nil
}

// 编译服务器
func Server() error {
	return run("go", "build", "-o", "bin/server.exe", "cmd/server/main.go")
}

// 编译客户端
func Client() error {
	return run("go", "build", "-o", "bin/client.exe", "cmd/client/main.go")
}

// 清理
func Clean() error {
	return os.RemoveAll("bin")
}

// 运行服务器
func RunServer() error {
	if err := Server(); err != nil {
		return err
	}
	return run("bin/server.exe")
}

// 运行客户端
func RunClient() error {
	if err := Client(); err != nil {
		return err
	}
	return run("bin/client.exe")
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
