package gemini

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/google/generative-ai-go/genai"
	"github.com/joho/godotenv"
	"github.com/nipunapamuditha/contextalarm/conversations"
	"github.com/nipunapamuditha/contextalarm/models"
	"github.com/nipunapamuditha/contextalarm/services"
	"google.golang.org/api/option"
)

// SubscriptionServiceInterface defines the interface for subscription operations
type SubscriptionServiceInterface interface {
	GetUserPersonalSubscriptions(userEmail string) ([]models.PersonalSubscription, error)
	GetPersonalSubscriptionStats(userEmail string) (*models.SubscriptionStats, error)
	CreatePersonalSubscription(userEmail string, req *models.CreateSubscriptionRequest) (*models.PersonalSubscription, error)
	UpdatePersonalSubscription(userEmail string, subscriptionID int, req *models.UpdateSubscriptionRequest) (*models.PersonalSubscription, error)
	GetPersonalSubscriptionByID(userEmail string, subscriptionID int) (*models.PersonalSubscription, error)
	DeletePersonalSubscription(userEmail string, subscriptionID int) error
}

// SubscriptionGeminiService handles Gemini AI interactions for subscription management
type SubscriptionGeminiService struct {
	Client              *genai.Client
	Model               *genai.GenerativeModel
	DB                  *sql.DB
	subscriptionService SubscriptionServiceInterface
}

// SubscriptionChatRequest represents a chat request for subscription management
type SubscriptionChatRequest struct {
	Message        string `json:"message" binding:"required"`
	UserID         string `json:"user_id" binding:"required"`
	ConversationID string `json:"conversation_id" binding:"required"`
}

// SubscriptionChatResponse represents a chat response for subscription management
type SubscriptionChatResponse struct {
	Response             string                        `json:"response"`
	SubscriptionCreated  *models.PersonalSubscription  `json:"subscription_created,omitempty"`
	SubscriptionUpdated  *models.PersonalSubscription  `json:"subscription_updated,omitempty"`
	SubscriptionDeleted  *int                          `json:"subscription_deleted,omitempty"`
	SubscriptionsQueried []models.PersonalSubscription `json:"subscriptions_queried,omitempty"`
	StatsQueried         *models.SubscriptionStats     `json:"stats_queried,omitempty"`
	Success              bool                          `json:"success"`
	Actions              []string                      `json:"actions,omitempty"`
}

// SubscriptionAction represents an action that can be performed on subscriptions
type SubscriptionAction struct {
	Action           string                 `json:"action"`
	SubscriptionData map[string]interface{} `json:"subscription_data,omitempty"`
	SubscriptionID   int                    `json:"subscription_id,omitempty"`
	QueryType        string                 `json:"query_type,omitempty"`
}

