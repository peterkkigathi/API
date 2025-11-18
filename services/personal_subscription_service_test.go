package services

import (
	"errors"
	"testing"
	"time"

	"github.com/nipunapamuditha/contextalarm/models"
)

// MockPersonalSubscriptionDB is a mock implementation for personal subscription database operations
type MockPersonalSubscriptionDB struct {
	subscriptions map[string]map[int]*models.PersonalSubscription // userEmail -> subscriptionID -> subscription
	nextID        int
	shouldError   bool
	errorMessage  string
}

// NewMockPersonalSubscriptionDB creates a new mock personal subscription database
func NewMockPersonalSubscriptionDB() *MockPersonalSubscriptionDB {
	return &MockPersonalSubscriptionDB{
		subscriptions: make(map[string]map[int]*models.PersonalSubscription),
		nextID:        1,
		shouldError:   false,
	}
}

// SetError configures the mock to return an error
func (m *MockPersonalSubscriptionDB) SetError(shouldError bool, message string) {
	m.shouldError = shouldError
	m.errorMessage = message
}

// AddMockPersonalSubscription adds a mock personal subscription for testing
func (m *MockPersonalSubscriptionDB) AddMockPersonalSubscription(userEmail string, subscription *models.PersonalSubscription) {
	if m.subscriptions[userEmail] == nil {
		m.subscriptions[userEmail] = make(map[int]*models.PersonalSubscription)
	}
	
	if subscription.ID == 0 {
		subscription.ID = m.nextID
		m.nextID++
	}
	
	now := time.Now()
	if subscription.CreatedAt.IsZero() {
		subscription.CreatedAt = now
	}
	if subscription.UpdatedAt.IsZero() {
		subscription.UpdatedAt = now
	}
	
	m.subscriptions[userEmail][subscription.ID] = subscription
}

// MockPersonalSubscriptionService creates a subscription service with mocked personal subscription dependencies
type MockPersonalSubscriptionService struct {
	*SubscriptionService
	mockDB *MockPersonalSubscriptionDB
}

// NewMockPersonalSubscriptionService creates a new mock personal subscription service
func NewMockPersonalSubscriptionService() *MockPersonalSubscriptionService {
	mockDB := NewMockPersonalSubscriptionDB()
	
	// Create a mock service that uses our validation methods but bypasses the real DB
	service := &SubscriptionService{}
	
	return &MockPersonalSubscriptionService{
		SubscriptionService: service,
		mockDB:              mockDB,
	}
}

// Override methods to use mock data for personal subscriptions
func (m *MockPersonalSubscriptionService) CreatePersonalSubscription(userEmail string, req *models.CreateSubscriptionRequest) (*models.PersonalSubscription, error) {
	if m.mockDB.shouldError {
		return nil, errors.New(m.mockDB.errorMessage)
	}
	
	if userEmail == "" {
		return nil, errors.New("user email is required")
	}
	
	// Validate subscription data
	if err := m.ValidatePersonalSubscriptionData(req); err != nil {
		return nil, err
	}
	
	// Set default values
	if req.BillingCycle == "" {
		req.BillingCycle = "monthly"
	}
	
	// Parse next billing date if provided
	var nextBillingDate *time.Time
	if req.NextBillingDate != nil && *req.NextBillingDate != "" {
		parsedDate, err := time.Parse("2006-01-02", *req.NextBillingDate)
		if err == nil {
			nextBillingDate = &parsedDate
		}
	}

	// Create PersonalSubscription from request
	subscription := &models.PersonalSubscription{
		UserEmail:        userEmail,
		SubscriptionName: req.SubscriptionName,
		Provider:         req.Provider,
		MonthlyCost:      req.MonthlyCost,
		BillingCycle:     req.BillingCycle,
		NextBillingDate:  nextBillingDate,
		Status:           "active",
		Description:      req.Description,
	}
	
	m.mockDB.AddMockPersonalSubscription(userEmail, subscription)
	
	return subscription, nil
}

