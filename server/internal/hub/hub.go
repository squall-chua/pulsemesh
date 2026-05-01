package hub

type Hub struct {
	store RoomStore
}

func NewHub(store RoomStore) *Hub {
	return &Hub{
		store: store,
	}
}

func (h *Hub) GetRoom(id string) *Room {
	room, _ := h.store.GetRoom(id)
	return room
}

func (h *Hub) CreateRoom(id string) *Room {
	room, _ := h.store.CreateRoom(id)
	return room
}

func (h *Hub) RemoveRoom(id string) {
	h.store.RemoveRoom(id)
}

func (h *Hub) ListRooms() []*Room {
	rooms, _ := h.store.ListRooms()
	return rooms
}
