package api

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nipunapamuditha/contextalarm/conversations"
	"github.com/nipunapamuditha/contextalarm/gemini"
	"github.com/nipunapamuditha/contextalarm/middleware"
	"github.com/nipunapamuditha/contextalarm/utils"
)

type ConversationHandler struct {
	DB                        *sql.DB
	GeminiService             *gemini.GeminiService
	SubscriptionGeminiService *gemini.SubscriptionGeminiService
}

type CreateConversationRequest struct {
	Title string `json:"title,omitempty"`
}

type UpdateTitleRequest struct {
	Title string `json:"title" binding:"required"`
}

type ConversationSearchResult struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
	MessageCount    int    `json:"message_count"`
	LastMessageTime string `json:"last_message_time,omitempty"`
}

type ConversationSummary struct {
	ID               string  `json:"id"`
	Title            string  `json:"title"`
	MessageCount     int     `json:"message_count"`
	WordCount        int     `json:"word_count"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
	LastMessageTime  string  `json:"last_message_time,omitempty"`
	ParticipantCount int     `json:"participant_count"`
	AverageLength    float64 `json:"average_message_length"`
}

type ConversationMetadata struct {
	ID               string                 `json:"id"`
	Title            string                 `json:"title"`
	CreatedAt        string                 `json:"created_at"`
	UpdatedAt        string                 `json:"updated_at"`
	MessageCount     int                    `json:"message_count"`
	LastActivity     string                 `json:"last_activity,omitempty"`
	Tags             []string               `json:"tags"`
	Category         string                 `json:"category,omitempty"`
	CustomProperties map[string]interface{} `json:"custom_properties"`
}

// NewConversationHandler creates a new conversation handler
func NewConversationHandler(db *sql.DB, geminiService *gemini.GeminiService) *ConversationHandler {
	// Initialize subscription Gemini service
	subscriptionGeminiService, err := gemini.NewSubscriptionGeminiService(db)
	if err != nil {
		log.Printf("Warning: Failed to initialize subscription Gemini service: %v", err)
	}

	return &ConversationHandler{
		DB:                        db,
		GeminiService:             geminiService,
		SubscriptionGeminiService: subscriptionGeminiService,
	}
}

// GetConversations handles GET /api/conversations
func (h *ConversationHandler) GetConversations(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		log.Printf("[GetConversations] Error: User not authenticated - userID not found in context")
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	log.Printf("[GetConversations] Getting conversations for user: %s", userID.(string))
	conversations, err := conversations.GetUserConversations(h.DB, userID.(string))
	if err != nil {
		log.Printf("[GetConversations] Error getting conversations for user %s: %v", userID.(string), err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to get conversations", nil, nil)
		return
	}

	log.Printf("[GetConversations] Successfully retrieved %d conversations for user %s", len(conversations), userID.(string))
	c.JSON(http.StatusOK, gin.H{"conversations": conversations})
}

// GetRecentConversations handles GET /api/conversations/recent
func (h *ConversationHandler) GetRecentConversations(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		log.Printf("[GetRecentConversations] Error: User not authenticated - userID not found in context")
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	log.Printf("[GetRecentConversations] Getting up to %d recent conversations for user: %s", limit, userID.(string))

	query := `SELECT id, user_id, title, created_at, updated_at FROM conversations 
              WHERE user_id = ? ORDER BY updated_at DESC LIMIT ?`

	rows, err := h.DB.Query(query, userID.(string), limit)
	if err != nil {
		log.Printf("[GetRecentConversations] Error querying recent conversations for user %s: %v", userID.(string), err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to get recent conversations", nil, nil)
		return
	}
	defer rows.Close()

	var recent []conversations.Conversation
	for rows.Next() {
		var conv conversations.Conversation
		if err := rows.Scan(&conv.ID, &conv.UserID, &conv.Title, &conv.CreatedAt, &conv.UpdatedAt); err != nil {
			log.Printf("[GetRecentConversations] Failed to scan conversation row: %v", err)
			continue
		}
		recent = append(recent, conv)
	}

	log.Printf("[GetRecentConversations] Returning %d conversations for user %s", len(recent), userID.(string))
	c.JSON(http.StatusOK, gin.H{"conversations": recent, "limit": limit})
}

// CreateConversation handles POST /api/conversations
func (h *ConversationHandler) CreateConversation(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		log.Printf("[CreateConversation] Error: User not authenticated - userID not found in context")
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	log.Printf("[CreateConversation] Creating conversation for user: %s", userID.(string))

	var req CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[CreateConversation] Warning: Invalid JSON body for user %s: %v, using default title", userID.(string), err)
		// If no body or invalid JSON, just use default title
		req.Title = "New Chat"
	}

	log.Printf("[CreateConversation] Creating conversation with title '%s' for user %s", req.Title, userID.(string))
	conversation, err := conversations.CreateConversation(h.DB, userID.(string), req.Title)
	if err != nil {
		log.Printf("[CreateConversation] Error creating conversation for user %s: %v", userID.(string), err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to create conversation", nil, nil)
		return
	}

	log.Printf("[CreateConversation] Successfully created conversation ID: %s for user %s", conversation.ID, userID.(string))
	c.JSON(http.StatusCreated, gin.H{"conversation": conversation})
}

// GetConversationHistory handles GET /api/conversations/:id
func (h *ConversationHandler) GetConversationHistory(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		log.Printf("[GetConversationHistory] Error: User not authenticated - userID not found in context")
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	conversationID := c.Param("id")

	// Parse pagination parameters
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "20")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	log.Printf("[GetConversationHistory] Getting paginated history for conversation %s, user %s (page: %d, size: %d)", conversationID, userID.(string), page, pageSize)

	// Verify ownership
	owned, err := conversations.VerifyConversationOwnership(h.DB, conversationID, userID.(string))
	if err != nil {
		log.Printf("[GetConversationHistory] Error verifying ownership of conversation %s: %v", conversationID, err)
		utils.JSONError(c, http.StatusForbidden, utils.ErrorCodeForbidden, "Conversation not found or unauthorized", nil, nil)
		return
	}
	if !owned {
		log.Printf("[GetConversationHistory] User %s does not own conversation %s", userID.(string), conversationID)
		utils.JSONError(c, http.StatusForbidden, utils.ErrorCodeForbidden, "Conversation not found or unauthorized", nil, nil)
		return
	}

	// Get paginated history
	paginatedHistory, err := conversations.GetPaginatedConversationHistory(h.DB, conversationID, page, pageSize)
	if err != nil {
		log.Printf("[GetConversationHistory] Error getting paginated history for conversation %s: %v", conversationID, err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to get conversation history", nil, nil)
		return
	}

	log.Printf("[GetConversationHistory] Successfully retrieved page %d with %d messages for conversation %s", page, len(paginatedHistory.Messages), conversationID)
	c.JSON(http.StatusOK, gin.H{
		"conversation_id": conversationID,
		"pagination": gin.H{
			"current_page": paginatedHistory.CurrentPage,
			"page_size":    paginatedHistory.PageSize,
			"total_pages":  paginatedHistory.TotalPages,
			"total_count":  paginatedHistory.TotalCount,
			"has_next":     paginatedHistory.HasNext,
			"has_previous": paginatedHistory.HasPrevious,
		},
		"messages": paginatedHistory.Messages,
	})
}

// GetFullConversationHistory handles GET /v1/conversations/:id/full - returns complete conversation without pagination
func (h *ConversationHandler) GetFullConversationHistory(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		log.Printf("[GetFullConversationHistory] Error: User not authenticated - userID not found in context")
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	conversationID := c.Param("id")
	log.Printf("[GetFullConversationHistory] Getting full history for conversation %s, user %s", conversationID, userID.(string))

	// Verify ownership
	owned, err := conversations.VerifyConversationOwnership(h.DB, conversationID, userID.(string))
	if err != nil {
		log.Printf("[GetFullConversationHistory] Error verifying ownership of conversation %s: %v", conversationID, err)
		utils.JSONError(c, http.StatusForbidden, utils.ErrorCodeForbidden, "Conversation not found or unauthorized", nil, nil)
		return
	}
	if !owned {
		log.Printf("[GetFullConversationHistory] User %s does not own conversation %s", userID.(string), conversationID)
		utils.JSONError(c, http.StatusForbidden, utils.ErrorCodeForbidden, "Conversation not found or unauthorized", nil, nil)
		return
	}

	// Get complete conversation history using the original method
	history, err := conversations.GetConversationHistory(h.DB, conversationID)
	if err != nil {
		log.Printf("[GetFullConversationHistory] Error getting history for conversation %s: %v", conversationID, err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to get conversation history", nil, nil)
		return
	}

	// Return complete conversation with metadata
	response := gin.H{
		"conversation_id": conversationID,
		"total_messages":  len(history.Messages),
		"messages":        history.Messages,
		"pagination":      false, // Explicitly indicate no pagination
		"retrieved_at":    time.Now().Format(time.RFC3339),
	}

	log.Printf("[GetFullConversationHistory] Successfully retrieved complete conversation %s with %d messages", conversationID, len(history.Messages))
	c.JSON(http.StatusOK, response)
}

// UpdateConversationTitle handles PUT /api/conversations/:id/title
func (h *ConversationHandler) UpdateConversationTitle(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		log.Printf("[UpdateConversationTitle] Error: User not authenticated - userID not found in context")
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	conversationID := c.Param("id")
	log.Printf("[UpdateConversationTitle] Updating title for conversation %s, user %s", conversationID, userID.(string))

	var req UpdateTitleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[UpdateConversationTitle] Error parsing request body: %v", err)
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid request", nil, nil)
		return
	}

	log.Printf("[UpdateConversationTitle] New title: '%s' for conversation %s", req.Title, conversationID)
	err := conversations.UpdateConversationTitle(h.DB, conversationID, userID.(string), req.Title)
	if err != nil {
		log.Printf("[UpdateConversationTitle] Error updating title for conversation %s: %v", conversationID, err)
		utils.JSONError(c, http.StatusForbidden, utils.ErrorCodeForbidden, "Conversation not found or unauthorized", nil, nil)
		return
	}

	log.Printf("[UpdateConversationTitle] Successfully updated title for conversation %s", conversationID)
	c.JSON(http.StatusOK, gin.H{"message": "Title updated successfully"})
}

// DeleteConversation handles DELETE /api/conversations/:id
func (h *ConversationHandler) DeleteConversation(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		log.Printf("[DeleteConversation] Error: User not authenticated - userID not found in context")
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	conversationID := c.Param("id")
	log.Printf("[DeleteConversation] Deleting conversation %s for user %s", conversationID, userID.(string))

	err := conversations.DeleteConversation(h.DB, conversationID, userID.(string))
	if err != nil {
		log.Printf("[DeleteConversation] Error deleting conversation %s: %v", conversationID, err)
		utils.JSONError(c, http.StatusForbidden, utils.ErrorCodeForbidden, "Conversation not found or unauthorized", nil, nil)
		return
	}

	log.Printf("[DeleteConversation] Successfully deleted conversation %s", conversationID)
	c.JSON(http.StatusOK, gin.H{"message": "Conversation deleted successfully"})
}

// GetConversationSummary handles GET /api/conversations/:id/summary
func (h *ConversationHandler) GetConversationSummary(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	conversationID := c.Param("id")

	// Verify ownership
	owned, err := conversations.VerifyConversationOwnership(h.DB, conversationID, userID.(string))
	if err != nil || !owned {
		utils.JSONError(c, http.StatusNotFound, utils.ErrorCodeNotFound, "Conversation not found", nil, nil)
		return
	}

	// Get conversation summary with message count, word count, etc.
	summary, err := h.getConversationSummaryData(conversationID)
	if err != nil {
		log.Printf("[GetConversationSummary] Error getting summary: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to get conversation summary", nil, nil)
		return
	}

	c.JSON(http.StatusOK, summary)
}

// GetConversationMetadata handles GET /api/conversations/:id/metadata
func (h *ConversationHandler) GetConversationMetadata(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	conversationID := c.Param("id")

	// Verify ownership
	owned, err := conversations.VerifyConversationOwnership(h.DB, conversationID, userID.(string))
	if err != nil || !owned {
		utils.JSONError(c, http.StatusNotFound, utils.ErrorCodeNotFound, "Conversation not found", nil, nil)
		return
	}

	// Get conversation metadata
	metadata, err := h.getConversationMetadataData(conversationID)
	if err != nil {
		log.Printf("[GetConversationMetadata] Error getting metadata: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to get conversation metadata", nil, nil)
		return
	}

	c.JSON(http.StatusOK, metadata)
}

// SearchConversations handles GET /api/conversations/search
func (h *ConversationHandler) SearchConversations(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	query := c.Query("q")
	limitStr := c.DefaultQuery("limit", "10")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 10
	}

	if query == "" {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Search query is required", nil, nil)
		return
	}

	// Search in conversation titles and message content
	searchQuery := `SELECT DISTINCT c.id, c.title, c.created_at, c.updated_at,
		COUNT(m.id) as message_count,
		MAX(m.created_at) as last_message_time
		FROM conversations c
		LEFT JOIN messages m ON c.id = m.conversation_id
		WHERE c.user_id = ? AND (c.title LIKE ? OR m.content LIKE ?)
		GROUP BY c.id, c.title, c.created_at, c.updated_at
		ORDER BY c.updated_at DESC
		LIMIT ?`

	searchPattern := "%" + query + "%"
	rows, err := h.DB.Query(searchQuery, userID.(string), searchPattern, searchPattern, limit)
	if err != nil {
		log.Printf("[SearchConversations] Error searching: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Search failed", nil, nil)
		return
	}
	defer rows.Close()

	var results []ConversationSearchResult
	for rows.Next() {
		var result ConversationSearchResult
		var lastMessageTime sql.NullString

		err := rows.Scan(&result.ID, &result.Title, &result.CreatedAt, &result.UpdatedAt,
			&result.MessageCount, &lastMessageTime)
		if err != nil {
			continue
		}

		if lastMessageTime.Valid {
			result.LastMessageTime = lastMessageTime.String
		}

		results = append(results, result)
	}

	c.JSON(http.StatusOK, gin.H{
		"results": results,
		"query":   query,
		"total":   len(results),
	})
}

// Chat handles POST /api/chat
func (h *ConversationHandler) Chat(c *gin.Context) {
	log.Printf("[Chat] Received chat request from user")

	userID, exists := c.Get("userID")
	if !exists {
		log.Printf("[Chat] Error: User not authenticated - userID not found in context")
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	log.Printf("[Chat] Processing chat for user: %s", userID.(string))

	var req gemini.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[Chat] Error: Invalid JSON request from user %s: %v", userID.(string), err)
		log.Printf("[Chat] Request body parsing failed - this is likely the cause of 400 error")
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid request format", nil, nil)
		return
	}

	log.Printf("[Chat] Successfully parsed request - Message: '%s', ConversationID: '%s'", req.Message, req.ConversationID)

	// Verify conversation ownership
	log.Printf("[Chat] Verifying conversation ownership for conversation ID: %s", req.ConversationID)
	owned, err := conversations.VerifyConversationOwnership(h.DB, req.ConversationID, userID.(string))
	if err != nil {
		log.Printf("[Chat] Error verifying conversation ownership for %s: %v", req.ConversationID, err)
		utils.JSONError(c, http.StatusForbidden, utils.ErrorCodeForbidden, "Conversation not found or unauthorized", nil, nil)
		return
	}
	if !owned {
		log.Printf("[Chat] User %s does not own conversation %s", userID.(string), req.ConversationID)
		utils.JSONError(c, http.StatusForbidden, utils.ErrorCodeForbidden, "Conversation not found or unauthorized", nil, nil)
		return
	}

	log.Printf("[Chat] Conversation ownership verified. Processing with Gemini...")
	// Process chat with Gemini
	response, err := h.GeminiService.ProcessChat(c.Request.Context(), userID.(string), req)
	if err != nil {
		log.Printf("[Chat] Error processing chat with Gemini for user %s: %v", userID.(string), err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to process chat", nil, nil)
		return
	}

	log.Printf("[Chat] Successfully processed chat for user %s", userID.(string))
	c.JSON(http.StatusOK, response)
}

// SubscriptionChat handles POST /api/chat/gemini - AI chat for subscription management
func (h *ConversationHandler) SubscriptionChat(c *gin.Context) {
	log.Printf("[SubscriptionChat] Received subscription chat request")

	// Get userEmail from context (set by middleware)
	userEmail, emailExists := c.Get("userEmail")
	if !emailExists {
		log.Printf("[SubscriptionChat] Error: User email not found in context")
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User email not authenticated", nil, nil)
		return
	}

	log.Printf("[SubscriptionChat] Processing subscription chat for user: %s", userEmail.(string))

	var req gemini.SubscriptionChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[SubscriptionChat] Error: Invalid JSON request from user %s: %v", userEmail.(string), err)
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid request format", err.Error(), nil)
		return
	}

	// Use the authenticated user's email as the user ID for subscription service
	req.UserID = userEmail.(string)

	log.Printf("[SubscriptionChat] Successfully parsed request - Message: '%s', UserID: '%s', ConversationID: '%s'", req.Message, req.UserID, req.ConversationID)

	// Verify conversation ownership or create if it doesn't exist
	log.Printf("[SubscriptionChat] Verifying conversation ownership for conversation ID: %s", req.ConversationID)
	owned, err := conversations.VerifyConversationOwnership(h.DB, req.ConversationID, userEmail.(string))
	if err != nil || !owned {
		log.Printf("[SubscriptionChat] Conversation %s not found or not owned by user %s, creating new one", req.ConversationID, userEmail.(string))

		// Create a new conversation for this user
		newConversation, createErr := conversations.CreateConversation(h.DB, userEmail.(string), "Subscription Management Chat")
		if createErr != nil {
			log.Printf("[SubscriptionChat] Failed to create new conversation for user %s: %v", userEmail.(string), createErr)
			utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to create conversation", nil, nil)
			return
		}

		// Update the request to use the new conversation ID
		req.ConversationID = newConversation.ID
		log.Printf("[SubscriptionChat] Created new conversation %s for user %s", req.ConversationID, userEmail.(string))
	}

	if h.SubscriptionGeminiService == nil {
		log.Printf("[SubscriptionChat] Error: Subscription Gemini service not initialized")
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Subscription service not available", nil, nil)
		return
	}

	log.Printf("[SubscriptionChat] Processing with subscription Gemini service...")
	// Process chat with subscription Gemini service
	response, err := h.SubscriptionGeminiService.ProcessSubscriptionChat(c.Request.Context(), req)
	if err != nil {
		log.Printf("[SubscriptionChat] Error processing subscription chat for user %s: %v", userEmail.(string), err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to process subscription chat", err.Error(), nil)
		return
	}

	log.Printf("[SubscriptionChat] Successfully processed subscription chat for user %s", userEmail.(string))
	c.JSON(http.StatusOK, response)
}

// Helper methods for enhanced conversation features

// getConversationSummaryData retrieves comprehensive summary data for a conversation
func (h *ConversationHandler) getConversationSummaryData(conversationID string) (*ConversationSummary, error) {
	query := `SELECT c.id, c.title, c.created_at, c.updated_at,
		COUNT(m.id) as message_count,
		COALESCE(SUM(LENGTH(m.content)), 0) as total_characters,
		MAX(m.created_at) as last_message_time
		FROM conversations c
		LEFT JOIN messages m ON c.id = m.conversation_id
		WHERE c.id = ?
		GROUP BY c.id, c.title, c.created_at, c.updated_at`

	var summary ConversationSummary
	var totalCharacters int
	var lastMessageTime sql.NullString

	err := h.DB.QueryRow(query, conversationID).Scan(
		&summary.ID, &summary.Title, &summary.CreatedAt, &summary.UpdatedAt,
		&summary.MessageCount, &totalCharacters, &lastMessageTime,
	)
	if err != nil {
		return nil, err
	}

	if lastMessageTime.Valid {
		summary.LastMessageTime = lastMessageTime.String
	}

	// Calculate word count (approximate)
	summary.WordCount = totalCharacters / 5 // Rough estimate: 5 chars per word

	// Calculate average message length
	if summary.MessageCount > 0 {
		summary.AverageLength = float64(totalCharacters) / float64(summary.MessageCount)
	}

	// Set participant count (simplified - just user + AI for now)
	if summary.MessageCount > 0 {
		summary.ParticipantCount = 2 // User + AI
	} else {
		summary.ParticipantCount = 1 // Just user
	}

	return &summary, nil
}

// getConversationMetadataData retrieves metadata for a conversation
func (h *ConversationHandler) getConversationMetadataData(conversationID string) (*ConversationMetadata, error) {
	query := `SELECT c.id, c.title, c.created_at, c.updated_at,
		COUNT(m.id) as message_count,
		MAX(m.created_at) as last_activity
		FROM conversations c
		LEFT JOIN messages m ON c.id = m.conversation_id
		WHERE c.id = ?
		GROUP BY c.id, c.title, c.created_at, c.updated_at`

	var metadata ConversationMetadata
	var lastActivity sql.NullString

	err := h.DB.QueryRow(query, conversationID).Scan(
		&metadata.ID, &metadata.Title, &metadata.CreatedAt, &metadata.UpdatedAt,
		&metadata.MessageCount, &lastActivity,
	)
	if err != nil {
		return nil, err
	}

	if lastActivity.Valid {
		metadata.LastActivity = lastActivity.String
	}

	// Initialize empty collections
	metadata.Tags = []string{}
	metadata.CustomProperties = make(map[string]interface{})

	// Set category based on conversation characteristics
	if metadata.MessageCount > 50 {
		metadata.Category = "extensive"
	} else if metadata.MessageCount > 10 {
		metadata.Category = "active"
	} else {
		metadata.Category = "brief"
	}

	return &metadata, nil
}

// SetupConversationRoutes sets up all conversation-related routes
func SetupConversationRoutes(router *gin.RouterGroup, db *sql.DB, geminiService *gemini.GeminiService) {
	handler := NewConversationHandler(db, geminiService)

	// Apply authentication middleware to all routes
	protected := router.Group("/")
	protected.Use(middleware.RequireAuth())

	// Conversation management routes
	protected.GET("/conversations", handler.GetConversations)
	protected.GET("/conversations/recent", handler.GetRecentConversations)
	protected.POST("/conversations", handler.CreateConversation)
	protected.GET("/conversations/search", handler.SearchConversations)
	protected.GET("/conversations/:id", handler.GetConversationHistory)
	protected.GET("/conversations/:id/full", handler.GetFullConversationHistory)
	protected.GET("/conversations/:id/summary", handler.GetConversationSummary)
	protected.GET("/conversations/:id/metadata", handler.GetConversationMetadata)
	protected.PUT("/conversations/:id/title", handler.UpdateConversationTitle)
	protected.DELETE("/conversations/:id", handler.DeleteConversation)

	// Chat routes
	protected.POST("/chat", handler.Chat)
	protected.POST("/chat/gemini", handler.SubscriptionChat)
}
