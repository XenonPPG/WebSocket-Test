package models

import (
	"sync"
	"websockettest/internal/initializers"

	"github.com/gorilla/websocket"
)

type Field struct {
	SizeX   int `json:"size_x"`
	SizeY   int `json:"size_y"`
	players map[*websocket.Conn]Player
	mu      sync.RWMutex
}

func NewField() *Field {
	return &Field{
		SizeX:   initializers.ConfigData.Field.SizeX,
		SizeY:   initializers.ConfigData.Field.SizeY,
		players: make(map[*websocket.Conn]Player),
		mu:      sync.RWMutex{},
	}
}

func (f *Field) GetPlayer(conn *websocket.Conn) Player {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return f.players[conn]
}

func (f *Field) SetPlayer(conn *websocket.Conn, player Player) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.players[conn] = player
}

func (f *Field) GetPlayers() []Player {
	players := make([]Player, 0)

	f.mu.RLock()
	defer f.mu.RUnlock()

	for _, player := range f.players {
		players = append(players, player)
	}
	return players
}

func (f *Field) CreatePlayer(conn *websocket.Conn, player Player) {
	f.mu.Lock()
	f.players[conn] = player
	f.mu.Unlock()
}

func (f *Field) DeletePlayer(conn *websocket.Conn) {
	f.mu.Lock()
	delete(f.players, conn)
	f.mu.Unlock()
}
