package initializers

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func newHandler(connCh chan<- *websocket.Conn) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// upgrade to websocket
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			panic("Failed to upgrade: " + err.Error())
		}
		connCh <- conn
	}
}

func InitWebsocket(wsRoute, port string) <-chan *websocket.Conn {
	connCh := make(chan *websocket.Conn)

	http.HandleFunc(wsRoute, newHandler(connCh))
	fmt.Println("Listening on :8080")

	go func() {
		err := http.ListenAndServe(":"+port, nil)
		if err != nil {
			panic(err)
		}
	}()

	return connCh
}