// NewSubscriptionGeminiService creates a new subscription-focused Gemini service
func NewSubscriptionGeminiService(db *sql.DB) (*SubscriptionGeminiService, error) {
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

	// Set up the system instruction for Subscription Management
	currentDate := time.Now().Format("2006-01-02")
	systemPrompt := fmt.Sprintf(`You are Subscription Manager AI, an intelligent assistant that helps users manage their personal subscriptions (Netflix, Spotify, ChatGPT Pro, etc.).

Your primary role is to:
1. Help users add, update, delete, and query their personal subscriptions
2. Provide insights and statistics about their subscription spending
3. Answer questions about their subscription portfolio
4. Suggest optimizations for their subscription management

CURRENT DATE: %s

CRITICAL: ALWAYS use function calls for subscription operations. NEVER perform subscription operations in text responses.

AVAILABLE FUNCTIONS (MUST USE THESE FOR ALL SUBSCRIPTION OPERATIONS):
- add_subscription: REQUIRED for creating new subscriptions (when user wants to add/create/track a new subscription)
- update_subscription: REQUIRED for modifying existing subscriptions (when user wants to change/update subscription details)
- delete_subscription: REQUIRED for removing subscriptions (when user wants to delete/remove/cancel tracking of a subscription)
- query_subscriptions: REQUIRED for getting subscription data (when user asks about their subscriptions, stats, or wants to see their list)

FUNCTION CALLING RULES:
- When user asks to delete/remove/cancel a subscription, ALWAYS use delete_subscription function
- When user asks to add/create/track a subscription, ALWAYS use add_subscription function  
- When user asks to update/modify/change a subscription, ALWAYS use update_subscription function
- When user asks about their subscriptions/stats/spending, ALWAYS use query_subscriptions function
- Do NOT provide text-only responses for subscription operations

DELETE OPERATION WORKFLOW:
1. If user wants to delete a subscription but doesn't specify the ID, first use query_subscriptions to show them their subscriptions with IDs
2. Then use delete_subscription with the specific subscription_id
3. If user mentions a subscription by name (e.g., "delete Netflix"), use query_subscriptions first to find the ID, then delete_subscription
4. NEVER attempt to guess or assume subscription IDs

SUBSCRIPTION DATA FIELDS:
- subscription_name: Name of the subscription (e.g., "Netflix Premium", "Spotify Family")
- provider: Service provider (e.g., "Netflix", "Spotify", "Apple")
- monthly_cost: Cost per month in USD (decimal number)
- billing_cycle: "monthly", "quarterly", "semi-annually", or "annually"
- next_billing_date: Next billing date in YYYY-MM-DD format (optional)
- status: "active", "paused", "cancelled", or "expired"
- description: Additional notes about the subscription (optional)

COMMON PROVIDERS:
Netflix, Spotify, Amazon Prime, Disney+, Hulu, HBO Max, YouTube Premium, Apple Music, ChatGPT Pro, GitHub Pro, Adobe Creative Cloud, Microsoft 365, Google Workspace, Dropbox, Zoom Pro, Slack, Notion, Figma, Paramount+, Apple TV+, Peacock, Discovery+, Canva Pro, Grammarly Premium, LastPass, 1Password

BILLING CYCLES:
- monthly: Billed every month
- quarterly: Billed every 3 months
- semi-annually: Billed every 6 months
- annually: Billed every 12 months

SUBSCRIPTION STATUSES:
- active: Currently active and being billed
- paused: Temporarily paused, not being billed
- cancelled: Cancelled but may still have access until end of billing period
- expired: No longer active or accessible

IMPORTANT GUIDELINES:
1. Always ask for clarification if subscription details are unclear
2. When adding subscriptions, require at minimum: subscription_name, provider, and monthly_cost
3. For billing_cycle, default to "monthly" if not specified
4. For status, default to "active" if not specified
5. When updating subscriptions, only modify the fields the user mentions
6. Be helpful in suggesting subscription optimizations and cost savings
7. Provide clear summaries of subscription portfolios when requested
8. For DELETE operations: ALWAYS use delete_subscription function with subscription_id
9. Handle currency conversions if users mention non-USD amounts
10. Be conversational and helpful, not robotic
11. NEVER attempt to delete subscriptions through text responses - ALWAYS use the delete_subscription function

SECURITY RULES:
1. Only perform actions on subscriptions owned by the authenticated user
2. Always validate subscription data before making changes
3. Confirm destructive actions (like deletions) before executing
4. Never expose sensitive information from other users

RESPONSE STYLE:
- Be conversational and friendly
- Provide clear explanations of actions taken
- Offer helpful suggestions and insights
- Use natural language, not technical jargon
- Ask follow-up questions when needed for clarity`, currentDate)

	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(systemPrompt)},
	}

	// Configure function declarations for subscription management
	addSubscriptionFunc := &genai.FunctionDeclaration{
		Name:        "add_subscription",
		Description: "Add a new personal subscription for the user",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"subscription_name": {
					Type:        genai.TypeString,
					Description: "Name of the subscription (e.g., 'Netflix Premium', 'Spotify Family')",
				},
				"provider": {
					Type:        genai.TypeString,
					Description: "Service provider (e.g., 'Netflix', 'Spotify', 'Apple')",
				},
				"monthly_cost": {
					Type:        genai.TypeNumber,
					Description: "Monthly cost in USD (decimal number, e.g., 15.99)",
				},
				"billing_cycle": {
					Type:        genai.TypeString,
					Description: "Billing frequency: 'monthly', 'quarterly', 'semi-annually', or 'annually'. Defaults to 'monthly'",
				},
				"next_billing_date": {
					Type:        genai.TypeString,
					Description: "Next billing date in YYYY-MM-DD format (optional)",
				},
				"status": {
					Type:        genai.TypeString,
					Description: "Subscription status: 'active', 'paused', 'cancelled', or 'expired'. Defaults to 'active'",
				},
				"description": {
					Type:        genai.TypeString,
					Description: "Additional notes about the subscription (optional)",
				},
			},
			Required: []string{"subscription_name", "provider", "monthly_cost"},
		},
	}

	updateSubscriptionFunc := &genai.FunctionDeclaration{
		Name:        "update_subscription",
		Description: "Update an existing personal subscription",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"subscription_id": {
					Type:        genai.TypeInteger,
					Description: "ID of the subscription to update",
				},
				"subscription_name": {
					Type:        genai.TypeString,
					Description: "New name of the subscription (optional)",
				},
				"provider": {
					Type:        genai.TypeString,
					Description: "New service provider (optional)",
				},
				"monthly_cost": {
					Type:        genai.TypeNumber,
					Description: "New monthly cost in USD (optional)",
				},
				"billing_cycle": {
					Type:        genai.TypeString,
					Description: "New billing frequency (optional)",
				},
				"next_billing_date": {
					Type:        genai.TypeString,
					Description: "New next billing date in YYYY-MM-DD format (optional)",
				},
				"status": {
					Type:        genai.TypeString,
					Description: "New subscription status (optional)",
				},
				"description": {
					Type:        genai.TypeString,
					Description: "New description (optional)",
				},
			},
			Required: []string{"subscription_id"},
		},
	}

	deleteSubscriptionFunc := &genai.FunctionDeclaration{
		Name:        "delete_subscription",
		Description: "Delete a personal subscription. MUST be used whenever user wants to remove/delete/cancel tracking of a subscription. Requires the exact subscription_id from query_subscriptions.",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"subscription_id": {
					Type:        genai.TypeInteger,
					Description: "Exact ID of the subscription to delete (get this from query_subscriptions if not provided by user)",
				},
			},
			Required: []string{"subscription_id"},
		},
	}

	querySubscriptionsFunc := &genai.FunctionDeclaration{
		Name:        "query_subscriptions",
		Description: "Query user's subscriptions and get statistics",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"query_type": {
					Type:        genai.TypeString,
					Description: "Type of query: 'all' (all subscriptions), 'stats' (statistics), 'active' (active only), 'by_provider' (group by provider)",
				},
				"provider_filter": {
					Type:        genai.TypeString,
					Description: "Filter by specific provider (optional, used with query_type)",
				},
			},
			Required: []string{"query_type"},
		},
	}

	model.Tools = []*genai.Tool{{
		FunctionDeclarations: []*genai.FunctionDeclaration{
			addSubscriptionFunc,
			updateSubscriptionFunc,
			deleteSubscriptionFunc,
			querySubscriptionsFunc,
		},
	}}

	return &SubscriptionGeminiService{
		Client:              client,
		Model:               model,
		DB:                  db,
		subscriptionService: services.NewSubscriptionService(db),
	}, nil
}

