package conversations

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nipunapamuditha/contextalarm/db"
)

type Conversation struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	Role           string    `json:"role"` // "user" or "assistant"
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
}

type ChatHistory struct {
	Messages []Message `json:"messages"`
}

type PaginatedChatHistory struct {
	Messages    []Message `json:"messages"`
	TotalCount  int       `json:"total_count"`
	CurrentPage int       `json:"current_page"`
	TotalPages  int       `json:"total_pages"`
	HasNext     bool      `json:"has_next"`
	HasPrevious bool      `json:"has_previous"`
	PageSize    int       `json:"page_size"`
}

// CreateConversation creates a new conversation for a user
func CreateConversation(database *sql.DB, userID string, title string) (*Conversation, error) {
	conversationID := uuid.New().String()

	if title == "" {
		title = "New Chat"
	}

	query := `INSERT INTO conversations (id, user_id, title) VALUES (?, ?, ?)`
	_, err := database.Exec(query, conversationID, userID, title)
	if err != nil {
		return nil, fmt.Errorf("failed to create conversation: %v", err)
	}

	conversation := &Conversation{
		ID:        conversationID,
		UserID:    userID,
		Title:     title,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return conversation, nil
}

// GetUserConversations retrieves all conversations for a user
func GetUserConversations(database *sql.DB, userID string) ([]Conversation, error) {
	query := `SELECT id, user_id, title, created_at, updated_at FROM conversations 
			  WHERE user_id = ? ORDER BY updated_at DESC`

	rows, err := database.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversations: %v", err)
	}
	defer rows.Close()

	var conversations []Conversation
	for rows.Next() {
		var conv Conversation
		err := rows.Scan(&conv.ID, &conv.UserID, &conv.Title, &conv.CreatedAt, &conv.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan conversation: %v", err)
		}
		conversations = append(conversations, conv)
	}

	return conversations, nil
}

// GetConversationHistory retrieves chat history for a conversation (Redis first, then MySQL)
func GetConversationHistory(database *sql.DB, conversationID string) (*ChatHistory, error) {
	// Try Redis first
	ctx := context.Background()
	redisKey := fmt.Sprintf("conversation:%s", conversationID)

	cached, err := db.RedisClient.Get(ctx, redisKey).Result()
	if err == nil {
		// Cache hit - parse and return
		var history ChatHistory
		if err := json.Unmarshal([]byte(cached), &history); err == nil {
			log.Printf("Cache hit for conversation %s", conversationID)
			return &history, nil
		}
	}

	// Cache miss - fetch from MySQL
	log.Printf("Cache miss for conversation %s, fetching from database", conversationID)

	query := `SELECT id, conversation_id, role, content, created_at FROM messages 
			  WHERE conversation_id = ? ORDER BY created_at ASC`

	rows, err := database.Query(query, conversationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %v", err)
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var msg Message
		err := rows.Scan(&msg.ID, &msg.ConversationID, &msg.Role, &msg.Content, &msg.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan message: %v", err)
		}
		messages = append(messages, msg)
	}

	history := &ChatHistory{Messages: messages}

	// Cache the result in Redis for 1 hour
	historyJSON, _ := json.Marshal(history)
	db.RedisClient.Set(ctx, redisKey, historyJSON, time.Hour)

	return history, nil
}

// GetPaginatedConversationHistory retrieves paginated chat history for a conversation
func GetPaginatedConversationHistory(database *sql.DB, conversationID string, page, pageSize int) (*PaginatedChatHistory, error) {
	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20 // Default page size
	}

	// Calculate offset
	offset := (page - 1) * pageSize

	// Try Redis cache for this specific page
	ctx := context.Background()
	redisKey := fmt.Sprintf("conversation:%s:page:%d:size:%d", conversationID, page, pageSize)

	cached, err := db.RedisClient.Get(ctx, redisKey).Result()
	if err == nil {
		// Cache hit - parse and return
		var paginatedHistory PaginatedChatHistory
		if err := json.Unmarshal([]byte(cached), &paginatedHistory); err == nil {
			log.Printf("Cache hit for paginated conversation %s (page %d, size %d)", conversationID, page, pageSize)
			return &paginatedHistory, nil
		}
	}

	log.Printf("Cache miss for paginated conversation %s (page %d, size %d), fetching from database", conversationID, page, pageSize)

	// First, get the total count of messages
	var totalCount int
	countQuery := `SELECT COUNT(*) FROM messages WHERE conversation_id = ?`
	err = database.QueryRow(countQuery, conversationID).Scan(&totalCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get message count: %v", err)
	}

	// Calculate total pages
	totalPages := (totalCount + pageSize - 1) / pageSize

	// Get paginated messages
	query := `SELECT id, conversation_id, role, content, created_at FROM messages 
			  WHERE conversation_id = ? 
			  ORDER BY created_at ASC 
			  LIMIT ? OFFSET ?`

	rows, err := database.Query(query, conversationID, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get paginated messages: %v", err)
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var msg Message
		err := rows.Scan(&msg.ID, &msg.ConversationID, &msg.Role, &msg.Content, &msg.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan message: %v", err)
		}
		messages = append(messages, msg)
	}

	// Create paginated response
	paginatedHistory := &PaginatedChatHistory{
		Messages:    messages,
		TotalCount:  totalCount,
		CurrentPage: page,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
		PageSize:    pageSize,
	}

	// Cache the result in Redis for 30 minutes (shorter than full conversation cache)
	historyJSON, _ := json.Marshal(paginatedHistory)
	db.RedisClient.Set(ctx, redisKey, historyJSON, 30*time.Minute)

	log.Printf("Retrieved page %d of conversation %s: %d messages (total: %d)", page, conversationID, len(messages), totalCount)
	return paginatedHistory, nil
}

