package services

import (
	"errors"
	"testing"
	"time"

	"github.com/nipunapamuditha/contextalarm/models"
)

// MockSubscriptionDB is a mock implementation of the subscription database operations
type MockSubscriptionDB struct {
	subscriptions map[string]map[string]*models.SubscriptionSummary // userID -> subscriptionName -> summary
	features      map[string]map[string]map[string]*models.SubscriptionFeature // userID -> subscriptionName -> featureName -> feature
	shouldError   bool
	errorMessage  string
}

// NewMockSubscriptionDB creates a new mock subscription database
func NewMockSubscriptionDB() *MockSubscriptionDB {
	return &MockSubscriptionDB{
		subscriptions: make(map[string]map[string]*models.SubscriptionSummary),
		features:      make(map[string]map[string]map[string]*models.SubscriptionFeature),
		shouldError:   false,
	}
}

// SetError configures the mock to return an error
func (m *MockSubscriptionDB) SetError(shouldError bool, message string) {
	m.shouldError = shouldError
	m.errorMessage = message
}

// AddMockSubscription adds a mock subscription for testing
func (m *MockSubscriptionDB) AddMockSubscription(userID int, subscriptionName string, features []models.SubscriptionFeature) {
	userIDStr := string(rune(userID))
	
	if m.subscriptions[userIDStr] == nil {
		m.subscriptions[userIDStr] = make(map[string]*models.SubscriptionSummary)
	}
	if m.features[userIDStr] == nil {
		m.features[userIDStr] = make(map[string]map[string]*models.SubscriptionFeature)
	}
	if m.features[userIDStr][subscriptionName] == nil {
		m.features[userIDStr][subscriptionName] = make(map[string]*models.SubscriptionFeature)
	}

	enabledCount := 0
	lastUpdated := time.Now()
	
	for _, feature := range features {
		if feature.IsEnabled {
			enabledCount++
		}
		if feature.UpdatedAt.After(lastUpdated) {
			lastUpdated = feature.UpdatedAt
		}
		m.features[userIDStr][subscriptionName][feature.FeatureName] = &feature
	}

	summary := &models.SubscriptionSummary{
		Name:          subscriptionName,
		Features:      features,
		EnabledCount:  enabledCount,
		TotalFeatures: len(features),
		LastUpdated:   lastUpdated,
	}

	m.subscriptions[userIDStr][subscriptionName] = summary
}

// MockSubscriptionService creates a subscription service with mocked dependencies
type MockSubscriptionService struct {
	*SubscriptionService
	mockDB *MockSubscriptionDB
}

// NewMockSubscriptionService creates a new mock subscription service
func NewMockSubscriptionService() *MockSubscriptionService {
	mockDB := NewMockSubscriptionDB()
	
	// Create a mock service that uses our validation methods but bypasses the real DB
	service := &SubscriptionService{}
	
	return &MockSubscriptionService{
		SubscriptionService: service,
		mockDB:              mockDB,
	}
}

// Override methods to use mock data
func (m *MockSubscriptionService) GetUserSubscriptions(userID int) ([]models.SubscriptionSummary, error) {
	if m.mockDB.shouldError {
		return nil, errors.New(m.mockDB.errorMessage)
	}
	
	if userID <= 0 {
		return nil, errors.New("invalid user ID")
	}

	userIDStr := string(rune(userID))
	userSubs, exists := m.mockDB.subscriptions[userIDStr]
	if !exists {
		return []models.SubscriptionSummary{}, nil
	}

	var result []models.SubscriptionSummary
	for _, summary := range userSubs {
		result = append(result, *summary)
	}

	return result, nil
}

func (m *MockSubscriptionService) GetSubscription(userID int, subscriptionName string) (*models.SubscriptionSummary, error) {
	if m.mockDB.shouldError {
		return nil, errors.New(m.mockDB.errorMessage)
	}
	
	if userID <= 0 {
		return nil, errors.New("invalid user ID")
	}

	if !m.ValidateSubscriptionName(subscriptionName) {
		return nil, errors.New("invalid subscription name")
	}

	userIDStr := string(rune(userID))
	userSubs, exists := m.mockDB.subscriptions[userIDStr]
	if !exists {
		return nil, errors.New("subscription not found")
	}

	summary, exists := userSubs[subscriptionName]
	if !exists {
		return nil, errors.New("subscription not found")
	}

	return summary, nil
}

