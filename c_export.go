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
		initPwd := targetPwd
		if initPwd == "" {
			initPwd = "123456"
		}
		os.Args = []string{"openlist", "admin", "set", initPwd, "--data", dir}
		cmd.Execute()

		if targetUser != "" && targetUser != "admin" {
			go syncAdminCredentials(portStr, "admin", initPwd, targetUser, initPwd)
		}

		os.Args = []string{"openlist", "server", "--data", dir, "--port", portStr}
		cmd.Execute()
	}()
}

func syncAdminCredentials(port, oldUser, oldPwd, newUser, newPwd string) {
	baseURL := fmt.Sprintf("http://127.0.0.1:%s", port)
	client := &http.Client{Timeout: 3 * time.Second}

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

func main() {}
