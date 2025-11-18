package api

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nipunapamuditha/contextalarm/middleware"
)

type DashboardHandler struct {
	DB *sql.DB
}

// Define ContextAlarm for dashboard use
type ContextAlarmDashboard struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Context     string `json:"context"`
	Condition   string `json:"condition"`
	TimeWindow  string `json:"time_window,omitempty"`
	Active      bool   `json:"active"`
	LastChecked string `json:"last_checked,omitempty"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type DashboardStats struct {
	TotalAlarms         int               `json:"totalAlarms"`
	ActiveAlarms        int               `json:"activeAlarms"`
	InactiveAlarms      int               `json:"inactiveAlarms"`
	TotalConversations  int               `json:"totalConversations"`
	ActiveConversations int               `json:"activeConversations"`
	TotalMessages       int               `json:"totalMessages"`
	RecentActivity      []ActivityItem    `json:"recentActivity"`
	ConversationStats   ConversationStats `json:"conversationStats"`
}

type ConversationStats struct {
	TodayConversations    int     `json:"todayConversations"`
	WeeklyConversations   int     `json:"weeklyConversations"`
	MonthlyConversations  int     `json:"monthlyConversations"`
	AverageMessagesPerDay float64 `json:"averageMessagesPerDay"`
}

type EnhancedConversation struct {
	ID                 string `json:"id"`
	Title              string `json:"title"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
	MessageCount       int    `json:"message_count"`
	LastMessageTime    string `json:"last_message_time,omitempty"`
	RecentUserMessages string `json:"recent_user_messages,omitempty"`
}

type ConversationAnalytics struct {
	MostActiveHour       int         `json:"mostActiveHour"`
	AverageSessionLength float64     `json:"averageSessionLength"`
	TotalWordsExchanged  int         `json:"totalWordsExchanged"`
	MostUsedKeywords     []string    `json:"mostUsedKeywords"`
	ConversationTrends   []TrendData `json:"conversationTrends"`
}

type TrendData struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type ActivityItem struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Timestamp string `json:"timestamp"`
}

func NewDashboardHandler(db *sql.DB) *DashboardHandler {
	return &DashboardHandler{DB: db}
}