// SaveMessage saves a new message to both MySQL and updates Redis cache
func SaveMessage(database *sql.DB, conversationID, role, content string) (*Message, error) {
	messageID := uuid.New().String()

	// Save to MySQL
	query := `INSERT INTO messages (id, conversation_id, role, content) VALUES (?, ?, ?, ?)`
	_, err := database.Exec(query, messageID, conversationID, role, content)
	if err != nil {
		return nil, fmt.Errorf("failed to save message: %v", err)
	}

	message := &Message{
		ID:             messageID,
		ConversationID: conversationID,
		Role:           role,
		Content:        content,
		CreatedAt:      time.Now(),
	}

	// Update conversation's updated_at timestamp
	updateQuery := `UPDATE conversations SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	database.Exec(updateQuery, conversationID)

	// Invalidate Redis caches to force refresh on next read
	ctx := context.Background()

	// Clear the full conversation cache
	redisKey := fmt.Sprintf("conversation:%s", conversationID)
	db.RedisClient.Del(ctx, redisKey)

	// Clear all pagination caches for this conversation
	// Use a pattern to delete all page caches for this conversation
	pattern := fmt.Sprintf("conversation:%s:page:*", conversationID)
	keys, err := db.RedisClient.Keys(ctx, pattern).Result()
	if err == nil && len(keys) > 0 {
		db.RedisClient.Del(ctx, keys...)
		log.Printf("Invalidated %d pagination cache entries for conversation %s", len(keys), conversationID)
	}

	return message, nil
}

// UpdateConversationTitle updates the title of a conversation
func UpdateConversationTitle(database *sql.DB, conversationID, userID, newTitle string) error {
	query := `UPDATE conversations SET title = ?, updated_at = CURRENT_TIMESTAMP 
			  WHERE id = ? AND user_id = ?`

	result, err := database.Exec(query, newTitle, conversationID, userID)
	if err != nil {
		return fmt.Errorf("failed to update conversation title: %v", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("conversation not found or unauthorized")
	}

	return nil
}

// DeleteConversation deletes a conversation and all its messages
func DeleteConversation(database *sql.DB, conversationID, userID string) error {
	query := `DELETE FROM conversations WHERE id = ? AND user_id = ?`

	result, err := database.Exec(query, conversationID, userID)
	if err != nil {
		return fmt.Errorf("failed to delete conversation: %v", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("conversation not found or unauthorized")
	}

	// Clear Redis cache
	ctx := context.Background()
	redisKey := fmt.Sprintf("conversation:%s", conversationID)
	db.RedisClient.Del(ctx, redisKey)

	return nil
}

// VerifyConversationOwnership checks if a user owns a conversation
func VerifyConversationOwnership(database *sql.DB, conversationID, userID string) (bool, error) {
	query := `SELECT COUNT(*) FROM conversations WHERE id = ? AND user_id = ?`

	var count int
	err := database.QueryRow(query, conversationID, userID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to verify ownership: %v", err)
	}

	return count > 0, nil
}

// isDefaultLikeTitle returns true if a title is generic or placeholder-like
func isDefaultLikeTitle(title string) bool {
	t := strings.TrimSpace(strings.ToLower(title))
	if t == "" {
		return true
	}
	switch t {
	case "new chat", "ai chat", "chat", "started chat: ai chat":
		return true
	}
	return false
}

// MaybeUpdateTitleFromFirstMessage updates the conversation title using the first user message
// if the current title appears to be a default/placeholder.
func MaybeUpdateTitleFromFirstMessage(database *sql.DB, conversationID string, firstMessageText string) {
	trimmed := strings.TrimSpace(firstMessageText)
	if trimmed == "" {
		return
	}

	// Get current title and message count
	var currentTitle string
	err := database.QueryRow(`SELECT title FROM conversations WHERE id = ?`, conversationID).Scan(&currentTitle)
	if err != nil {
		return
	}

	// Only update if current title looks default-like
	if !isDefaultLikeTitle(currentTitle) {
		return
	}

	// Ensure this is the first (or very early) message to avoid noisy renames
	var msgCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM messages WHERE conversation_id = ?`, conversationID).Scan(&msgCount); err != nil {
		return
	}
	if msgCount > 2 { // user + assistant already present; skip retitling later
		return
	}

	// Derive a short, clean title from the first message
	candidate := strings.ReplaceAll(trimmed, "\n", " ")
	if len(candidate) > 60 {
		candidate = candidate[:60]
	}
	candidate = strings.TrimSpace(candidate)
	if candidate == "" {
		return
	}

	// Update title
	_, _ = database.Exec(`UPDATE conversations SET title = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, candidate, conversationID)
}
