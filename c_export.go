package main

/*
#include <stdlib.h>
*/
import "C"
import (
	"os"
	"://github.com" // 注：若包路径有微调可根据实际 go.mod 调整
)

//export StartServer
func StartServer(dataDir *C.char, port C.int) {
	dir := C.GoString(dataDir)
	// 设置命令行参数模拟启动，并在独立 goroutine 中运行避免阻塞 Rust 主线程
	os.Args = []string{"openlist", "server", "--data", dir}
	go func() {
		cmd.Execute()
	}()
}