func (m *MockPersonalSubscriptionService) GetUserPersonalSubscriptions(userEmail string) ([]models.PersonalSubscription, error) {
	if m.mockDB.shouldError {
		return nil, errors.New(m.mockDB.errorMessage)
	}
	
	if userEmail == "" {
		return nil, errors.New("user email is required")
	}
	
	userSubs, exists := m.mockDB.subscriptions[userEmail]
	if !exists {
		return []models.PersonalSubscription{}, nil
	}
	
	var result []models.PersonalSubscription
	for _, subscription := range userSubs {
		result = append(result, *subscription)
	}
	
	return result, nil
}

func (m *MockPersonalSubscriptionService) GetPersonalSubscriptionByID(userEmail string, subscriptionID int) (*models.PersonalSubscription, error) {
	if m.mockDB.shouldError {
		return nil, errors.New(m.mockDB.errorMessage)
	}
	
	if userEmail == "" {
		return nil, errors.New("user email is required")
	}
	
	if subscriptionID <= 0 {
		return nil, errors.New("invalid subscription ID")
	}
	
	userSubs, exists := m.mockDB.subscriptions[userEmail]
	if !exists {
		return nil, errors.New("personal subscription not found")
	}
	
	subscription, exists := userSubs[subscriptionID]
	if !exists {
		return nil, errors.New("personal subscription not found")
	}
	
	return subscription, nil
}

func (m *MockPersonalSubscriptionService) UpdatePersonalSubscription(userEmail string, subscriptionID int, req *models.UpdateSubscriptionRequest) (*models.PersonalSubscription, error) {
	if m.mockDB.shouldError {
		return nil, errors.New(m.mockDB.errorMessage)
	}
	
	if userEmail == "" {
		return nil, errors.New("user email is required")
	}
	
	if subscriptionID <= 0 {
		return nil, errors.New("invalid subscription ID")
	}
	
	// Get existing subscription
	existing, err := m.GetPersonalSubscriptionByID(userEmail, subscriptionID)
	if err != nil {
		return nil, err
	}
	
	// Apply updates to existing subscription
	updated := *existing
	if req.SubscriptionName != "" {
		updated.SubscriptionName = req.SubscriptionName
	}
	if req.Provider != "" {
		updated.Provider = req.Provider
	}
	if req.MonthlyCost != nil {
		updated.MonthlyCost = *req.MonthlyCost
	}
	if req.BillingCycle != "" {
		updated.BillingCycle = req.BillingCycle
	}
	if req.NextBillingDate != nil && *req.NextBillingDate != "" {
		parsedDate, err := time.Parse("2006-01-02", *req.NextBillingDate)
		if err == nil {
			updated.NextBillingDate = &parsedDate
		}
	}
	if req.Status != "" {
		updated.Status = req.Status
	}
	if req.Description != "" {
		updated.Description = req.Description
	}
	
	// Validate updated subscription data
	if err := m.ValidatePersonalSubscriptionUpdate(&updated); err != nil {
		return nil, err
	}
	
	updated.UpdatedAt = time.Now()
	m.mockDB.subscriptions[userEmail][subscriptionID] = &updated
	
	return &updated, nil
}

func (m *MockPersonalSubscriptionService) DeletePersonalSubscription(userEmail string, subscriptionID int) error {
	if m.mockDB.shouldError {
		return errors.New(m.mockDB.errorMessage)
	}
	
	if userEmail == "" {
		return errors.New("user email is required")
	}
	
	if subscriptionID <= 0 {
		return errors.New("invalid subscription ID")
	}
	
	userSubs, exists := m.mockDB.subscriptions[userEmail]
	if !exists {
		return errors.New("personal subscription not found")
	}
	
	if _, exists := userSubs[subscriptionID]; !exists {
		return errors.New("personal subscription not found")
	}
	
	delete(userSubs, subscriptionID)
	
	return nil
}

