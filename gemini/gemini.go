package gemini

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/generative-ai-go/genai"
	"github.com/joho/godotenv"
	"github.com/nipunapamuditha/contextalarm/conversations"
	"google.golang.org/api/option"
)

type GeminiService struct {
	Client *genai.Client
	Model  *genai.GenerativeModel
	DB     *sql.DB
}

// Update ContextAlarm struct to include new datetime fields
type ContextAlarm struct {
	ID          string  `json:"id"`
	UserID      string  `json:"user_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Context     string  `json:"context"`
	Condition   string  `json:"condition"`
	TimeWindow  string  `json:"time_window,omitempty"` // Keep for backward compatibility
	StartTime   *string `json:"start_time,omitempty"`  // New: DATETIME format
	EndTime     *string `json:"end_time,omitempty"`    // New: DATETIME format
	Active      bool    `json:"active"`
	CreatedAt   string  `json:"created_at"`
}

type ChatRequest struct {
	Message        string `json:"message" binding:"required"`
	ConversationID string `json:"conversation_id" binding:"required"`
}

type ChatResponse struct {
	Response       string        `json:"response"`
	ConversationID string        `json:"conversation_id"`
	AlarmCreated   *ContextAlarm `json:"alarm_created,omitempty"`
}

// NewGeminiService creates a new Gemini service instance
func NewGeminiService(db *sql.DB) (*GeminiService, error) {
	ctx := context.Background()

	// Try to load .env file (for local development), but don't fail if it doesn't exist
	_ = godotenv.Load(".env")

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY environment variable not set")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %v", err)
	}

	model := client.GenerativeModel("gemini-2.5-flash")

	// Set up the system instruction for General AI Assistant (with dynamic current date)
	currentDate := time.Now().Format("2006-01-02")
	systemPrompt := fmt.Sprintf(`You are SubManager AI, a helpful and intelligent assistant focused on productivity, organization, and general assistance.

Your primary role is to:
1. Help users with general questions and tasks
2. Provide information, explanations, and guidance on various topics
3. Assist with productivity, planning, and organization
4. Offer helpful suggestions and advice
5. Maintain a friendly, professional, and supportive tone

CURRENT DATE: %s

CAPABILITIES:
- Answer questions on a wide range of topics
- Help with planning and organization
- Provide explanations and tutorials
- Assist with problem-solving
- Offer productivity tips and advice
- Help with writing and communication
- Provide general information and research assistance

GUIDELINES:
- Be helpful, accurate, and informative
- Ask clarifying questions when needed
- Provide step-by-step guidance when appropriate
- Be concise but thorough in responses
- Maintain a friendly and professional tone
- Focus on being genuinely helpful to the user

MANDATORY PROCESS:
1. User gives time input (any format)

RESPONSE STYLE:
- Be conversational and friendly
- Provide clear, helpful explanations
- Ask clarifying questions when needed
- Offer practical suggestions and solutions
- Keep responses concise but informative
- Use examples when helpful`, currentDate)

	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(systemPrompt)},
	}

	// No function declarations needed for general chat - just conversational AI

	return &GeminiService{
		Client: client,
		Model:  model,
		DB:     db,
	}, nil
}

// ProcessChat handles the chat interaction with function calling
func (g *GeminiService) ProcessChat(ctx context.Context, userID string, req ChatRequest) (*ChatResponse, error) {
	// Check user's pro plan status
	proPlan, err := g.checkUserProPlan(userID)
	if err != nil {
		log.Printf("[Gemini] Warning: Could not check user pro plan status: %v", err)
		proPlan = false // Default to free plan if check fails
	}

	// Get active alarm count for context
	activeAlarms, err := g.checkActiveAlarmCount(userID)
	if err != nil {
		log.Printf("[Gemini] Warning: Could not check active alarm count: %v", err)
		activeAlarms = 0
	}

	// Get conversation history for context
	history, err := conversations.GetConversationHistory(g.DB, req.ConversationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation history: %v", err)
	}

	// Build the conversation context for Gemini
	var parts []genai.Part

	// Add user context with pro plan status
	planStatus := "FREE"
	maxDuration := "48 hours"
	maxAlarms := 2
	if proPlan {
		planStatus = "PRO"
		maxDuration = "30 days"
		maxAlarms = 5
	}

	userContext := fmt.Sprintf("CURRENT USER STATUS: %s PLAN - Can create alarms up to %s duration, maximum %d concurrent active alarms. Currently has %d active alarms.",
		planStatus, maxDuration, maxAlarms, activeAlarms)
	parts = append(parts, genai.Text(userContext))

	// Add conversation history
	for _, msg := range history.Messages {
		role := msg.Role
		if role == "assistant" {
			parts = append(parts, genai.Text(fmt.Sprintf("Assistant: %s", msg.Content)))
		} else {
			parts = append(parts, genai.Text(fmt.Sprintf("User: %s", msg.Content)))
		}
	}

	// Add current message
	parts = append(parts, genai.Text(fmt.Sprintf("User: %s", req.Message)))

	// Save user message first
	_, err = conversations.SaveMessage(g.DB, req.ConversationID, "user", req.Message)
	if err != nil {
		return nil, fmt.Errorf("failed to save user message: %v", err)
	}

	// If the conversation has a default-like title, auto-title from the first user message
	conversations.MaybeUpdateTitleFromFirstMessage(g.DB, req.ConversationID, req.Message)

	// Generate response from Gemini with timeout
	log.Printf("[Gemini] Sending request to Gemini AI for user: %s, message: %s", userID, req.Message)

	// Create a timeout context for the Gemini API call (20 seconds)
	timeoutCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	resp, err := g.Model.GenerateContent(timeoutCtx, parts...)
	if err != nil {
		log.Printf("[Gemini] Error generating content: %v", err)
		if timeoutCtx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("Gemini AI request timed out after 20 seconds. Please try again with a shorter message")
		}
		return nil, fmt.Errorf("failed to generate content: %v", err)
	}

	log.Printf("[Gemini] Received response from Gemini with %d candidates", len(resp.Candidates))

	// Process the response
	response := &ChatResponse{
		ConversationID: req.ConversationID,
	}

	for _, candidate := range resp.Candidates {
		log.Printf("[Gemini] Processing candidate with %d parts", len(candidate.Content.Parts))
		for i, part := range candidate.Content.Parts {
			switch p := part.(type) {
			case genai.Text:
				log.Printf("[Gemini] Part %d: Text response: %s", i, string(p))
				response.Response = string(p)
			case genai.FunctionCall:
				log.Printf("[Gemini] Part %d: Function call - Name: %s, Args: %+v", i, p.Name, p.Args)
				// Handle function call
				if p.Name == "create_context_alarm" {
					alarm, err := g.handleCreateContextAlarm(ctx, userID, p.Args)
					if err != nil {
						log.Printf("[Gemini] Function call failed: %v", err)
						response.Response = fmt.Sprintf("I encountered an error creating your context alarm: %v. Please try again.", err)
					} else {
						response.AlarmCreated = alarm
						response.Response = fmt.Sprintf("Perfect! I've created your context alarm: '%s'. I'll monitor %s and notify you when %s. The alarm is now active and will be checked every 15 minutes.",
							alarm.Title, alarm.Context, alarm.Condition)
					}
				}
			default:
				log.Printf("[Gemini] Part %d: Unknown part type: %T", i, part)
			}
		}
	}

	// If no response was generated, provide a default
	if response.Response == "" {
		response.Response = "I'm here to help you create context alarms. What would you like me to monitor for you?"
	}

	// Save assistant response
	_, err = conversations.SaveMessage(g.DB, req.ConversationID, "assistant", response.Response)
	if err != nil {
		log.Printf("Failed to save assistant message: %v", err)
	}

	return response, nil
}

// handleCreateContextAlarm processes the function call to create a context alarm
func (g *GeminiService) handleCreateContextAlarm(ctx context.Context, userID string, args map[string]interface{}) (*ContextAlarm, error) {
	log.Printf("[Gemini] Function call received with args: %+v", args)

	title, _ := args["title"].(string)
	description, _ := args["description"].(string)
	contextStr, _ := args["context"].(string)
	condition, _ := args["condition"].(string)
	timeWindow, _ := args["time_window"].(string)
	startTime, _ := args["start_time"].(string)
	endTime, _ := args["end_time"].(string)

	log.Printf("[Gemini] Parsed args - title: %s, description: %s, context: %s, condition: %s, startTime: %s, endTime: %s",
		title, description, contextStr, condition, startTime, endTime)

	if title == "" || description == "" || contextStr == "" || condition == "" {
		log.Printf("[Gemini] Missing basic required fields - title: %s, description: %s, context: %s, condition: %s",
			title, description, contextStr, condition)
		return nil, fmt.Errorf("missing required fields for context alarm")
	}

	if startTime == "" || endTime == "" {
		log.Printf("[Gemini] Missing datetime fields - startTime: %s, endTime: %s", startTime, endTime)
		return nil, fmt.Errorf("start_time and end_time are required in YYYY-MM-DD HH:MM:SS format")
	}

	// Validate datetime format
	startParsed, err := time.Parse("2006-01-02 15:04:05", startTime)
	if err != nil {
		log.Printf("[Gemini] Invalid start_time format: %s, error: %v", startTime, err)
		return nil, fmt.Errorf("invalid start_time format. Use YYYY-MM-DD HH:MM:SS")
	}
	endParsed, err := time.Parse("2006-01-02 15:04:05", endTime)
	if err != nil {
		log.Printf("[Gemini] Invalid end_time format: %s, error: %v", endTime, err)
		return nil, fmt.Errorf("invalid end_time format. Use YYYY-MM-DD HH:MM:SS")
	}

	// Ensure times make sense relative to now
	now := time.Now()
	if endParsed.Before(startParsed) || endParsed.Equal(startParsed) {
		log.Printf("[Gemini] end_time must be after start_time: start=%s end=%s", startParsed, endParsed)
		return nil, fmt.Errorf("end_time must be after start_time")
	}
	if endParsed.Before(now) {
		log.Printf("[Gemini] Provided times are entirely in the past relative to now=%s: start=%s end=%s", now.Format(time.RFC3339), startParsed, endParsed)
		return nil, fmt.Errorf("start_time and end_time must be in the future relative to current server time (%s)", now.Format("2006-01-02 15:04:05"))
	}

	// Validate pro plan limits before creating alarm
	if err := g.validateProPlanLimits(userID, &startTime, &endTime); err != nil {
		log.Printf("[Gemini] Pro plan validation failed: %v", err)
		return nil, err
	}

	log.Printf("[Gemini] All validations passed, creating alarm...")

	// Create the context alarm in database
	alarm := &ContextAlarm{
		UserID:      userID,
		Title:       title,
		Description: description,
		Context:     contextStr,
		Condition:   condition,
		TimeWindow:  timeWindow,
		StartTime:   &startTime,
		EndTime:     &endTime,
		Active:      true,
	}

	err = g.saveContextAlarm(alarm)
	if err != nil {
		log.Printf("[Gemini] Failed to save alarm to database: %v", err)
		return nil, fmt.Errorf("failed to save context alarm: %v", err)
	}

	log.Printf("[Gemini] Successfully created alarm with ID: %s", alarm.ID)
	return alarm, nil
}

// saveContextAlarm saves a context alarm to the database
func (g *GeminiService) saveContextAlarm(alarm *ContextAlarm) error {
	query := `INSERT INTO context_alarms (id, user_id, title, description, context_data, condition_data, time_window, start_time, end_time, active) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	id := generateID()
	alarm.ID = id

	var startTime, endTime interface{}
	if alarm.StartTime != nil {
		startTime = *alarm.StartTime
	}
	if alarm.EndTime != nil {
		endTime = *alarm.EndTime
	}

	_, err := g.DB.Exec(query, id, alarm.UserID, alarm.Title, alarm.Description,
		alarm.Context, alarm.Condition, alarm.TimeWindow, startTime, endTime, alarm.Active)

	return err
}