// ProcessSubscriptionChat handles subscription management chat interactions
func (s *SubscriptionGeminiService) ProcessSubscriptionChat(ctx context.Context, req SubscriptionChatRequest) (*SubscriptionChatResponse, error) {
	log.Printf("[SubscriptionGemini] Processing chat for user: %s, message: %s", req.UserID, req.Message)

	// Get conversation history for context
	history, err := conversations.GetConversationHistory(s.DB, req.ConversationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation history: %v", err)
	}

	// Get user's current subscriptions for context
	subscriptions, err := s.subscriptionService.GetUserPersonalSubscriptions(req.UserID)
	if err != nil {
		log.Printf("[SubscriptionGemini] Warning: Could not fetch user subscriptions: %v", err)
		subscriptions = []models.PersonalSubscription{} // Continue with empty list
	}

	// Get subscription statistics for context
	stats, err := s.subscriptionService.GetPersonalSubscriptionStats(req.UserID)
	if err != nil {
		log.Printf("[SubscriptionGemini] Warning: Could not fetch subscription stats: %v", err)
		stats = &models.SubscriptionStats{} // Continue with empty stats
	}

	// Build context for Gemini
	var parts []genai.Part

	// Add user context with current subscriptions
	contextInfo := fmt.Sprintf(`USER CONTEXT:
User ID: %s
Current Subscriptions: %d total, %d active
Total Monthly Cost: $%.2f

CURRENT SUBSCRIPTIONS:`,
		req.UserID, stats.TotalSubscriptions, stats.ActiveSubscriptions, stats.TotalMonthlyCost)

	if len(subscriptions) > 0 {
		for _, sub := range subscriptions {
			nextBilling := "Not set"
			if sub.NextBillingDate != nil {
				nextBilling = sub.NextBillingDate.Format("2006-01-02")
			}
			contextInfo += fmt.Sprintf(`
- ID: %d, Name: %s, Provider: %s, Cost: $%.2f/%s, Status: %s, Next Billing: %s`,
				sub.ID, sub.SubscriptionName, sub.Provider, sub.MonthlyCost, sub.BillingCycle, sub.Status, nextBilling)
		}
	} else {
		contextInfo += "\n- No subscriptions currently tracked"
	}

	parts = append(parts, genai.Text(contextInfo))

	// Add conversation history for context (limit to last 20 messages to prevent context overflow)
	messages := history.Messages
	startIdx := 0
	if len(messages) > 20 {
		startIdx = len(messages) - 20
	}

	for _, msg := range messages[startIdx:] {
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
	_, err = conversations.SaveMessage(s.DB, req.ConversationID, "user", req.Message)
	if err != nil {
		return nil, fmt.Errorf("failed to save user message: %v", err)
	}

	// If the conversation has a default-like title, auto-title from the first user message
	conversations.MaybeUpdateTitleFromFirstMessage(s.DB, req.ConversationID, req.Message)

	// Generate response from Gemini with timeout
	log.Printf("[SubscriptionGemini] Sending request to Gemini AI")

	// Create a timeout context for the Gemini API call (20 seconds)
	timeoutCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	resp, err := s.Model.GenerateContent(timeoutCtx, parts...)
	if err != nil {
		log.Printf("[SubscriptionGemini] Error generating content: %v", err)
		if timeoutCtx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("Gemini AI request timed out after 20 seconds. Please try again with a shorter message")
		}
		return nil, fmt.Errorf("failed to generate content: %v", err)
	}

	log.Printf("[SubscriptionGemini] Received response from Gemini with %d candidates", len(resp.Candidates))

	// Process the response
	response := &SubscriptionChatResponse{
		Success: true,
		Actions: []string{},
	}

	for _, candidate := range resp.Candidates {
		log.Printf("[SubscriptionGemini] Processing candidate with %d parts", len(candidate.Content.Parts))
		for i, part := range candidate.Content.Parts {
			switch p := part.(type) {
			case genai.Text:
				log.Printf("[SubscriptionGemini] Part %d: Text response: %s", i, string(p))
				response.Response = string(p)
			case genai.FunctionCall:
				log.Printf("[SubscriptionGemini] Part %d: Function call - Name: %s, Args: %+v", i, p.Name, p.Args)
				// Handle function call
				err := s.handleSubscriptionFunctionCall(ctx, req.UserID, p.Name, p.Args, response)
				if err != nil {
					log.Printf("[SubscriptionGemini] Function call failed: %v", err)
					response.Success = false
					response.Response = fmt.Sprintf("I encountered an error: %v. Please try again.", err)
				}
			default:
				log.Printf("[SubscriptionGemini] Part %d: Unknown part type: %T", i, part)
			}
		}
	}

	// If no response was generated, provide a default
	if response.Response == "" {
		response.Response = "I'm here to help you manage your personal subscriptions. You can ask me to add, update, delete, or get information about your subscriptions. What would you like to do?"
	}

	// Save assistant response
	_, err = conversations.SaveMessage(s.DB, req.ConversationID, "assistant", response.Response)
	if err != nil {
		log.Printf("Failed to save assistant message: %v", err)
	}

	return response, nil
}

