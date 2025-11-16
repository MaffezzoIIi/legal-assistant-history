package db

import (
	"database/sql"
	"log"
	"time"

	"legal-assistant-history/internal/models"

	_ "github.com/lib/pq"
)

var db *sql.DB

func CreateTables() error {
	log.Default().Println("[INFO] Creating tables if they do not exist...")

	query := `
	CREATE TABLE IF NOT EXISTS conversations (
		id SERIAL PRIMARY KEY,
		user_id INTEGER NOT NULL,
		cid VARCHAR(255) NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS messages (
		id SERIAL PRIMARY KEY,
		conversation_id INTEGER REFERENCES conversations(id),
		user_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		role VARCHAR(50) DEFAULT 'user',
		timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err := db.Exec(query)
	return err
}

func Connect() error {
	var err error
	db, err = sql.Open("postgres", "host=localhost port=5432 user=legaluser password=legalpassword dbname=legaldb sslmode=disable")
	if err != nil {
		log.Fatalf("Error opening database: %v", err)
	}

	err = CreateTables()
	if err != nil {
		log.Fatalf("Error creating tables: %v", err)
	}
	log.Default().Println("[INFO] Tables created successfully.")

	err = db.Ping()
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}

	return err
}

func GetDB() *sql.DB {
	return db
}

func Close() {
	if db != nil {
		err := db.Close()
		if err != nil {
			log.Fatalf("Error closing the database: %v", err)
		}
	}
}

func GetAllMessagesByConversationCID(cid string) ([]models.MessageResponse, error) {
	var messages []models.MessageResponse

	query := `
	SELECT m.id, m.conversation_id, m.user_id, m.content, m.timestamp, m.role
	FROM messages m
	JOIN conversations c ON m.conversation_id = c.id
	WHERE c.cid = $1
	ORDER BY m.timestamp ASC;
	`

	rows, err := db.Query(query, cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var msg models.Message

		err := rows.Scan(&msg.ID, &msg.ConversationID, &msg.UserID, &msg.Content, &msg.Timestamp, &msg.Role)
		if err != nil {
			return nil, err
		}

		msgResp := models.MessageResponse{
			ID:      msg.ID,
			Content: msg.Content,
			Role:    msg.Role,
		}

		messages = append(messages, msgResp)
	}

	return messages, nil
}

func FetchConversationWithMessages(cid string) (*models.Conversation, error) {
	var conv models.Conversation

	row := db.QueryRow(`SELECT id, user_id, cid, created_at FROM conversations WHERE cid = $1`, cid)
	err := row.Scan(&conv.ID, &conv.UserID, &conv.Cid, &conv.CreatedAt)
	if err != nil {
		return nil, err
	}

	// Buscar mensagens
	rows, err := db.Query(`SELECT id, conversation_id, user_id, content, role, timestamp FROM messages WHERE conversation_id = $1 ORDER BY timestamp ASC`, conv.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var msg models.Message
		err := rows.Scan(&msg.ID, &msg.ConversationID, &msg.UserID, &msg.Content, &msg.Role, &msg.Timestamp)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	conv.Messages = messages
	return &conv, nil
}

func GetConversationByCID(cid string) (*models.Conversation, error) {
	var conv models.Conversation

	row := db.QueryRow(`SELECT id, user_id, cid, created_at FROM conversations WHERE cid = $1`, cid)
	err := row.Scan(&conv.ID, &conv.UserID, &conv.Cid, &conv.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

func SaveConversation(conversationPay *models.ConversationPayload) error {
	var convID int64

	conversation := models.Conversation{
		UserID:    conversationPay.UserID,
		Cid:       conversationPay.Cid,
		CreatedAt: "2025-11-09T00:00:00Z",
	}

	err := db.QueryRow(
		`INSERT INTO conversations (cid, user_id, created_at) VALUES ($1, $2, $3) RETURNING id`,
		conversation.Cid, conversation.UserID, conversation.CreatedAt,
	).Scan(&convID)
	if err != nil {
		return err
	}

	log.Default().Printf("[INFO] Conversation saved successfully")
	return nil
}

func SaveMessage(messagePay *models.MessagePayload) error {
	var msgID int64
	var conversationID int64

	// Buscar o ID da conversa pelo CID
	err := db.QueryRow(
		"SELECT id FROM conversations WHERE cid = $1",
		messagePay.Cid,
	).Scan(&conversationID)
	if err != nil {
		log.Default().Printf("[ERROR] Failed to find conversation by CID: %v\n", err)
		return err
	}

	message := models.Message{
		ConversationID: conversationID,
		UserID:         messagePay.UserID,
		Content:        messagePay.Content,
		Role:           messagePay.Role,
		Timestamp:      time.Now().Format("2006-01-02T15:04:05Z07:00"),
	}

	err = db.QueryRow(
		`INSERT INTO messages (conversation_id, user_id, content, role, timestamp) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		message.ConversationID, message.UserID, message.Content, message.Role, message.Timestamp,
	).Scan(&msgID)
	if err != nil {
		log.Default().Printf("[ERROR] Failed to save message: %v\n", err)
		return err
	}

	log.Default().Printf("[INFO] Message saved successfully")
	return nil
}

func FetchAllConversations() ([]models.Conversation, error) {
	var conversations []models.Conversation

	rows, err := db.Query(`SELECT id, user_id, cid, created_at, updated_at FROM conversations ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var conv models.Conversation
		err := rows.Scan(&conv.ID, &conv.UserID, &conv.Cid, &conv.CreatedAt, &conv.UpdatedAt)
		if err != nil {
			return nil, err
		}
		// Buscar todas as mensagens da conversa
		msgs, err := GetAllMessagesByConversationCID(conv.Cid)
		if err != nil {
			return nil, err
		}

		conv.Messages = nil
		for _, m := range msgs {
			conv.Messages = append(conv.Messages, models.Message{
				ID:      m.ID,
				Content: m.Content,
				Role:    m.Role,
			})
		}

		conversations = append(conversations, conv)
	}
	return conversations, nil
}
