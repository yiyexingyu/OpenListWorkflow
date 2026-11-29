package main

/*
#include <stdlib.h>
*/
import "C"
import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/OpenListTeam/OpenList/v4"
)

//export StartServer
func StartServer(dataDir *C.char, port C.int, username *C.char, password *C.char) {
	dir := C.GoString(dataDir)
	portStr := strconv.Itoa(int(port))
	targetUser := C.GoString(username)
	targetPwd := C.GoString(password)

	go func() {
		// 1. 先通过命令行确保密码初始化（防止首次启动随机密码无法登录）
		initPwd := targetPwd
		if initPwd == "" {
			initPwd = "123456"
		}
		os.Args = []string{"openlist", "admin", "set", initPwd, "--data", dir}
		cmd.Execute()

		// 2. 如果调用方指定了自定义用户名（非默认的 "admin"），在服务启动后异步更新用户名
		if targetUser != "" && targetUser != "admin" {
			go syncAdminCredentials(portStr, "admin", initPwd, targetUser, initPwd)
		}

		// 3. 正式启动 OpenList 服务
		os.Args = []string{"openlist", "server", "--data", dir, "--port", portStr}
		cmd.Execute()
	}()
}

// 等待本地 HTTP 端口就绪后，调用管理员接口更新用户名
func syncAdminCredentials(port, oldUser, oldPwd, newUser, newPwd string) {
	baseURL := fmt.Sprintf("http://127.0.0.1:%s", port)
	client := &http.Client{Timeout: 3 * time.Second}

	// 轮询等待服务启动（最多等待 15 秒）
	var token string
	for i := 0; i < 30; i++ {
		time.Sleep(500 * time.Millisecond)
		loginBody, _ := json.Marshal(map[string]string{
			"username": oldUser,
			"password": oldPwd,
		})
		resp, err := client.Post(baseURL+"/api/auth/login", "application/json", bytes.NewBuffer(loginBody))
		if err == nil && resp.StatusCode == 200 {
			var res struct {
				Code int `json:"code"`
				Data struct {
					Token string `json:"token"`
				} `json:"data"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&res)
			resp.Body.Close()
			if res.Code == 200 && res.Data.Token != "" {
				token = res.Data.Token
				break
			}
		}
	}

	if token == "" {
		return
	}

	// 调用修改个人资料接口更新管理员用户名和密码
	updateBody, _ := json.Marshal(map[string]string{
		"username": newUser,
		"password": newPwd,
	})
	req, _ := http.NewRequest("POST", baseURL+"/api/me/update", bytes.NewBuffer(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)
	resp, err := client.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}