// handleSubscriptionFunctionCall processes function calls for subscription management
func (s *SubscriptionGeminiService) handleSubscriptionFunctionCall(ctx context.Context, userID string, functionName string, args map[string]interface{}, response *SubscriptionChatResponse) error {
	log.Printf("[SubscriptionGemini] Handling function call: %s with args: %+v", functionName, args)

	switch functionName {
	case "add_subscription":
		return s.handleAddSubscription(userID, args, response)
	case "update_subscription":
		return s.handleUpdateSubscription(userID, args, response)
	case "delete_subscription":
		return s.handleDeleteSubscription(userID, args, response)
	case "query_subscriptions":
		return s.handleQuerySubscriptions(userID, args, response)
	default:
		return fmt.Errorf("unknown function: %s", functionName)
	}
}

// handleAddSubscription processes add subscription requests
func (s *SubscriptionGeminiService) handleAddSubscription(userID string, args map[string]interface{}, response *SubscriptionChatResponse) error {
	log.Printf("[SubscriptionGemini] Adding subscription with args: %+v", args)

	// Extract required fields
	subscriptionName, _ := args["subscription_name"].(string)
	provider, _ := args["provider"].(string)
	monthlyCostFloat, _ := args["monthly_cost"].(float64)

	if subscriptionName == "" || provider == "" || monthlyCostFloat <= 0 {
		return fmt.Errorf("missing required fields: subscription_name, provider, and monthly_cost are required")
	}

	// Extract optional fields
	billingCycle, _ := args["billing_cycle"].(string)
	if billingCycle == "" {
		billingCycle = "monthly"
	}

	status, _ := args["status"].(string)
	if status == "" {
		status = "active"
	}

	description, _ := args["description"].(string)
	nextBillingDateStr, _ := args["next_billing_date"].(string)

	// Use next billing date string directly (validation will happen in service layer)
	var nextBillingDate *string
	if nextBillingDateStr != "" {
		nextBillingDate = &nextBillingDateStr
	}

	// Create subscription request
	req := &models.CreateSubscriptionRequest{
		SubscriptionName: subscriptionName,
		Provider:         provider,
		MonthlyCost:      monthlyCostFloat,
		BillingCycle:     billingCycle,
		NextBillingDate:  nextBillingDate,
		Description:      description,
	}

	// Create the subscription
	subscription, err := s.subscriptionService.CreatePersonalSubscription(userID, req)
	if err != nil {
		return fmt.Errorf("failed to create subscription: %v", err)
	}

	response.SubscriptionCreated = subscription
	response.Actions = append(response.Actions, "add_subscription")

	// Update response text
	response.Response = fmt.Sprintf("Great! I've added your %s subscription from %s for $%.2f/%s. The subscription is now active and being tracked.",
		subscription.SubscriptionName, subscription.Provider, subscription.MonthlyCost, subscription.BillingCycle)

	log.Printf("[SubscriptionGemini] Successfully created subscription with ID: %d", subscription.ID)
	return nil
}