func (m *MockPersonalSubscriptionService) GetPersonalSubscriptionStats(userEmail string) (*models.SubscriptionStats, error) {
	if m.mockDB.shouldError {
		return nil, errors.New(m.mockDB.errorMessage)
	}
	
	if userEmail == "" {
		return nil, errors.New("user email is required")
	}
	
	subscriptions, err := m.GetUserPersonalSubscriptions(userEmail)
	if err != nil {
		return nil, err
	}
	
	stats := &models.SubscriptionStats{
		TotalSubscriptions:  len(subscriptions),
		ActiveSubscriptions: 0,
		TotalMonthlyCost:    0,
		UpcomingBills:       []models.PersonalSubscription{},
	}
	
	// Calculate stats
	now := time.Now()
	nextWeek := now.AddDate(0, 0, 7)
	
	for _, sub := range subscriptions {
		if sub.Status == "active" {
			stats.ActiveSubscriptions++
			stats.TotalMonthlyCost += sub.MonthlyCost
		}
		
		// Check if billing date is in the next 7 days
		if sub.NextBillingDate != nil && sub.NextBillingDate.After(now) && sub.NextBillingDate.Before(nextWeek) {
			stats.UpcomingBills = append(stats.UpcomingBills, sub)
		}
	}
	
	return stats, nil
}

// Test functions for personal subscription operations
func TestCreatePersonalSubscription(t *testing.T) {
	service := NewMockPersonalSubscriptionService()
	
	tests := []struct {
		name          string
		userEmail     string
		request       *models.CreateSubscriptionRequest
		expectError   bool
		errorContains string
	}{
		{
			name:      "Valid Netflix subscription",
			userEmail: "test@example.com",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "Netflix Premium",
				Provider:         "Netflix",
				MonthlyCost:      15.99,
				BillingCycle:     "monthly",
				Description:      "4K streaming plan",
			},
			expectError: false,
		},
		{
			name:      "Valid Spotify subscription with default billing cycle",
			userEmail: "test@example.com",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "Spotify Premium",
				Provider:         "Spotify",
				MonthlyCost:      9.99,
				Description:      "Music streaming",
			},
			expectError: false,
		},
		{
			name:      "Empty user email",
			userEmail: "",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "Netflix",
				Provider:         "Netflix",
				MonthlyCost:      15.99,
			},
			expectError:   true,
			errorContains: "user email is required",
		},
		{
			name:      "Empty subscription name",
			userEmail: "test@example.com",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "",
				Provider:         "Netflix",
				MonthlyCost:      15.99,
			},
			expectError:   true,
			errorContains: "subscription name is required",
		},
		{
			name:      "Empty provider",
			userEmail: "test@example.com",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "Netflix",
				Provider:         "",
				MonthlyCost:      15.99,
			},
			expectError:   true,
			errorContains: "provider is required",
		},
		{
			name:      "Negative monthly cost",
			userEmail: "test@example.com",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "Netflix",
				Provider:         "Netflix",
				MonthlyCost:      -5.99,
			},
			expectError:   true,
			errorContains: "monthly cost cannot be negative",
		},
		{
			name:      "Invalid billing cycle",
			userEmail: "test@example.com",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "Netflix",
				Provider:         "Netflix",
				MonthlyCost:      15.99,
				BillingCycle:     "invalid",
			},
			expectError:   true,
			errorContains: "invalid billing cycle",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subscription, err := service.CreatePersonalSubscription(tt.userEmail, tt.request)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error for %s, got nil", tt.name)
				} else if tt.errorContains != "" && !contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error to contain '%s', got '%s'", tt.errorContains, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error for %s, got %v", tt.name, err)
				}
				if subscription == nil {
					t.Errorf("Expected subscription to be created, got nil")
				} else {
					if subscription.UserEmail != tt.userEmail {
						t.Errorf("Expected user email '%s', got '%s'", tt.userEmail, subscription.UserEmail)
					}
					if subscription.SubscriptionName != tt.request.SubscriptionName {
						t.Errorf("Expected subscription name '%s', got '%s'", tt.request.SubscriptionName, subscription.SubscriptionName)
					}
					if subscription.Status != "active" {
						t.Errorf("Expected status 'active', got '%s'", subscription.Status)
					}
					if subscription.BillingCycle == "" {
						t.Errorf("Expected billing cycle to be set, got empty")
					}
				}
			}
		})
	}
}

