package signaling

import (
	"log"

	"github.com/squall-chua/go-rtc-mesh/server/internal/hub"
)

func ProcessMessage(h *hub.Hub, p *hub.Peer, msg SignalMessage) {
	room := h.GetRoom(msg.RoomID)
	if room == nil {
		log.Printf("Room %s not found for message from %s", msg.RoomID, p.ID)
		return
	}

	switch msg.Type {
	case MessageTypeOffer, MessageTypeAnswer, MessageTypeICECandidate:
		// Point-to-point relay
		if msg.To == "" {
			log.Printf("Target peer ID 'to' is missing for message type %s", msg.Type)
			return
		}

		targetPeer := findPeer(room, msg.To)
		if targetPeer != nil {
			log.Printf("Relaying %s from %s to %s", msg.Type, p.ID, targetPeer.ID)
			msg.From = p.ID // Ensure sender ID is correct
			targetPeer.Send(msg)
		} else {
			log.Printf("Target peer %s not found for %s relay", msg.To, msg.Type)
		}

	case MessageTypeJoinRequest:
		// Broadcast to all authenticated peers in the room
		room.Broadcast(msg, p.ID)

	case MessageTypeJoinApproved:
		// Target peer should be in PendingPeers
		targetPeer := room.PromotePendingPeer(msg.To)
		if targetPeer != nil {
			targetPeer.Send(msg)

			// Broadcast peer-joined for the newly approved peer
			room.Broadcast(SignalMessage{
				Type:   MessageTypePeerJoined,
				From:   targetPeer.ID,
				RoomID: msg.RoomID,
				Payload: map[string]interface{}{
					"username": targetPeer.Username,
				},
			}, targetPeer.ID)

			// Send current room state to the newly approved peer
			peers := room.GetPeers()
			peerInfo := make([]map[string]interface{}, 0, len(peers))
			for _, pr := range peers {
				if pr.ID != targetPeer.ID {
					peerInfo = append(peerInfo, map[string]interface{}{
						"id":       pr.ID,
						"username": pr.Username,
					})
				}
			}
			targetPeer.Send(SignalMessage{
				Type:    MessageTypeRoomState,
				RoomID:  msg.RoomID,
				Payload: peerInfo,
			})
		}

	case MessageTypeJoinRejected:
		targetPeer := room.GetPeer(msg.To)
		if targetPeer != nil {
			targetPeer.Send(msg)
			// Wait a bit and then the connection should be closed by the loop in handlers/ws_handler.go
			// Actually, we can close it here if we want, but ReadJSON will fail anyway if client closes.
		}

	default:
		// Generic broadcast for other types if needed
		room.Broadcast(msg, p.ID)
	}
}

func findPeer(r *hub.Room, peerID string) *hub.Peer {
	return r.GetPeer(peerID)
}