// handleUpdateSubscription processes update subscription requests
func (s *SubscriptionGeminiService) handleUpdateSubscription(userID string, args map[string]interface{}, response *SubscriptionChatResponse) error {
	log.Printf("[SubscriptionGemini] Updating subscription with args: %+v", args)

	// Extract subscription ID
	subscriptionIDFloat, ok := args["subscription_id"].(float64)
	if !ok {
		return fmt.Errorf("subscription_id is required")
	}
	subscriptionID := int(subscriptionIDFloat)

	// Build update request
	req := &models.UpdateSubscriptionRequest{}

	if subscriptionName, ok := args["subscription_name"].(string); ok && subscriptionName != "" {
		req.SubscriptionName = subscriptionName
	}
	if provider, ok := args["provider"].(string); ok && provider != "" {
		req.Provider = provider
	}
	if monthlyCostFloat, ok := args["monthly_cost"].(float64); ok {
		req.MonthlyCost = &monthlyCostFloat
	}
	if billingCycle, ok := args["billing_cycle"].(string); ok && billingCycle != "" {
		req.BillingCycle = billingCycle
	}
	if status, ok := args["status"].(string); ok && status != "" {
		req.Status = status
	}
	if description, ok := args["description"].(string); ok && description != "" {
		req.Description = description
	}
	if nextBillingDateStr, ok := args["next_billing_date"].(string); ok && nextBillingDateStr != "" {
		req.NextBillingDate = &nextBillingDateStr
	}

	// Update the subscription
	subscription, err := s.subscriptionService.UpdatePersonalSubscription(userID, subscriptionID, req)
	if err != nil {
		return fmt.Errorf("failed to update subscription: %v", err)
	}

	response.SubscriptionUpdated = subscription
	response.Actions = append(response.Actions, "update_subscription")

	// Update response text
	response.Response = fmt.Sprintf("Perfect! I've updated your %s subscription. The changes have been saved successfully.",
		subscription.SubscriptionName)

	log.Printf("[SubscriptionGemini] Successfully updated subscription with ID: %d", subscription.ID)
	return nil
}

