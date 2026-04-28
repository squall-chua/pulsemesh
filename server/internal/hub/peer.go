package hub

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Peer struct {
	ID       string
	Username string
	Conn     *websocket.Conn
	mu       sync.Mutex
}

func NewPeer(id, username string, conn *websocket.Conn) *Peer {
	return &Peer{
		ID:       id,
		Username: username,
		Conn:     conn,
	}
}

func (p *Peer) Send(message interface{}) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.Conn.WriteJSON(message)
}