// GetDashboardStats handles GET /api/dashboard/stats
func (h *DashboardHandler) GetDashboardStats(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userEmail := userID.(string)

	// Get alarm statistics
	var totalAlarms, activeAlarms int

	alarmStatsQuery := `SELECT 
		COUNT(*) as total,
		SUM(CASE WHEN active = true THEN 1 ELSE 0 END) as active
		FROM context_alarms WHERE user_id = ?`

	err := h.DB.QueryRow(alarmStatsQuery, userEmail).Scan(&totalAlarms, &activeAlarms)
	if err != nil {
		log.Printf("Error fetching alarm stats: %v", err)
		totalAlarms, activeAlarms = 0, 0
	}

	inactiveAlarms := totalAlarms - activeAlarms

	// Get comprehensive conversation statistics
	var totalConversations, activeConversations, totalMessages int
	var todayConversations, weeklyConversations, monthlyConversations int

	// Total conversations
	conversationQuery := `SELECT COUNT(*) FROM conversations WHERE user_id = ?`
	err = h.DB.QueryRow(conversationQuery, userEmail).Scan(&totalConversations)
	if err != nil {
		log.Printf("Error fetching conversation count: %v", err)
		totalConversations = 0
	}

	// Active conversations (conversations with messages in last 7 days)
	activeConversationsQuery := `SELECT COUNT(DISTINCT c.id) FROM conversations c 
		JOIN messages m ON c.id = m.conversation_id 
		WHERE c.user_id = ? AND m.created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)`
	err = h.DB.QueryRow(activeConversationsQuery, userEmail).Scan(&activeConversations)
	if err != nil {
		log.Printf("Error fetching active conversation count: %v", err)
		activeConversations = 0
	}

	// Total messages count
	totalMessagesQuery := `SELECT COUNT(m.id) FROM messages m 
		JOIN conversations c ON m.conversation_id = c.id 
		WHERE c.user_id = ?`
	err = h.DB.QueryRow(totalMessagesQuery, userEmail).Scan(&totalMessages)
	if err != nil {
		log.Printf("Error fetching total messages count: %v", err)
		totalMessages = 0
	}

	// Today's conversations
	todayQuery := `SELECT COUNT(*) FROM conversations WHERE user_id = ? AND DATE(created_at) = CURDATE()`
	err = h.DB.QueryRow(todayQuery, userEmail).Scan(&todayConversations)
	if err != nil {
		log.Printf("Error fetching today's conversations: %v", err)
		todayConversations = 0
	}

	// Weekly conversations
	weeklyQuery := `SELECT COUNT(*) FROM conversations WHERE user_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)`
	err = h.DB.QueryRow(weeklyQuery, userEmail).Scan(&weeklyConversations)
	if err != nil {
		log.Printf("Error fetching weekly conversations: %v", err)
		weeklyConversations = 0
	}

	// Monthly conversations
	monthlyQuery := `SELECT COUNT(*) FROM conversations WHERE user_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 30 DAY)`
	err = h.DB.QueryRow(monthlyQuery, userEmail).Scan(&monthlyConversations)
	if err != nil {
		log.Printf("Error fetching monthly conversations: %v", err)
		monthlyConversations = 0
	}

	// Calculate average messages per day (last 30 days)
	avgMessagesQuery := `SELECT COUNT(m.id) FROM messages m 
		JOIN conversations c ON m.conversation_id = c.id 
		WHERE c.user_id = ? AND m.created_at >= DATE_SUB(NOW(), INTERVAL 30 DAY)`
	var messagesLast30Days int
	err = h.DB.QueryRow(avgMessagesQuery, userEmail).Scan(&messagesLast30Days)
	if err != nil {
		log.Printf("Error fetching messages for average calculation: %v", err)
		messagesLast30Days = 0
	}
	averageMessagesPerDay := float64(messagesLast30Days) / 30.0

	// Get recent activity (recent alarms and conversations)
	recentActivity := h.getRecentActivity(userEmail)

	conversationStats := ConversationStats{
		TodayConversations:    todayConversations,
		WeeklyConversations:   weeklyConversations,
		MonthlyConversations:  monthlyConversations,
		AverageMessagesPerDay: averageMessagesPerDay,
	}

	stats := DashboardStats{
		TotalAlarms:         totalAlarms,
		ActiveAlarms:        activeAlarms,
		InactiveAlarms:      inactiveAlarms,
		TotalConversations:  totalConversations,
		ActiveConversations: activeConversations,
		TotalMessages:       totalMessages,
		RecentActivity:      recentActivity,
		ConversationStats:   conversationStats,
	}

	c.JSON(http.StatusOK, stats)
}

// GetRecentAlarms handles GET /api/dashboard/recent-alarms
func (h *DashboardHandler) GetRecentAlarms(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	limitStr := c.DefaultQuery("limit", "5")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 5
	}

	query := `SELECT id, user_id, title, description, context_data, condition_data, 
			  time_window, active, last_checked, created_at, updated_at 
			  FROM context_alarms WHERE user_id = ? 
			  ORDER BY created_at DESC LIMIT ?`

	rows, err := h.DB.Query(query, userID.(string), limit)
	if err != nil {
		log.Printf("Error fetching recent alarms: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get recent alarms"})
		return
	}
	defer rows.Close()

	var alarms []ContextAlarmDashboard
	for rows.Next() {
		var alarm ContextAlarmDashboard
		var lastChecked sql.NullString

		err := rows.Scan(&alarm.ID, &alarm.UserID, &alarm.Title, &alarm.Description,
			&alarm.Context, &alarm.Condition, &alarm.TimeWindow, &alarm.Active,
			&lastChecked, &alarm.CreatedAt, &alarm.UpdatedAt)
		if err != nil {
			log.Printf("Error scanning recent alarm: %v", err)
			continue
		}

		if lastChecked.Valid {
			alarm.LastChecked = lastChecked.String
		}

		alarms = append(alarms, alarm)
	}

	c.JSON(http.StatusOK, gin.H{"alarms": alarms})
}