func TestGetUserPersonalSubscriptions(t *testing.T) {
	service := NewMockPersonalSubscriptionService()
	userEmail := "test@example.com"
	
	// Test with no subscriptions
	subscriptions, err := service.GetUserPersonalSubscriptions(userEmail)
	if err != nil {
		t.Errorf("Expected no error for empty subscriptions, got %v", err)
	}
	if len(subscriptions) != 0 {
		t.Errorf("Expected 0 subscriptions, got %d", len(subscriptions))
	}
	
	// Create a subscription
	req := &models.CreateSubscriptionRequest{
		SubscriptionName: "Netflix Premium",
		Provider:         "Netflix",
		MonthlyCost:      15.99,
		BillingCycle:     "monthly",
	}
	
	_, err = service.CreatePersonalSubscription(userEmail, req)
	if err != nil {
		t.Fatalf("Failed to create subscription: %v", err)
	}
	
	// Test with one subscription
	subscriptions, err = service.GetUserPersonalSubscriptions(userEmail)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(subscriptions) != 1 {
		t.Errorf("Expected 1 subscription, got %d", len(subscriptions))
	}
	if subscriptions[0].SubscriptionName != "Netflix Premium" {
		t.Errorf("Expected subscription name 'Netflix Premium', got '%s'", subscriptions[0].SubscriptionName)
	}
	
	// Test with invalid user email
	_, err = service.GetUserPersonalSubscriptions("")
	if err == nil {
		t.Error("Expected error for empty user email, got nil")
	}
}

