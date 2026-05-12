package router

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"
	"websockettest/internal/initializers"

	"github.com/gorilla/websocket"
)

type Router struct {
	routes      map[string]Route
	connCh      <-chan *websocket.Conn
	connections map[*websocket.Conn]chan<- Message
	broadcastCh chan Message
	mu          sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
}

type Route func(c RCtx) error

func NewRouter() *Router {
	ctx, cancel := context.WithCancel(context.Background())

	return &Router{
		routes:      make(map[string]Route),
		connCh:      make(<-chan *websocket.Conn),
		connections: make(map[*websocket.Conn]chan<- Message),
		broadcastCh: make(chan Message),
		mu:          sync.RWMutex{},
		ctx:         ctx,
		cancel:      cancel,
	}
}

func (r *Router) Cancel() {
	r.cancel()
}

func (r *Router) NewRoute(path string, handler Route) {
	r.routes[path] = handler
}

func (r *Router) Serve(connCh <-chan *websocket.Conn) {
	go func() {
		for msg := range r.broadcastCh {
			r.mu.RLock()
			for _, writer := range r.connections {
				select {
				case writer <- msg:
				default:
					log.Println("Broadcast: writer buffer full, skipping client")
				}
			}
			r.mu.RUnlock()
		}
	}()

	for conn := range connCh {
		go r.ServeConn(conn)
	}
}

func (r *Router) ServeConn(conn *websocket.Conn) {
	ctx, cancel := context.WithCancel(r.ctx)
	defer cancel()

	writer := make(chan Message, 16)
	r.mu.Lock()
	r.connections[conn] = writer
	r.mu.Unlock()

	defer func() {
		close(writer)

		r.mu.Lock()
		delete(r.connections, conn)
		r.mu.Unlock()

		if err := conn.Close(); err != nil {
			log.Println("Failed to close connection:", err)
		}
	}()

	go func() {
		for msg := range writer {
			if err := conn.WriteJSON(msg); err != nil {
				log.Println("Failed to write message:", err)
				return
			}
		}
	}()

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Println("Unexpected close:", err)
			}
			return
		}

		var msg Message
		if err := json.Unmarshal(raw, &msg); err != nil {
			log.Println("Failed to parse message:", err)
			continue
		}

		handler, ok := r.routes[msg.Route]
		if !ok {
			log.Println("Route not found:", msg.Route)
			continue
		}

		rCtxContext, cancel := context.WithTimeout(ctx, time.Millisecond*time.Duration(initializers.ConfigData.Timeout))

		rCtx := RCtx{
			writer:      writer,
			ctx:         rCtxContext,
			Conn:        conn,
			Msg:         msg,
			broadcaster: r.broadcastCh,
		}
		if err := handler(rCtx); err != nil {
			log.Println("Failed to handle route:", err)
		}
		cancel()
	}
}