// GetConversationAnalytics handles GET /api/dashboard/conversation-analytics
func (h *DashboardHandler) GetConversationAnalytics(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userEmail := userID.(string)

	// Get detailed conversation analytics
	analytics := h.getConversationAnalytics(userEmail)

	c.JSON(http.StatusOK, analytics)
}

// GetChatHistory handles GET /api/dashboard/chat-history with enhanced features
func (h *DashboardHandler) GetChatHistory(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Get query parameters for pagination and filtering
	limitStr := c.DefaultQuery("limit", "20")
	offsetStr := c.DefaultQuery("offset", "0")
	searchQuery := c.Query("search")
	conversationID := c.Query("conversation_id")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 20
	}
	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		offset = 0
	}

	userEmail := userID.(string)

	// Build dynamic query
	baseQuery := `SELECT c.id, c.title, c.created_at, c.updated_at,
		COUNT(m.id) as message_count,
		MAX(m.created_at) as last_message_time,
		SUBSTRING(GROUP_CONCAT(
			CASE WHEN m.role = 'user' THEN m.content END 
			ORDER BY m.created_at DESC SEPARATOR ' | '
		), 1, 200) as recent_user_messages
		FROM conversations c
		LEFT JOIN messages m ON c.id = m.conversation_id
		WHERE c.user_id = ?`

	var conditions []string
	var args []interface{}
	args = append(args, userEmail)

	// Add search condition
	if searchQuery != "" {
		conditions = append(conditions, "(c.title LIKE ? OR m.content LIKE ?)")
		searchPattern := "%" + searchQuery + "%"
		args = append(args, searchPattern, searchPattern)
	}

	// Add conversation filter
	if conversationID != "" {
		conditions = append(conditions, "c.id = ?")
		args = append(args, conversationID)
	}

	// Combine conditions
	if len(conditions) > 0 {
		baseQuery += " AND " + strings.Join(conditions, " AND ")
	}

	baseQuery += ` GROUP BY c.id, c.title, c.created_at, c.updated_at
		ORDER BY c.updated_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := h.DB.Query(baseQuery, args...)
	if err != nil {
		log.Printf("Error fetching chat history: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get chat history"})
		return
	}
	defer rows.Close()

	var conversations []EnhancedConversation
	for rows.Next() {
		var conv EnhancedConversation
		var lastMessageTime, recentMessages sql.NullString

		err := rows.Scan(&conv.ID, &conv.Title, &conv.CreatedAt, &conv.UpdatedAt,
			&conv.MessageCount, &lastMessageTime, &recentMessages)
		if err != nil {
			log.Printf("Error scanning conversation: %v", err)
			continue
		}

		if lastMessageTime.Valid {
			conv.LastMessageTime = lastMessageTime.String
		}
		if recentMessages.Valid {
			conv.RecentUserMessages = recentMessages.String
		}

		conversations = append(conversations, conv)
	}

	// Get total count for pagination
	countQuery := `SELECT COUNT(DISTINCT c.id) FROM conversations c
		LEFT JOIN messages m ON c.id = m.conversation_id
		WHERE c.user_id = ?`
	countArgs := []interface{}{userEmail}

	if searchQuery != "" {
		countQuery += " AND (c.title LIKE ? OR m.content LIKE ?)"
		searchPattern := "%" + searchQuery + "%"
		countArgs = append(countArgs, searchPattern, searchPattern)
	}

	var totalCount int
	err = h.DB.QueryRow(countQuery, countArgs...).Scan(&totalCount)
	if err != nil {
		log.Printf("Error getting total count: %v", err)
		totalCount = len(conversations)
	}

	c.JSON(http.StatusOK, gin.H{
		"conversations": conversations,
		"total":         totalCount,
		"limit":         limit,
		"offset":        offset,
		"hasMore":       offset+len(conversations) < totalCount,
	})
}

// getRecentActivity helper function to fetch recent activity items
func (h *DashboardHandler) getRecentActivity(userEmail string) []ActivityItem {
	var activities []ActivityItem

	// Get recent alarms (created in last 7 days)
	alarmQuery := `SELECT id, title, created_at FROM context_alarms 
				   WHERE user_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
				   ORDER BY created_at DESC LIMIT 3`

	rows, err := h.DB.Query(alarmQuery, userEmail)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, title, timestamp string
			if rows.Scan(&id, &title, &timestamp) == nil {
				activities = append(activities, ActivityItem{
					ID:        id,
					Type:      "alarm_created",
					Title:     "Created alarm: " + title,
					Timestamp: timestamp,
				})
			}
		}
	}

	// Get recent conversations (created in last 7 days)
	convQuery := `SELECT id, title, created_at FROM conversations 
				  WHERE user_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
				  ORDER BY created_at DESC LIMIT 3`

	rows, err = h.DB.Query(convQuery, userEmail)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, title, timestamp string
			if rows.Scan(&id, &title, &timestamp) == nil {
				activities = append(activities, ActivityItem{
					ID:        id,
					Type:      "conversation_started",
					Title:     "Started chat: " + title,
					Timestamp: timestamp,
				})
			}
		}
	}

	// Limit to 5 most recent items
	if len(activities) > 5 {
		activities = activities[:5]
	}

	return activities
}

// getConversationAnalytics helper function to fetch detailed conversation analytics
func (h *DashboardHandler) getConversationAnalytics(userEmail string) ConversationAnalytics {
	// This is a simplified version - you can enhance with more complex analytics
	analytics := ConversationAnalytics{
		MostActiveHour:       14, // Default: 2 PM
		AverageSessionLength: 15.5,
		TotalWordsExchanged:  0,
		MostUsedKeywords:     []string{"alarm", "create", "notification", "event"},
		ConversationTrends:   []TrendData{},
	}

	// Get total words exchanged (simplified)
	wordsQuery := `SELECT COUNT(m.id) * 10 FROM messages m 
		JOIN conversations c ON m.conversation_id = c.id 
		WHERE c.user_id = ?`
	h.DB.QueryRow(wordsQuery, userEmail).Scan(&analytics.TotalWordsExchanged)

	// Get conversation trends for last 7 days
	trendsQuery := `SELECT DATE(created_at) as date, COUNT(*) as count 
		FROM conversations 
		WHERE user_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
		GROUP BY DATE(created_at)
		ORDER BY date DESC`

	rows, err := h.DB.Query(trendsQuery, userEmail)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var trend TrendData
			rows.Scan(&trend.Date, &trend.Count)
			analytics.ConversationTrends = append(analytics.ConversationTrends, trend)
		}
	}

	return analytics
}

// SetupDashboardRoutes sets up all dashboard related routes
func SetupDashboardRoutes(router *gin.RouterGroup, db *sql.DB) {
	handler := NewDashboardHandler(db)

	// Apply authentication middleware
	protected := router.Group("/")
	protected.Use(middleware.RequireAuth())

	// Dashboard routes
	protected.GET("/dashboard/stats", handler.GetDashboardStats)
	protected.GET("/dashboard/recent-alarms", handler.GetRecentAlarms)
	protected.GET("/dashboard/conversation-analytics", handler.GetConversationAnalytics)
	protected.GET("/dashboard/chat-history", handler.GetChatHistory)
}
