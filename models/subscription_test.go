package models

import (
	"testing"
	"time"
)

func TestValidateSubscriptionName(t *testing.T) {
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateSubscriptionName(tt.input)
			if result != tt.expected {
				t.Errorf("ValidateSubscriptionName(%s) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestValidateFeatureName(t *testing.T) {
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateFeatureName(tt.subscriptionName, tt.featureName)
			if result != tt.expected {
				t.Errorf("ValidateFeatureName(%s, %s) = %v, want %v", 
					tt.subscriptionName, tt.featureName, result, tt.expected)
			}
		})
	}
}

func TestGetDefaultFeaturesForSubscription(t *testing.T) {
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
			features := GetDefaultFeaturesForSubscription(tt.subscriptionName)
			if len(features) != tt.expectedCount {
				t.Errorf("GetDefaultFeaturesForSubscription(%s) returned %d features, want %d", 
					tt.subscriptionName, len(features), tt.expectedCount)
			}
		})
	}
}

func TestSubscriptionFeatureStruct(t *testing.T) {
	now := time.Now()
	feature := SubscriptionFeature{
		ID:               1,
		UserID:           123,
		SubscriptionName: "premium",
		FeatureName:      "email_notifications",
		IsEnabled:        true,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if feature.ID != 1 {
		t.Errorf("Expected ID to be 1, got %d", feature.ID)
	}
	if feature.UserID != 123 {
		t.Errorf("Expected UserID to be 123, got %d", feature.UserID)
	}
	if feature.SubscriptionName != "premium" {
		t.Errorf("Expected SubscriptionName to be 'premium', got %s", feature.SubscriptionName)
	}
	if feature.FeatureName != "email_notifications" {
		t.Errorf("Expected FeatureName to be 'email_notifications', got %s", feature.FeatureName)
	}
	if !feature.IsEnabled {
		t.Errorf("Expected IsEnabled to be true, got %v", feature.IsEnabled)
	}
}

func TestSubscriptionSummaryStruct(t *testing.T) {
	now := time.Now()
	features := []SubscriptionFeature{
		{
			ID:               1,
			UserID:           123,
			SubscriptionName: "premium",
			FeatureName:      "email_notifications",
			IsEnabled:        true,
			CreatedAt:        now,
			UpdatedAt:        now,
		},
		{
			ID:               2,
			UserID:           123,
			SubscriptionName: "premium",
			FeatureName:      "sms_notifications",
			IsEnabled:        false,
			CreatedAt:        now,
			UpdatedAt:        now,
		},
	}

	summary := SubscriptionSummary{
		Name:          "premium",
		Features:      features,
		EnabledCount:  1,
		TotalFeatures: 2,
		LastUpdated:   now,
	}

	if summary.Name != "premium" {
		t.Errorf("Expected Name to be 'premium', got %s", summary.Name)
	}
	if len(summary.Features) != 2 {
		t.Errorf("Expected 2 features, got %d", len(summary.Features))
	}
	if summary.EnabledCount != 1 {
		t.Errorf("Expected EnabledCount to be 1, got %d", summary.EnabledCount)
	}
	if summary.TotalFeatures != 2 {
		t.Errorf("Expected TotalFeatures to be 2, got %d", summary.TotalFeatures)
	}
}