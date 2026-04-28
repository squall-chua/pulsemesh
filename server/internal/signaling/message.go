package signaling

type MessageType string

const (
	MessageTypeJoin         MessageType = "join"
	MessageTypeJoinRequest  MessageType = "join-request"
	MessageTypeJoinApproved MessageType = "join-approved"
	MessageTypeJoinRejected MessageType = "join-rejected"
	MessageTypePeerJoined   MessageType = "peer-joined"
	MessageTypePeerLeft     MessageType = "peer-left"
	MessageTypeOffer        MessageType = "offer"
	MessageTypeAnswer       MessageType = "answer"
	MessageTypeICECandidate MessageType = "ice-candidate"
	MessageTypeRoomState    MessageType = "room-state"
)

type SignalMessage struct {
	Type    MessageType `json:"type"`
	From    string      `json:"from"`
	To      string      `json:"to,omitempty"`
	RoomID  string      `json:"roomId"`
	Payload interface{} `json:"payload,omitempty"`
}