func (m *MockSubscriptionService) CreateSubscription(userID int, subscriptionName string) error {
	if m.mockDB.shouldError {
		return errors.New(m.mockDB.errorMessage)
	}

	if userID <= 0 {
		return errors.New("invalid user ID")
	}

	if !m.ValidateSubscriptionName(subscriptionName) {
		return errors.New("invalid subscription name")
	}

	// Check if subscription already exists
	userIDStr := string(rune(userID))
	if userSubs, exists := m.mockDB.subscriptions[userIDStr]; exists {
		if _, exists := userSubs[subscriptionName]; exists {
			return errors.New("subscription already exists")
		}
	}

	// Create subscription with default features
	defaultFeatures := models.GetDefaultFeaturesForSubscription(subscriptionName)
	var features []models.SubscriptionFeature
	now := time.Now()

	for _, featureName := range defaultFeatures {
		feature := models.SubscriptionFeature{
			UserID:           userID,
			SubscriptionName: subscriptionName,
			FeatureName:      featureName,
			IsEnabled:        false,
			CreatedAt:        now,
			UpdatedAt:        now,
		}
		features = append(features, feature)
	}

	m.mockDB.AddMockSubscription(userID, subscriptionName, features)
	return nil
}

func (m *MockSubscriptionService) ToggleFeature(userID int, subscriptionName, featureName string, isEnabled bool) error {
	if m.mockDB.shouldError {
		return errors.New(m.mockDB.errorMessage)
	}

	if userID <= 0 {
		return errors.New("invalid user ID")
	}

	if !m.ValidateSubscriptionName(subscriptionName) {
		return errors.New("invalid subscription name")
	}

	if !m.ValidateFeatureName(subscriptionName, featureName) {
		return errors.New("invalid feature name")
	}

	userIDStr := string(rune(userID))
	userFeatures, exists := m.mockDB.features[userIDStr]
	if !exists {
		return errors.New("subscription not found")
	}

	subscriptionFeatures, exists := userFeatures[subscriptionName]
	if !exists {
		return errors.New("subscription not found")
	}

	feature, exists := subscriptionFeatures[featureName]
	if !exists {
		return errors.New("feature not found")
	}

	feature.IsEnabled = isEnabled
	feature.UpdatedAt = time.Now()

	return nil
}

func (m *MockSubscriptionService) DeleteSubscription(userID int, subscriptionName string) error {
	if m.mockDB.shouldError {
		return errors.New(m.mockDB.errorMessage)
	}

	if userID <= 0 {
		return errors.New("invalid user ID")
	}

	if !m.ValidateSubscriptionName(subscriptionName) {
		return errors.New("invalid subscription name")
	}

	userIDStr := string(rune(userID))
	userSubs, exists := m.mockDB.subscriptions[userIDStr]
	if !exists {
		return errors.New("subscription not found")
	}

	if _, exists := userSubs[subscriptionName]; !exists {
		return errors.New("subscription not found")
	}

	delete(userSubs, subscriptionName)
	if userFeatures, exists := m.mockDB.features[userIDStr]; exists {
		delete(userFeatures, subscriptionName)
	}

	return nil
}

func (m *MockSubscriptionService) BatchToggleFeatures(userID int, subscriptionName string, featureToggles map[string]bool) error {
	if m.mockDB.shouldError {
		return errors.New(m.mockDB.errorMessage)
	}

	if userID <= 0 {
		return errors.New("invalid user ID")
	}

	if !m.ValidateSubscriptionName(subscriptionName) {
		return errors.New("invalid subscription name")
	}

	// Validate all feature names before processing
	for featureName := range featureToggles {
		if !m.ValidateFeatureName(subscriptionName, featureName) {
			return errors.New("invalid feature name")
		}
	}

	// Check if subscription exists
	userIDStr := string(rune(userID))
	userSubs, exists := m.mockDB.subscriptions[userIDStr]
	if !exists {
		return errors.New("subscription not found")
	}

	if _, exists := userSubs[subscriptionName]; !exists {
		return errors.New("subscription not found")
	}

	// Process each feature toggle
	for featureName, isEnabled := range featureToggles {
		err := m.ToggleFeature(userID, subscriptionName, featureName, isEnabled)
		if err != nil {
			return err
		}
	}

	return nil
}

// Test functions
func TestNewSubscriptionService(t *testing.T) {
	// This test would normally require a real database connection
	// For now, we'll test that the service can be created with a nil database
	// In a real scenario, you'd use a test database
	service := NewSubscriptionService(nil)
	if service == nil {
		t.Error("Expected service to be created, got nil")
	}
}

