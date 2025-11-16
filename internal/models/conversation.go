package models

type ConversationPayload struct {
	Cid    string `json:"cid"`
	UserID int64  `json:"user_id"`
}

type ConversationResponse struct {
	Cid string `json:"cid"`
}

type Conversation struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Cid       string    `json:"cid"`
	Messages  []Message `json:"messages"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}

type MessagePayload struct {
	Cid     string `json:"cid"`
	UserID  int64  `json:"user_id"`
	Content string `json:"content"`
	Role    string `json:"role"`
}

type Message struct {
	ID             int64  `json:"id"`
	ConversationID int64  `json:"conversation_id"`
	UserID         int64  `json:"user_id"`
	Content        string `json:"content"`
	Timestamp      string `json:"timestamp"`
	Role           string `json:"role"`
}

type MessageResponse struct {
	ID      int64  `json:"id"`
	Content string `json:"content"`
	Role    string `json:"role"`
}
