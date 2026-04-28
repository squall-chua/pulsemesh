package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/squall-chua/go-rtc-mesh/server/internal/auth"
	"github.com/squall-chua/go-rtc-mesh/server/internal/config"
	"github.com/squall-chua/go-rtc-mesh/server/internal/hub"
	"github.com/squall-chua/go-rtc-mesh/server/internal/signaling"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // For demo purposes
	},
}

func WSHandler(h *hub.Hub, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		roomID := c.Query("roomId")
		if roomID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "roomId is required"})
			return
		}

		token := c.Query("token")
		name := c.Query("name")

		var userID, username string
		isAnonymous := false

		if token != "" {
			claims, err := auth.ValidateToken(token, cfg.JWTSecret)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
				return
			}
			userID = claims.UserID
			username = claims.Username
		} else if name != "" {
			userID = uuid.New().String()
			username = name
			isAnonymous = true
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "token or name is required"})
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Printf("Failed to upgrade to websocket: %v", err)
			return
		}

		peer := hub.NewPeer(userID, username, conn)

		room := h.GetRoom(roomID)
		if room == nil {
			room = h.CreateRoom(roomID)
		}

		if !isAnonymous {
			room.AddPeer(peer)

			// Notify others
			room.Broadcast(signaling.SignalMessage{
				Type:   signaling.MessageTypePeerJoined,
				From:   userID,
				RoomID: roomID,
				Payload: gin.H{
					"username": username,
				},
			}, userID)

			// Send current room state to the new peer
			peers := room.GetPeers()
			peerInfo := make([]map[string]string, 0, len(peers))
			for _, pr := range peers {
				if pr.ID != userID {
					peerInfo = append(peerInfo, map[string]string{
						"id":       pr.ID,
						"username": pr.Username,
					})
				}
			}
			peer.Send(signaling.SignalMessage{
				Type:    signaling.MessageTypeRoomState,
				RoomID:  roomID,
				Payload: peerInfo,
			})
		} else {
			room.AddPendingPeer(peer)
		}

		go handlePeerMessages(h, peer, roomID, isAnonymous)
	}
}

func handlePeerMessages(h *hub.Hub, p *hub.Peer, roomID string, isAnonymous bool) {
	defer func() {
		p.Conn.Close()
		room := h.GetRoom(roomID)
		if room != nil {
			room.RemovePeer(p.ID)
			room.Broadcast(signaling.SignalMessage{
				Type:   signaling.MessageTypePeerLeft,
				From:   p.ID,
				RoomID: roomID,
			}, p.ID)
		}
	}()

	for {
		var msg signaling.SignalMessage
		err := p.Conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		// Routing logic will be in processor.go
		signaling.ProcessMessage(h, p, msg)
	}
}