func TestValidateSubscriptionName(t *testing.T) {
	service := NewMockSubscriptionService()

	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"Valid basic subscription", "basic", true},
		{"Valid premium subscription", "premium", true},
		{"Valid enterprise subscription", "enterprise", true},
		{"Invalid subscription", "invalid", false},
		{"Empty subscription", "", false},
		{"Whitespace only", "   ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.ValidateSubscriptionName(tt.input)
			if result != tt.expected {
				t.Errorf("ValidateSubscriptionName(%s) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestValidateFeatureName(t *testing.T) {
	service := NewMockSubscriptionService()

	tests := []struct {
		name             string
		subscriptionName string
		featureName      string
		expected         bool
	}{
		{"Valid basic feature", "basic", "email_notifications", true},
		{"Valid premium feature", "premium", "sms_notifications", true},
		{"Invalid feature for basic", "basic", "sms_notifications", false},
		{"Invalid subscription", "invalid", "email_notifications", false},
		{"Empty feature name", "basic", "", false},
		{"Whitespace feature name", "basic", "   ", false},
		{"Empty subscription name", "", "email_notifications", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.ValidateFeatureName(tt.subscriptionName, tt.featureName)
			if result != tt.expected {
				t.Errorf("ValidateFeatureName(%s, %s) = %v, want %v", 
					tt.subscriptionName, tt.featureName, result, tt.expected)
			}
		})
	}
}

func TestCreateSubscription(t *testing.T) {
	service := NewMockSubscriptionService()

	tests := []struct {
		name             string
		userID           int
		subscriptionName string
		expectError      bool
		errorContains    string
	}{
		{"Valid basic subscription", 1, "basic", false, ""},
		{"Valid premium subscription", 1, "premium", false, ""},
		{"Valid enterprise subscription", 1, "enterprise", false, ""},
		{"Invalid subscription name", 1, "invalid", true, "invalid subscription name"},
		{"Empty subscription name", 1, "", true, "invalid subscription name"},
		{"Invalid user ID", 0, "basic", true, "invalid user ID"},
		{"Negative user ID", -1, "basic", true, "invalid user ID"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.CreateSubscription(tt.userID, tt.subscriptionName)
			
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

func TestCreateSubscriptionDuplicate(t *testing.T) {
	service := NewMockSubscriptionService()

	// Create a subscription first
	err := service.CreateSubscription(1, "basic")
	if err != nil {
		t.Fatalf("Failed to create initial subscription: %v", err)
	}

	// Try to create the same subscription again
	err = service.CreateSubscription(1, "basic")
	if err == nil {
		t.Error("Expected error when creating duplicate subscription, got nil")
	}
	if !contains(err.Error(), "already exists") {
		t.Errorf("Expected error to contain 'already exists', got '%s'", err.Error())
	}
}

func TestGetUserSubscriptions(t *testing.T) {
	service := NewMockSubscriptionService()

	// Test with no subscriptions
	subscriptions, err := service.GetUserSubscriptions(1)
	if err != nil {
		t.Errorf("Expected no error for empty subscriptions, got %v", err)
	}
	if len(subscriptions) != 0 {
		t.Errorf("Expected 0 subscriptions, got %d", len(subscriptions))
	}

	// Create a subscription
	err = service.CreateSubscription(1, "basic")
	if err != nil {
		t.Fatalf("Failed to create subscription: %v", err)
	}

	// Test with one subscription
	subscriptions, err = service.GetUserSubscriptions(1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(subscriptions) != 1 {
		t.Errorf("Expected 1 subscription, got %d", len(subscriptions))
	}
	if subscriptions[0].Name != "basic" {
		t.Errorf("Expected subscription name 'basic', got '%s'", subscriptions[0].Name)
	}

	// Test with invalid user ID
	_, err = service.GetUserSubscriptions(0)
	if err == nil {
		t.Error("Expected error for invalid user ID, got nil")
	}
}

func TestGetSubscription(t *testing.T) {
	service := NewMockSubscriptionService()

	// Create a subscription
	err := service.CreateSubscription(1, "premium")
	if err != nil {
		t.Fatalf("Failed to create subscription: %v", err)
	}

	// Test getting existing subscription
	subscription, err := service.GetSubscription(1, "premium")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if subscription == nil {
		t.Error("Expected subscription, got nil")
	}
	if subscription.Name != "premium" {
		t.Errorf("Expected subscription name 'premium', got '%s'", subscription.Name)
	}

	// Test getting non-existent subscription
	_, err = service.GetSubscription(1, "basic")
	if err == nil {
		t.Error("Expected error for non-existent subscription, got nil")
	}

	// Test with invalid subscription name
	_, err = service.GetSubscription(1, "invalid")
	if err == nil {
		t.Error("Expected error for invalid subscription name, got nil")
	}

	// Test with invalid user ID
	_, err = service.GetSubscription(0, "premium")
	if err == nil {
		t.Error("Expected error for invalid user ID, got nil")
	}
}

func TestToggleFeature(t *testing.T) {
	service := NewMockSubscriptionService()

	// Create a subscription
	err := service.CreateSubscription(1, "premium")
	if err != nil {
		t.Fatalf("Failed to create subscription: %v", err)
	}

	// Test toggling valid feature
	err = service.ToggleFeature(1, "premium", "email_notifications", true)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test toggling invalid feature
	err = service.ToggleFeature(1, "premium", "invalid_feature", true)
	if err == nil {
		t.Error("Expected error for invalid feature, got nil")
	}

	// Test with invalid subscription
	err = service.ToggleFeature(1, "invalid", "email_notifications", true)
	if err == nil {
		t.Error("Expected error for invalid subscription, got nil")
	}

	// Test with invalid user ID
	err = service.ToggleFeature(0, "premium", "email_notifications", true)
	if err == nil {
		t.Error("Expected error for invalid user ID, got nil")
	}
}

func TestDeleteSubscription(t *testing.T) {
	service := NewMockSubscriptionService()

	// Create a subscription
	err := service.CreateSubscription(1, "basic")
	if err != nil {
		t.Fatalf("Failed to create subscription: %v", err)
	}

	// Verify subscription exists
	subscription, err := service.GetSubscription(1, "basic")
	if err != nil {
		t.Fatalf("Subscription should exist: %v", err)
	}
	if subscription == nil {
		t.Fatal("Expected subscription to exist")
	}

	// Delete the subscription
	err = service.DeleteSubscription(1, "basic")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify subscription is deleted
	_, err = service.GetSubscription(1, "basic")
	if err == nil {
		t.Error("Expected error after deletion, got nil")
	}

	// Test deleting non-existent subscription
	err = service.DeleteSubscription(1, "premium")
	if err == nil {
		t.Error("Expected error for non-existent subscription, got nil")
	}

	// Test with invalid subscription name
	err = service.DeleteSubscription(1, "invalid")
	if err == nil {
		t.Error("Expected error for invalid subscription name, got nil")
	}

	// Test with invalid user ID
	err = service.DeleteSubscription(0, "basic")
	if err == nil {
		t.Error("Expected error for invalid user ID, got nil")
	}
}

func TestGetAvailableSubscriptionTypes(t *testing.T) {
	service := NewMockSubscriptionService()

	types := service.GetAvailableSubscriptionTypes()
	expectedTypes := []string{"basic", "premium", "enterprise"}

	if len(types) != len(expectedTypes) {
		t.Errorf("Expected %d subscription types, got %d", len(expectedTypes), len(types))
	}

	for i, expectedType := range expectedTypes {
		if i >= len(types) || types[i] != expectedType {
			t.Errorf("Expected subscription type '%s' at index %d, got '%s'", expectedType, i, types[i])
		}
	}
}

func TestGetDefaultFeaturesForSubscription(t *testing.T) {
	service := NewMockSubscriptionService()

	tests := []struct {
		name             string
		subscriptionName string
		expectedCount    int
	}{
		{"Basic subscription features", "basic", 2},
		{"Premium subscription features", "premium", 4},
		{"Enterprise subscription features", "enterprise", 6},
		{"Invalid subscription", "invalid", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			features := service.GetDefaultFeaturesForSubscription(tt.subscriptionName)
			if len(features) != tt.expectedCount {
				t.Errorf("GetDefaultFeaturesForSubscription(%s) returned %d features, want %d", 
					tt.subscriptionName, len(features), tt.expectedCount)
			}
		})
	}
}

func TestBatchToggleFeatures(t *testing.T) {
	service := NewMockSubscriptionService()

	// Create a subscription
	err := service.CreateSubscription(1, "premium")
	if err != nil {
		t.Fatalf("Failed to create subscription: %v", err)
	}

	// Test batch toggle with valid features
	featureToggles := map[string]bool{
		"email_notifications": true,
		"sms_notifications":   false,
		"priority_support":    true,
	}

	err = service.BatchToggleFeatures(1, "premium", featureToggles)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test with invalid feature
	invalidToggles := map[string]bool{
		"invalid_feature": true,
	}

	err = service.BatchToggleFeatures(1, "premium", invalidToggles)
	if err == nil {
		t.Error("Expected error for invalid feature, got nil")
	}

	// Test with invalid subscription
	err = service.BatchToggleFeatures(1, "invalid", featureToggles)
	if err == nil {
		t.Error("Expected error for invalid subscription, got nil")
	}

	// Test with invalid user ID
	err = service.BatchToggleFeatures(0, "premium", featureToggles)
	if err == nil {
		t.Error("Expected error for invalid user ID, got nil")
	}
}

func TestServiceWithDatabaseError(t *testing.T) {
	service := NewMockSubscriptionService()
	service.mockDB.SetError(true, "database connection failed")

	// Test that database errors are properly handled
	_, err := service.GetUserSubscriptions(1)
	if err == nil {
		t.Error("Expected database error, got nil")
	}
	if !contains(err.Error(), "database connection failed") {
		t.Errorf("Expected error to contain 'database connection failed', got '%s'", err.Error())
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || 
		(len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || 
		func() bool {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
			return false
		}())))
}