func TestGetPersonalSubscriptionByID(t *testing.T) {
	service := NewMockPersonalSubscriptionService()
	userEmail := "test@example.com"
	
	// Create a subscription
	req := &models.CreateSubscriptionRequest{
		SubscriptionName: "Spotify Premium",
		Provider:         "Spotify",
		MonthlyCost:      9.99,
		BillingCycle:     "monthly",
	}
	
	created, err := service.CreatePersonalSubscription(userEmail, req)
	if err != nil {
		t.Fatalf("Failed to create subscription: %v", err)
	}
	
	// Test getting existing subscription
	subscription, err := service.GetPersonalSubscriptionByID(userEmail, created.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if subscription == nil {
		t.Error("Expected subscription, got nil")
	}
	if subscription.SubscriptionName != "Spotify Premium" {
		t.Errorf("Expected subscription name 'Spotify Premium', got '%s'", subscription.SubscriptionName)
	}
	
	// Test getting non-existent subscription
	_, err = service.GetPersonalSubscriptionByID(userEmail, 999)
	if err == nil {
		t.Error("Expected error for non-existent subscription, got nil")
	}
	
	// Test with invalid subscription ID
	_, err = service.GetPersonalSubscriptionByID(userEmail, 0)
	if err == nil {
		t.Error("Expected error for invalid subscription ID, got nil")
	}
	
	// Test with empty user email
	_, err = service.GetPersonalSubscriptionByID("", created.ID)
	if err == nil {
		t.Error("Expected error for empty user email, got nil")
	}
}

func TestUpdatePersonalSubscription(t *testing.T) {
	service := NewMockPersonalSubscriptionService()
	userEmail := "test@example.com"
	
	// Create a subscription
	req := &models.CreateSubscriptionRequest{
		SubscriptionName: "Netflix Basic",
		Provider:         "Netflix",
		MonthlyCost:      8.99,
		BillingCycle:     "monthly",
	}
	
	created, err := service.CreatePersonalSubscription(userEmail, req)
	if err != nil {
		t.Fatalf("Failed to create subscription: %v", err)
	}
	
	// Test updating subscription
	newCost := 15.99
	updateReq := &models.UpdateSubscriptionRequest{
		SubscriptionName: "Netflix Premium",
		MonthlyCost:      &newCost,
		BillingCycle:     "monthly",
		Status:           "active",
		Description:      "Upgraded to premium",
	}
	
	updated, err := service.UpdatePersonalSubscription(userEmail, created.ID, updateReq)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if updated == nil {
		t.Error("Expected updated subscription, got nil")
	} else {
		if updated.SubscriptionName != "Netflix Premium" {
			t.Errorf("Expected subscription name 'Netflix Premium', got '%s'", updated.SubscriptionName)
		}
		if updated.MonthlyCost != 15.99 {
			t.Errorf("Expected monthly cost 15.99, got %f", updated.MonthlyCost)
		}
		if updated.Description != "Upgraded to premium" {
			t.Errorf("Expected description 'Upgraded to premium', got '%s'", updated.Description)
		}
	}
	
	// Test updating non-existent subscription
	_, err = service.UpdatePersonalSubscription(userEmail, 999, updateReq)
	if err == nil {
		t.Error("Expected error for non-existent subscription, got nil")
	}
	
	// Test with invalid subscription ID
	_, err = service.UpdatePersonalSubscription(userEmail, 0, updateReq)
	if err == nil {
		t.Error("Expected error for invalid subscription ID, got nil")
	}
	
	// Test with empty user email
	_, err = service.UpdatePersonalSubscription("", created.ID, updateReq)
	if err == nil {
		t.Error("Expected error for empty user email, got nil")
	}
	
	// Test with invalid data
	invalidCost := -5.99
	invalidReq := &models.UpdateSubscriptionRequest{
		MonthlyCost: &invalidCost,
	}
	
	_, err = service.UpdatePersonalSubscription(userEmail, created.ID, invalidReq)
	if err == nil {
		t.Error("Expected error for negative cost, got nil")
	}
}

func TestDeletePersonalSubscription(t *testing.T) {
	service := NewMockPersonalSubscriptionService()
	userEmail := "test@example.com"
	
	// Create a subscription
	req := &models.CreateSubscriptionRequest{
		SubscriptionName: "Disney+",
		Provider:         "Disney",
		MonthlyCost:      7.99,
		BillingCycle:     "monthly",
	}
	
	created, err := service.CreatePersonalSubscription(userEmail, req)
	if err != nil {
		t.Fatalf("Failed to create subscription: %v", err)
	}
	
	// Verify subscription exists
	subscription, err := service.GetPersonalSubscriptionByID(userEmail, created.ID)
	if err != nil {
		t.Fatalf("Subscription should exist: %v", err)
	}
	if subscription == nil {
		t.Fatal("Expected subscription to exist")
	}
	
	// Delete the subscription
	err = service.DeletePersonalSubscription(userEmail, created.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	// Verify subscription is deleted
	_, err = service.GetPersonalSubscriptionByID(userEmail, created.ID)
	if err == nil {
		t.Error("Expected error after deletion, got nil")
	}
	
	// Test deleting non-existent subscription
	err = service.DeletePersonalSubscription(userEmail, 999)
	if err == nil {
		t.Error("Expected error for non-existent subscription, got nil")
	}
	
	// Test with invalid subscription ID
	err = service.DeletePersonalSubscription(userEmail, 0)
	if err == nil {
		t.Error("Expected error for invalid subscription ID, got nil")
	}
	
	// Test with empty user email
	err = service.DeletePersonalSubscription("", created.ID)
	if err == nil {
		t.Error("Expected error for empty user email, got nil")
	}
}

func TestGetPersonalSubscriptionStats(t *testing.T) {
	service := NewMockPersonalSubscriptionService()
	userEmail := "test@example.com"
	
	// Test with no subscriptions
	stats, err := service.GetPersonalSubscriptionStats(userEmail)
	if err != nil {
		t.Errorf("Expected no error for empty stats, got %v", err)
	}
	if stats.TotalSubscriptions != 0 {
		t.Errorf("Expected 0 total subscriptions, got %d", stats.TotalSubscriptions)
	}
	if stats.ActiveSubscriptions != 0 {
		t.Errorf("Expected 0 active subscriptions, got %d", stats.ActiveSubscriptions)
	}
	if stats.TotalMonthlyCost != 0 {
		t.Errorf("Expected 0 total monthly cost, got %f", stats.TotalMonthlyCost)
	}
	
	// Create active subscriptions
	activeReq1 := &models.CreateSubscriptionRequest{
		SubscriptionName: "Netflix Premium",
		Provider:         "Netflix",
		MonthlyCost:      15.99,
		BillingCycle:     "monthly",
	}
	
	activeReq2 := &models.CreateSubscriptionRequest{
		SubscriptionName: "Spotify Premium",
		Provider:         "Spotify",
		MonthlyCost:      9.99,
		BillingCycle:     "monthly",
	}
	
	// Create cancelled subscription
	cancelledReq := &models.CreateSubscriptionRequest{
		SubscriptionName: "HBO Max",
		Provider:         "HBO",
		MonthlyCost:      14.99,
		BillingCycle:     "monthly",
	}
	
	_, err = service.CreatePersonalSubscription(userEmail, activeReq1)
	if err != nil {
		t.Fatalf("Failed to create active subscription 1: %v", err)
	}
	
	_, err = service.CreatePersonalSubscription(userEmail, activeReq2)
	if err != nil {
		t.Fatalf("Failed to create active subscription 2: %v", err)
	}
	
	cancelled, err := service.CreatePersonalSubscription(userEmail, cancelledReq)
	if err != nil {
		t.Fatalf("Failed to create cancelled subscription: %v", err)
	}
	
	// Update one subscription to cancelled status
	updateReq := &models.UpdateSubscriptionRequest{
		Status: "cancelled",
	}
	
	_, err = service.UpdatePersonalSubscription(userEmail, cancelled.ID, updateReq)
	if err != nil {
		t.Fatalf("Failed to update subscription status: %v", err)
	}
	
	// Test stats with mixed subscriptions
	stats, err = service.GetPersonalSubscriptionStats(userEmail)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if stats.TotalSubscriptions != 3 {
		t.Errorf("Expected 3 total subscriptions, got %d", stats.TotalSubscriptions)
	}
	if stats.ActiveSubscriptions != 2 {
		t.Errorf("Expected 2 active subscriptions, got %d", stats.ActiveSubscriptions)
	}
	expectedCost := 15.99 + 9.99 // Only active subscriptions
	if stats.TotalMonthlyCost != expectedCost {
		t.Errorf("Expected total monthly cost %f, got %f", expectedCost, stats.TotalMonthlyCost)
	}
	
	// Test with empty user email
	_, err = service.GetPersonalSubscriptionStats("")
	if err == nil {
		t.Error("Expected error for empty user email, got nil")
	}
}

func TestValidatePersonalSubscriptionData(t *testing.T) {
	service := NewMockPersonalSubscriptionService()
	
	tests := []struct {
		name          string
		request       *models.CreateSubscriptionRequest
		expectError   bool
		errorContains string
	}{
		{
			name: "Valid subscription data",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "Netflix",
				Provider:         "Netflix",
				MonthlyCost:      15.99,
				BillingCycle:     "monthly",
			},
			expectError: false,
		},
		{
			name:          "Nil request",
			request:       nil,
			expectError:   true,
			errorContains: "subscription request is required",
		},
		{
			name: "Empty subscription name",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "",
				Provider:         "Netflix",
				MonthlyCost:      15.99,
			},
			expectError:   true,
			errorContains: "subscription name is required",
		},
		{
			name: "Whitespace subscription name",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "   ",
				Provider:         "Netflix",
				MonthlyCost:      15.99,
			},
			expectError:   true,
			errorContains: "subscription name is required",
		},
		{
			name: "Empty provider",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "Netflix",
				Provider:         "",
				MonthlyCost:      15.99,
			},
			expectError:   true,
			errorContains: "provider is required",
		},
		{
			name: "Negative monthly cost",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "Netflix",
				Provider:         "Netflix",
				MonthlyCost:      -5.99,
			},
			expectError:   true,
			errorContains: "monthly cost cannot be negative",
		},
		{
			name: "Invalid billing cycle",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "Netflix",
				Provider:         "Netflix",
				MonthlyCost:      15.99,
				BillingCycle:     "invalid",
			},
			expectError:   true,
			errorContains: "invalid billing cycle",
		},
		{
			name: "Valid with empty billing cycle (should use default)",
			request: &models.CreateSubscriptionRequest{
				SubscriptionName: "Netflix",
				Provider:         "Netflix",
				MonthlyCost:      15.99,
				BillingCycle:     "",
			},
			expectError: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidatePersonalSubscriptionData(tt.request)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error for %s, got nil", tt.name)
				} else if tt.errorContains != "" && !contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error to contain '%s', got '%s'", tt.errorContains, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error for %s, got %v", tt.name, err)
				}
			}
		})
	}
}

