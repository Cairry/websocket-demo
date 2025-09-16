package main

import (
	"github.com/gorilla/websocket"
	"log"
	"net/http"
	"time"
	"websocket-demo/controller"
)

var (
	upgrade = websocket.Upgrader{
		// 允许跨域
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
)

func wsHandler(w http.ResponseWriter, r *http.Request) {
	var (
		// websocket 长连接
		wsConn *websocket.Conn
		err    error
		conn   *controller.Connection
		data   []byte
	)
	// header 中添加 Upgrade: websocket
	if wsConn, err = upgrade.Upgrade(w, r, nil); err != nil {
		return
	}

	if conn, err = controller.InitConnection(wsConn); err != nil {
		goto ERR
	}

	go func() {
		var (
			err error
		)
		for {
			if err = conn.WriteMessage([]byte("heartbeat")); err != nil {
				return
			}
			time.Sleep(time.Second * 1)
		}
	}()

	for {
		if data, err = conn.ReadMessage(); err != nil {
			goto ERR
		}
		if err = conn.WriteMessage(data); err != nil {
			goto ERR
		}
	}

ERR:
	conn.Close()
}

func main() {
	const endpoint = "0.0.0.0:7777"
	log.Printf("🚀 服务启动成功, Endpoint: %s", endpoint)

	// http 标准库
	http.HandleFunc("/ws", wsHandler)
	_ = http.ListenAndServe(endpoint, nil)
}