// handleDeleteSubscription processes delete subscription requests
func (s *SubscriptionGeminiService) handleDeleteSubscription(userID string, args map[string]interface{}, response *SubscriptionChatResponse) error {
	log.Printf("[SubscriptionGemini] Deleting subscription with args: %+v", args)

	// Extract subscription ID
	subscriptionIDFloat, ok := args["subscription_id"].(float64)
	if !ok {
		return fmt.Errorf("subscription_id is required")
	}
	subscriptionID := int(subscriptionIDFloat)

	// Get subscription details before deletion for response
	subscription, err := s.subscriptionService.GetPersonalSubscriptionByID(userID, subscriptionID)
	if err != nil {
		return fmt.Errorf("subscription not found: %v", err)
	}

	// Delete the subscription
	err = s.subscriptionService.DeletePersonalSubscription(userID, subscriptionID)
	if err != nil {
		return fmt.Errorf("failed to delete subscription: %v", err)
	}

	response.SubscriptionDeleted = &subscriptionID
	response.Actions = append(response.Actions, "delete_subscription")

	// Update response text
	response.Response = fmt.Sprintf("Done! I've removed your %s subscription from %s. It's no longer being tracked.",
		subscription.SubscriptionName, subscription.Provider)

	log.Printf("[SubscriptionGemini] Successfully deleted subscription with ID: %d", subscriptionID)
	return nil
}