func TestValidationHelperMethods(t *testing.T) {
	service := NewMockPersonalSubscriptionService()
	
	// Test ValidateProvider
	tests := []struct {
		name     string
		provider string
		expected bool
	}{
		{"Valid provider", "Netflix", true},
		{"Custom provider", "My Custom Service", true},
		{"Empty provider", "", false},
		{"Whitespace provider", "   ", false},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.ValidateProvider(tt.provider)
			if result != tt.expected {
				t.Errorf("ValidateProvider(%s) = %v, want %v", tt.provider, result, tt.expected)
			}
		})
	}
	
	// Test ValidateBillingCycle
	billingTests := []struct {
		name  string
		cycle string
		valid bool
	}{
		{"Monthly", "monthly", true},
		{"Quarterly", "quarterly", true},
		{"Semi-annually", "semi-annually", true},
		{"Annually", "annually", true},
		{"Invalid", "invalid", false},
		{"Empty", "", false},
	}
	
	for _, tt := range billingTests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.ValidateBillingCycle(tt.cycle)
			if result != tt.valid {
				t.Errorf("ValidateBillingCycle(%s) = %v, want %v", tt.cycle, result, tt.valid)
			}
		})
	}
	
	// Test ValidateSubscriptionStatus
	statusTests := []struct {
		name   string
		status string
		valid  bool
	}{
		{"Active", "active", true},
		{"Paused", "paused", true},
		{"Cancelled", "cancelled", true},
		{"Expired", "expired", true},
		{"Invalid", "invalid", false},
		{"Empty", "", false},
	}
	
	for _, tt := range statusTests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.ValidateSubscriptionStatus(tt.status)
			if result != tt.valid {
				t.Errorf("ValidateSubscriptionStatus(%s) = %v, want %v", tt.status, result, tt.valid)
			}
		})
	}
}

