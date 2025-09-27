package types

type ChatMessage struct {
	Type    string `json:"type"`  // "chat", "join-room", "exit-room"
    RoomID  string `json:"roomId"`
    Sender  string `json:"sender"`
    Message string `json:"message"`
}