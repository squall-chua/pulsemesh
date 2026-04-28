package hub

import (
	"sync"
)

type Room struct {
	ID           string
	Peers        map[string]*Peer
	PendingPeers map[string]*Peer
	mu           sync.RWMutex
}

func NewRoom(id string) *Room {
	return &Room{
		ID:           id,
		Peers:        make(map[string]*Peer),
		PendingPeers: make(map[string]*Peer),
	}
}

func (r *Room) AddPeer(p *Peer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Peers[p.ID] = p
}

func (r *Room) GetPeer(id string) *Peer {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if p, ok := r.Peers[id]; ok {
		return p
	}
	return r.PendingPeers[id]
}

func (r *Room) RemovePeer(peerID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.Peers, peerID)
	delete(r.PendingPeers, peerID)
}

func (r *Room) AddPendingPeer(p *Peer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.PendingPeers[p.ID] = p
}

func (r *Room) PromotePendingPeer(peerID string) *Peer {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.PendingPeers[peerID]
	if ok {
		delete(r.PendingPeers, peerID)
		r.Peers[peerID] = p
		return p
	}
	return nil
}

func (r *Room) GetPeers() []*Peer {
	r.mu.RLock()
	defer r.mu.RUnlock()
	peers := make([]*Peer, 0, len(r.Peers))
	for _, p := range r.Peers {
		peers = append(peers, p)
	}
	return peers
}

func (r *Room) Broadcast(message interface{}, excludePeerID string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for id, p := range r.Peers {
		if id != excludePeerID {
			p.Send(message)
		}
	}
}