func TestGetHelperMethods(t *testing.T) {
	service := NewMockPersonalSubscriptionService()
	
	// Test GetCommonProviders
	providers := service.GetCommonProviders()
	if len(providers) == 0 {
		t.Error("Expected common providers list to not be empty")
	}
	
	// Check for some expected providers
	expectedProviders := []string{"Netflix", "Spotify", "Amazon Prime"}
	for _, expected := range expectedProviders {
		found := false
		for _, provider := range providers {
			if provider == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected to find provider '%s' in common providers list", expected)
		}
	}
	
	// Test GetBillingCycles
	cycles := service.GetBillingCycles()
	expectedCycles := []string{"monthly", "quarterly", "semi-annually", "annually"}
	if len(cycles) != len(expectedCycles) {
		t.Errorf("Expected %d billing cycles, got %d", len(expectedCycles), len(cycles))
	}
	
	// Test GetSubscriptionStatuses
	statuses := service.GetSubscriptionStatuses()
	expectedStatuses := []string{"active", "paused", "cancelled", "expired"}
	if len(statuses) != len(expectedStatuses) {
		t.Errorf("Expected %d subscription statuses, got %d", len(expectedStatuses), len(statuses))
	}
}

func TestPersonalSubscriptionServiceWithDatabaseError(t *testing.T) {
	service := NewMockPersonalSubscriptionService()
	service.mockDB.SetError(true, "database connection failed")
	
	userEmail := "test@example.com"
	
	// Test that database errors are properly handled
	_, err := service.GetUserPersonalSubscriptions(userEmail)
	if err == nil {
		t.Error("Expected database error, got nil")
	}
	if !contains(err.Error(), "database connection failed") {
		t.Errorf("Expected error to contain 'database connection failed', got '%s'", err.Error())
	}
	
	// Test create with database error
	req := &models.CreateSubscriptionRequest{
		SubscriptionName: "Netflix",
		Provider:         "Netflix",
		MonthlyCost:      15.99,
	}
	
	_, err = service.CreatePersonalSubscription(userEmail, req)
	if err == nil {
		t.Error("Expected database error for create, got nil")
	}
	
	// Test stats with database error
	_, err = service.GetPersonalSubscriptionStats(userEmail)
	if err == nil {
		t.Error("Expected database error for stats, got nil")
	}
}