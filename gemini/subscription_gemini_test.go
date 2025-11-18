package gemini

import (
	"database/sql"
	"testing"
	"time"

	"github.com/nipunapamuditha/contextalarm/models"
	_ "github.com/go-sql-driver/mysql"
)

// MockSubscriptionService for testing
type MockSubscriptionService struct {
	subscriptions []models.PersonalSubscription
	stats         *models.SubscriptionStats
}

func (m *MockSubscriptionService) GetUserPersonalSubscriptions(userEmail string) ([]models.PersonalSubscription, error) {
	return m.subscriptions, nil
}

func (m *MockSubscriptionService) GetPersonalSubscriptionStats(userEmail string) (*models.SubscriptionStats, error) {
	return m.stats, nil
}

func (m *MockSubscriptionService) CreatePersonalSubscription(userEmail string, req *models.CreateSubscriptionRequest) (*models.PersonalSubscription, error) {
	// Parse next billing date if provided
	var nextBillingDate *time.Time
	if req.NextBillingDate != nil && *req.NextBillingDate != "" {
		parsedDate, err := time.Parse("2006-01-02", *req.NextBillingDate)
		if err == nil {
			nextBillingDate = &parsedDate
		}
	}

	subscription := &models.PersonalSubscription{
		ID:               len(m.subscriptions) + 1,
		UserEmail:        userEmail,
		SubscriptionName: req.SubscriptionName,
		Provider:         req.Provider,
		MonthlyCost:      req.MonthlyCost,
		BillingCycle:     req.BillingCycle,
		NextBillingDate:  nextBillingDate,
		Status:           "active",
		Description:      req.Description,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	m.subscriptions = append(m.subscriptions, *subscription)
	return subscription, nil
}

func (m *MockSubscriptionService) UpdatePersonalSubscription(userEmail string, subscriptionID int, req *models.UpdateSubscriptionRequest) (*models.PersonalSubscription, error) {
	for i, sub := range m.subscriptions {
		if sub.ID == subscriptionID && sub.UserEmail == userEmail {
			if req.SubscriptionName != "" {
				m.subscriptions[i].SubscriptionName = req.SubscriptionName
			}
			if req.Provider != "" {
				m.subscriptions[i].Provider = req.Provider
			}
			if req.MonthlyCost != nil {
				m.subscriptions[i].MonthlyCost = *req.MonthlyCost
			}
			if req.BillingCycle != "" {
				m.subscriptions[i].BillingCycle = req.BillingCycle
			}
			if req.Status != "" {
				m.subscriptions[i].Status = req.Status
			}
			if req.Description != "" {
				m.subscriptions[i].Description = req.Description
			}
			if req.NextBillingDate != nil && *req.NextBillingDate != "" {
				parsedDate, err := time.Parse("2006-01-02", *req.NextBillingDate)
				if err == nil {
					m.subscriptions[i].NextBillingDate = &parsedDate
				}
			}
			m.subscriptions[i].UpdatedAt = time.Now()
			return &m.subscriptions[i], nil
		}
	}
	return nil, sql.ErrNoRows
}

func (m *MockSubscriptionService) GetPersonalSubscriptionByID(userEmail string, subscriptionID int) (*models.PersonalSubscription, error) {
	for _, sub := range m.subscriptions {
		if sub.ID == subscriptionID && sub.UserEmail == userEmail {
			return &sub, nil
		}
	}
	return nil, sql.ErrNoRows
}

func (m *MockSubscriptionService) DeletePersonalSubscription(userEmail string, subscriptionID int) error {
	for i, sub := range m.subscriptions {
		if sub.ID == subscriptionID && sub.UserEmail == userEmail {
			m.subscriptions = append(m.subscriptions[:i], m.subscriptions[i+1:]...)
			return nil
		}
	}
	return sql.ErrNoRows
}

func TestSubscriptionGeminiService_HandleAddSubscription(t *testing.T) {
	// Create mock service
	mockService := &MockSubscriptionService{
		subscriptions: []models.PersonalSubscription{},
		stats: &models.SubscriptionStats{
			TotalSubscriptions:  0,
			ActiveSubscriptions: 0,
			TotalMonthlyCost:    0.0,
			UpcomingBills:       []models.PersonalSubscription{},
		},
	}

	// Create service instance (without Gemini client for unit testing)
	service := &SubscriptionGeminiService{
		subscriptionService: mockService,
	}

	// Test data
	userID := "test@example.com"
	args := map[string]interface{}{
		"subscription_name": "Netflix Premium",
		"provider":          "Netflix",
		"monthly_cost":      15.99,
		"billing_cycle":     "monthly",
		"status":            "active",
		"description":       "4K streaming plan",
	}

	response := &SubscriptionChatResponse{}

	// Test add subscription
	err := service.handleAddSubscription(userID, args, response)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify response
	if response.SubscriptionCreated == nil {
		t.Fatal("Expected subscription to be created")
	}

	if response.SubscriptionCreated.SubscriptionName != "Netflix Premium" {
		t.Errorf("Expected subscription name 'Netflix Premium', got: %s", response.SubscriptionCreated.SubscriptionName)
	}

	if response.SubscriptionCreated.Provider != "Netflix" {
		t.Errorf("Expected provider 'Netflix', got: %s", response.SubscriptionCreated.Provider)
	}

	if response.SubscriptionCreated.MonthlyCost != 15.99 {
		t.Errorf("Expected monthly cost 15.99, got: %f", response.SubscriptionCreated.MonthlyCost)
	}

	if len(response.Actions) != 1 || response.Actions[0] != "add_subscription" {
		t.Errorf("Expected actions to contain 'add_subscription', got: %v", response.Actions)
	}

	// Note: Success field is set by the ProcessSubscriptionChat method, not by individual handlers
	// For unit testing individual handlers, we don't check the Success field
}

func TestSubscriptionGeminiService_HandleUpdateSubscription(t *testing.T) {
	// Create mock service with existing subscription
	existingSubscription := models.PersonalSubscription{
		ID:               1,
		UserEmail:        "test@example.com",
		SubscriptionName: "Netflix Basic",
		Provider:         "Netflix",
		MonthlyCost:      8.99,
		BillingCycle:     "monthly",
		Status:           "active",
		Description:      "Basic plan",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	mockService := &MockSubscriptionService{
		subscriptions: []models.PersonalSubscription{existingSubscription},
		stats: &models.SubscriptionStats{
			TotalSubscriptions:  1,
			ActiveSubscriptions: 1,
			TotalMonthlyCost:    8.99,
			UpcomingBills:       []models.PersonalSubscription{},
		},
	}

	// Create service instance
	service := &SubscriptionGeminiService{
		subscriptionService: mockService,
	}

	// Test data
	userID := "test@example.com"
	args := map[string]interface{}{
		"subscription_id":   float64(1),
		"subscription_name": "Netflix Premium",
		"monthly_cost":      15.99,
		"description":       "4K streaming plan",
	}

	response := &SubscriptionChatResponse{}

	// Test update subscription
	err := service.handleUpdateSubscription(userID, args, response)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify response
	if response.SubscriptionUpdated == nil {
		t.Fatal("Expected subscription to be updated")
	}

	if response.SubscriptionUpdated.SubscriptionName != "Netflix Premium" {
		t.Errorf("Expected subscription name 'Netflix Premium', got: %s", response.SubscriptionUpdated.SubscriptionName)
	}

	if response.SubscriptionUpdated.MonthlyCost != 15.99 {
		t.Errorf("Expected monthly cost 15.99, got: %f", response.SubscriptionUpdated.MonthlyCost)
	}

	if response.SubscriptionUpdated.Description != "4K streaming plan" {
		t.Errorf("Expected description '4K streaming plan', got: %s", response.SubscriptionUpdated.Description)
	}

	if len(response.Actions) != 1 || response.Actions[0] != "update_subscription" {
		t.Errorf("Expected actions to contain 'update_subscription', got: %v", response.Actions)
	}
}

func TestSubscriptionGeminiService_HandleDeleteSubscription(t *testing.T) {
	// Create mock service with existing subscription
	existingSubscription := models.PersonalSubscription{
		ID:               1,
		UserEmail:        "test@example.com",
		SubscriptionName: "Netflix Premium",
		Provider:         "Netflix",
		MonthlyCost:      15.99,
		BillingCycle:     "monthly",
		Status:           "active",
		Description:      "4K streaming plan",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	mockService := &MockSubscriptionService{
		subscriptions: []models.PersonalSubscription{existingSubscription},
		stats: &models.SubscriptionStats{
			TotalSubscriptions:  1,
			ActiveSubscriptions: 1,
			TotalMonthlyCost:    15.99,
			UpcomingBills:       []models.PersonalSubscription{},
		},
	}

	// Create service instance
	service := &SubscriptionGeminiService{
		subscriptionService: mockService,
	}

	// Test data
	userID := "test@example.com"
	args := map[string]interface{}{
		"subscription_id": float64(1),
	}

	response := &SubscriptionChatResponse{}

	// Test delete subscription
	err := service.handleDeleteSubscription(userID, args, response)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify response
	if response.SubscriptionDeleted == nil {
		t.Fatal("Expected subscription to be deleted")
	}

	if *response.SubscriptionDeleted != 1 {
		t.Errorf("Expected deleted subscription ID 1, got: %d", *response.SubscriptionDeleted)
	}

	if len(response.Actions) != 1 || response.Actions[0] != "delete_subscription" {
		t.Errorf("Expected actions to contain 'delete_subscription', got: %v", response.Actions)
	}

	// Verify subscription was actually removed from mock service
	if len(mockService.subscriptions) != 0 {
		t.Error("Expected subscription to be removed from mock service")
	}
}

func TestSubscriptionGeminiService_HandleQuerySubscriptions(t *testing.T) {
	// Create mock service with multiple subscriptions
	subscriptions := []models.PersonalSubscription{
		{
			ID:               1,
			UserEmail:        "test@example.com",
			SubscriptionName: "Netflix Premium",
			Provider:         "Netflix",
			MonthlyCost:      15.99,
			BillingCycle:     "monthly",
			Status:           "active",
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		},
		{
			ID:               2,
			UserEmail:        "test@example.com",
			SubscriptionName: "Spotify Premium",
			Provider:         "Spotify",
			MonthlyCost:      9.99,
			BillingCycle:     "monthly",
			Status:           "active",
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		},
		{
			ID:               3,
			UserEmail:        "test@example.com",
			SubscriptionName: "Disney+ Basic",
			Provider:         "Disney+",
			MonthlyCost:      7.99,
			BillingCycle:     "monthly",
			Status:           "paused",
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		},
	}

	mockService := &MockSubscriptionService{
		subscriptions: subscriptions,
		stats: &models.SubscriptionStats{
			TotalSubscriptions:  3,
			ActiveSubscriptions: 2,
			TotalMonthlyCost:    33.97,
			UpcomingBills:       []models.PersonalSubscription{},
		},
	}

	// Create service instance
	service := &SubscriptionGeminiService{
		subscriptionService: mockService,
	}

	userID := "test@example.com"

	// Test query all subscriptions
	t.Run("QueryAll", func(t *testing.T) {
		args := map[string]interface{}{
			"query_type": "all",
		}
		response := &SubscriptionChatResponse{}

		err := service.handleQuerySubscriptions(userID, args, response)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if len(response.SubscriptionsQueried) != 3 {
			t.Errorf("Expected 3 subscriptions, got: %d", len(response.SubscriptionsQueried))
		}

		if len(response.Actions) != 1 || response.Actions[0] != "query_subscriptions" {
			t.Errorf("Expected actions to contain 'query_subscriptions', got: %v", response.Actions)
		}
	})

	// Test query stats
	t.Run("QueryStats", func(t *testing.T) {
		args := map[string]interface{}{
			"query_type": "stats",
		}
		response := &SubscriptionChatResponse{}

		err := service.handleQuerySubscriptions(userID, args, response)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if response.StatsQueried == nil {
			t.Fatal("Expected stats to be queried")
		}

		if response.StatsQueried.TotalSubscriptions != 3 {
			t.Errorf("Expected 3 total subscriptions, got: %d", response.StatsQueried.TotalSubscriptions)
		}

		if response.StatsQueried.ActiveSubscriptions != 2 {
			t.Errorf("Expected 2 active subscriptions, got: %d", response.StatsQueried.ActiveSubscriptions)
		}
	})

	// Test query active only
	t.Run("QueryActive", func(t *testing.T) {
		args := map[string]interface{}{
			"query_type": "active",
		}
		response := &SubscriptionChatResponse{}

		err := service.handleQuerySubscriptions(userID, args, response)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if len(response.SubscriptionsQueried) != 2 {
			t.Errorf("Expected 2 active subscriptions, got: %d", len(response.SubscriptionsQueried))
		}

		// Verify all returned subscriptions are active
		for _, sub := range response.SubscriptionsQueried {
			if sub.Status != "active" {
				t.Errorf("Expected all subscriptions to be active, found: %s", sub.Status)
			}
		}
	})

	// Test query by provider
	t.Run("QueryByProvider", func(t *testing.T) {
		args := map[string]interface{}{
			"query_type": "by_provider",
		}
		response := &SubscriptionChatResponse{}

		err := service.handleQuerySubscriptions(userID, args, response)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if len(response.SubscriptionsQueried) != 3 {
			t.Errorf("Expected 3 subscriptions, got: %d", len(response.SubscriptionsQueried))
		}

		// Response should contain information about grouping by provider
		if response.Response == "" {
			t.Error("Expected response to contain provider grouping information")
		}
	})
}

func TestSubscriptionGeminiService_ValidationErrors(t *testing.T) {
	mockService := &MockSubscriptionService{
		subscriptions: []models.PersonalSubscription{},
		stats: &models.SubscriptionStats{
			TotalSubscriptions:  0,
			ActiveSubscriptions: 0,
			TotalMonthlyCost:    0.0,
			UpcomingBills:       []models.PersonalSubscription{},
		},
	}

	service := &SubscriptionGeminiService{
		subscriptionService: mockService,
	}

	userID := "test@example.com"

	// Test add subscription with missing required fields
	t.Run("AddSubscriptionMissingFields", func(t *testing.T) {
		args := map[string]interface{}{
			"subscription_name": "Netflix",
			// Missing provider and monthly_cost
		}
		response := &SubscriptionChatResponse{}

		err := service.handleAddSubscription(userID, args, response)
		if err == nil {
			t.Error("Expected error for missing required fields")
		}
	})

	// Test update subscription with invalid ID
	t.Run("UpdateSubscriptionInvalidID", func(t *testing.T) {
		args := map[string]interface{}{
			"subscription_id": "invalid", // Should be float64
		}
		response := &SubscriptionChatResponse{}

		err := service.handleUpdateSubscription(userID, args, response)
		if err == nil {
			t.Error("Expected error for invalid subscription ID")
		}
	})

	// Test delete subscription with missing ID
	t.Run("DeleteSubscriptionMissingID", func(t *testing.T) {
		args := map[string]interface{}{
			// Missing subscription_id
		}
		response := &SubscriptionChatResponse{}

		err := service.handleDeleteSubscription(userID, args, response)
		if err == nil {
			t.Error("Expected error for missing subscription ID")
		}
	})

	// Test query with unknown type
	t.Run("QueryUnknownType", func(t *testing.T) {
		args := map[string]interface{}{
			"query_type": "unknown_type",
		}
		response := &SubscriptionChatResponse{}

		err := service.handleQuerySubscriptions(userID, args, response)
		if err == nil {
			t.Error("Expected error for unknown query type")
		}
	})
}