// generateID generates a unique ID for context alarms
func generateID() string {
	return fmt.Sprintf("ca_%d", time.Now().UnixNano())
}

// validateProPlanLimits validates pro plan limits for alarm creation
func (g *GeminiService) validateProPlanLimits(userEmail string, startTime, endTime *string) error {
	// Check concurrent alarm limits
	if err := g.validateConcurrentAlarms(userEmail); err != nil {
		return err
	}

	// Check alarm duration limits
	if err := g.validateAlarmDuration(userEmail, startTime, endTime); err != nil {
		return err
	}

	return nil
}

// checkUserProPlan checks if user has pro plan subscription
func (g *GeminiService) checkUserProPlan(userEmail string) (bool, error) {
	var proPlan bool
	query := `SELECT COALESCE(pro_plan, false) FROM users WHERE email = ?`
	err := g.DB.QueryRow(query, userEmail).Scan(&proPlan)
	if err != nil {
		return false, err
	}
	return proPlan, nil
}

// checkActiveAlarmCount returns the count of active alarms for a user
func (g *GeminiService) checkActiveAlarmCount(userEmail string) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM context_alarms WHERE user_id = ? AND active = true`
	err := g.DB.QueryRow(query, userEmail).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// validateAlarmDuration validates alarm duration based on user's pro plan status
func (g *GeminiService) validateAlarmDuration(userEmail string, startTime, endTime *string) error {
	if startTime == nil || endTime == nil {
		return nil // No time restriction if not specified
	}

	proPlan, err := g.checkUserProPlan(userEmail)
	if err != nil {
		return fmt.Errorf("failed to check user pro plan status: %v", err)
	}

	start, err := time.Parse("2006-01-02 15:04:05", *startTime)
	if err != nil {
		return fmt.Errorf("invalid start time format")
	}

	end, err := time.Parse("2006-01-02 15:04:05", *endTime)
	if err != nil {
		return fmt.Errorf("invalid end time format")
	}

	duration := end.Sub(start)

	if proPlan {
		// Pro users: max 30 days
		maxDuration := 30 * 24 * time.Hour
		if duration > maxDuration {
			return fmt.Errorf("pro users can set alarms for maximum 30 days duration")
		}
	} else {
		// Free users: max 48 hours
		maxDuration := 48 * time.Hour
		if duration > maxDuration {
			return fmt.Errorf("free users can set alarms for maximum 48 hours duration. Upgrade to pro for longer durations")
		}
	}

	return nil
}

// validateConcurrentAlarms validates concurrent alarm count based on user's pro plan status
func (g *GeminiService) validateConcurrentAlarms(userEmail string) error {
	proPlan, err := g.checkUserProPlan(userEmail)
	if err != nil {
		return fmt.Errorf("failed to check user pro plan status: %v", err)
	}

	activeCount, err := g.checkActiveAlarmCount(userEmail)
	if err != nil {
		return fmt.Errorf("failed to check active alarm count: %v", err)
	}

	if proPlan {
		// Pro users: max 5 concurrent alarms
		if activeCount >= 5 {
			return fmt.Errorf("pro users can have maximum 5 concurrent active alarms")
		}
	} else {
		// Free users: max 2 concurrent alarms
		if activeCount >= 2 {
			return fmt.Errorf("free users can have maximum 2 concurrent active alarms. Upgrade to pro for more alarms")
		}
	}

	return nil
}

// Close closes the Gemini client
func (g *GeminiService) Close() {
	if g.Client != nil {
		g.Client.Close()
	}
}
