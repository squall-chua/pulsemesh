package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/squall-chua/go-rtc-mesh/server/internal/hub"
)

func CreateRoomHandler(h *hub.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		roomID := uuid.New().String()
		h.CreateRoom(roomID)

		c.JSON(http.StatusOK, gin.H{
			"room_id": roomID,
		})
	}
}

func ListRoomsHandler(h *hub.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		rooms := h.ListRooms()

		type RoomResp struct {
			ID        string `json:"id"`
			PeerCount int    `json:"peer_count"`
		}

		resp := make([]RoomResp, 0, len(rooms))
		for _, r := range rooms {
			resp = append(resp, RoomResp{
				ID:        r.ID,
				PeerCount: len(r.Peers),
			})
		}

		c.JSON(http.StatusOK, resp)
	}
}

func GetRoomHandler(h *hub.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		roomID := c.Param("id")
		room := h.GetRoom(roomID)
		if room == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"id":         room.ID,
			"peer_count": len(room.Peers),
		})
	}
}