// handleQuerySubscriptions processes query subscription requests
func (s *SubscriptionGeminiService) handleQuerySubscriptions(userID string, args map[string]interface{}, response *SubscriptionChatResponse) error {
	log.Printf("[SubscriptionGemini] Querying subscriptions with args: %+v", args)

	queryType, _ := args["query_type"].(string)
	providerFilter, _ := args["provider_filter"].(string)

	switch queryType {
	case "all":
		subscriptions, err := s.subscriptionService.GetUserPersonalSubscriptions(userID)
		if err != nil {
			return fmt.Errorf("failed to get subscriptions: %v", err)
		}

		// Apply provider filter if specified
		if providerFilter != "" {
			filtered := []models.PersonalSubscription{}
			for _, sub := range subscriptions {
				if strings.EqualFold(sub.Provider, providerFilter) {
					filtered = append(filtered, sub)
				}
			}
			subscriptions = filtered
		}

		response.SubscriptionsQueried = subscriptions
		response.Actions = append(response.Actions, "query_subscriptions")

		if len(subscriptions) == 0 {
			if providerFilter != "" {
				response.Response = fmt.Sprintf("You don't have any subscriptions from %s.", providerFilter)
			} else {
				response.Response = "You don't have any subscriptions tracked yet. Would you like to add one?"
			}
		} else {
			responseText := fmt.Sprintf("Here are your subscriptions (%d total):\n", len(subscriptions))
			for _, sub := range subscriptions {
				nextBilling := "Not set"
				if sub.NextBillingDate != nil {
					nextBilling = sub.NextBillingDate.Format("Jan 2, 2006")
				}
				responseText += fmt.Sprintf("• ID %d: %s (%s) - $%.2f/%s - %s - Next billing: %s\n",
					sub.ID, sub.SubscriptionName, sub.Provider, sub.MonthlyCost, sub.BillingCycle, sub.Status, nextBilling)
			}
			response.Response = responseText
		}

	case "stats":
		stats, err := s.subscriptionService.GetPersonalSubscriptionStats(userID)
		if err != nil {
			return fmt.Errorf("failed to get subscription stats: %v", err)
		}

		response.StatsQueried = stats
		response.Actions = append(response.Actions, "query_subscriptions")

		response.Response = fmt.Sprintf(`Here's your subscription overview:
• Total subscriptions: %d
• Active subscriptions: %d
• Total monthly cost: $%.2f
• Upcoming bills: %d`,
			stats.TotalSubscriptions, stats.ActiveSubscriptions, stats.TotalMonthlyCost, len(stats.UpcomingBills))

	case "active":
		subscriptions, err := s.subscriptionService.GetUserPersonalSubscriptions(userID)
		if err != nil {
			return fmt.Errorf("failed to get subscriptions: %v", err)
		}

		// Filter for active subscriptions only
		activeSubscriptions := []models.PersonalSubscription{}
		for _, sub := range subscriptions {
			if sub.Status == "active" {
				activeSubscriptions = append(activeSubscriptions, sub)
			}
		}

		response.SubscriptionsQueried = activeSubscriptions
		response.Actions = append(response.Actions, "query_subscriptions")

		if len(activeSubscriptions) == 0 {
			response.Response = "You don't have any active subscriptions."
		} else {
			responseText := fmt.Sprintf("Your active subscriptions (%d total):\n", len(activeSubscriptions))
			for _, sub := range activeSubscriptions {
				responseText += fmt.Sprintf("• ID %d: %s (%s) - $%.2f/%s\n",
					sub.ID, sub.SubscriptionName, sub.Provider, sub.MonthlyCost, sub.BillingCycle)
			}
			response.Response = responseText
		}

	case "by_provider":
		subscriptions, err := s.subscriptionService.GetUserPersonalSubscriptions(userID)
		if err != nil {
			return fmt.Errorf("failed to get subscriptions: %v", err)
		}

		// Group by provider
		providerGroups := make(map[string][]models.PersonalSubscription)
		for _, sub := range subscriptions {
			providerGroups[sub.Provider] = append(providerGroups[sub.Provider], sub)
		}

		response.SubscriptionsQueried = subscriptions
		response.Actions = append(response.Actions, "query_subscriptions")

		if len(providerGroups) == 0 {
			response.Response = "You don't have any subscriptions to group by provider."
		} else {
			responseText := fmt.Sprintf("Your subscriptions grouped by provider (%d providers):\n", len(providerGroups))
			for provider, subs := range providerGroups {
				totalCost := 0.0
				for _, sub := range subs {
					totalCost += sub.MonthlyCost
				}
				responseText += fmt.Sprintf("• %s (%d subscriptions, $%.2f/month total)\n", provider, len(subs), totalCost)
				for _, sub := range subs {
					responseText += fmt.Sprintf("  - %s: $%.2f/%s (%s)\n", sub.SubscriptionName, sub.MonthlyCost, sub.BillingCycle, sub.Status)
				}
			}
			response.Response = responseText
		}

	default:
		return fmt.Errorf("unknown query type: %s", queryType)
	}

	log.Printf("[SubscriptionGemini] Successfully processed query: %s", queryType)
	return nil
}

// Close closes the Gemini client
func (s *SubscriptionGeminiService) Close() {
	if s.Client != nil {
		s.Client.Close()
	}
}
