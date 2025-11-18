package models

import (
	"time"
)

// PersonalSubscription represents a user's personal subscription (Netflix, Spotify, etc.)
type PersonalSubscription struct {
	ID              int        `json:"id" db:"id"`
	UserEmail       string     `json:"user_email" db:"user_email"`
	SubscriptionName string    `json:"subscription_name" db:"subscription_name"`
	Provider        string     `json:"provider" db:"provider"`
	MonthlyCost     float64    `json:"monthly_cost" db:"monthly_cost"`
	BillingCycle    string     `json:"billing_cycle" db:"billing_cycle"`
	NextBillingDate *time.Time `json:"next_billing_date" db:"next_billing_date"`
	Status          string     `json:"status" db:"status"`
	Description     string     `json:"description" db:"description"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}

// SubscriptionStats represents statistics about user's subscriptions
type SubscriptionStats struct {
	TotalSubscriptions  int                    `json:"total_subscriptions"`
	ActiveSubscriptions int                    `json:"active_subscriptions"`
	TotalMonthlyCost    float64                `json:"total_monthly_cost"`
	UpcomingBills       []PersonalSubscription `json:"upcoming_bills"`
}

// CreateSubscriptionRequest represents the request payload for creating a new personal subscription
type CreateSubscriptionRequest struct {
	SubscriptionName string  `json:"subscription_name" binding:"required"`
	Provider         string  `json:"provider" binding:"required"`
	MonthlyCost      float64 `json:"monthly_cost" binding:"required,min=0"`
	BillingCycle     string  `json:"billing_cycle"`
	NextBillingDate  *string `json:"next_billing_date"`
	Description      string  `json:"description"`
}

// UpdateSubscriptionRequest represents the request payload for updating a personal subscription
type UpdateSubscriptionRequest struct {
	SubscriptionName string   `json:"subscription_name"`
	Provider         string   `json:"provider"`
	MonthlyCost      *float64 `json:"monthly_cost" binding:"omitempty,min=0"`
	BillingCycle     string   `json:"billing_cycle"`
	NextBillingDate  *string  `json:"next_billing_date"`
	Status           string   `json:"status"`
	Description      string   `json:"description"`
}

// SubscriptionFeature represents a single feature toggle for a user's subscription (legacy)
type SubscriptionFeature struct {
	ID               int       `json:"id" db:"id"`
	UserID           int       `json:"user_id" db:"user_id"`
	SubscriptionName string    `json:"subscription_name" db:"subscription_name"`
	FeatureName      string    `json:"feature_name" db:"feature_name"`
	IsEnabled        bool      `json:"is_enabled" db:"is_enabled"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// SubscriptionSummary represents a complete subscription with all its features
type SubscriptionSummary struct {
	Name          string                `json:"name"`
	Features      []SubscriptionFeature `json:"features"`
	EnabledCount  int                   `json:"enabled_count"`
	TotalFeatures int                   `json:"total_features"`
	LastUpdated   time.Time             `json:"last_updated"`
}

// ToggleFeatureRequest represents the request payload for toggling a feature (legacy)
type ToggleFeatureRequest struct {
	IsEnabled bool `json:"is_enabled"`
}

// GeminiRequest represents a request to the Gemini AI chatbot
type GeminiRequest struct {
	Message string `json:"message" binding:"required"`
	UserID  int    `json:"user_id"`
	Context string `json:"context,omitempty"`
}

// GeminiResponse represents a response from the Gemini AI chatbot
type GeminiResponse struct {
	Response string   `json:"response"`
	Actions  []string `json:"actions,omitempty"`
	Success  bool     `json:"success"`
}

// CommonProviders defines common subscription service providers
var CommonProviders = []string{
	"Netflix", "Spotify", "Amazon Prime", "Disney+", "Hulu", "HBO Max",
	"YouTube Premium", "Apple Music", "ChatGPT Pro", "GitHub Pro",
	"Adobe Creative Cloud", "Microsoft 365", "Google Workspace",
	"Dropbox", "Zoom Pro", "Slack", "Notion", "Figma",
	"Paramount+", "Apple TV+", "Peacock", "Discovery+",
	"Canva Pro", "Grammarly Premium", "LastPass", "1Password",
}

// BillingCycles defines valid billing cycle options
var BillingCycles = []string{
	"monthly", "quarterly", "semi-annually", "annually",
}

// SubscriptionStatuses defines valid subscription status options
var SubscriptionStatuses = []string{
	"active", "paused", "cancelled", "expired",
}

// DefaultFeatures defines the default feature sets for different subscription types (legacy)
var DefaultFeatures = map[string][]string{
	"basic": {
		"email_notifications",
		"basic_support",
	},
	"premium": {
		"email_notifications",
		"sms_notifications",
		"priority_support",
		"advanced_analytics",
	},
	"enterprise": {
		"email_notifications",
		"sms_notifications",
		"priority_support",
		"advanced_analytics",
		"custom_integrations",
		"dedicated_manager",
	},
}

// ValidateProvider checks if a provider is in the common providers list
func ValidateProvider(provider string) bool {
	for _, p := range CommonProviders {
		if p == provider {
			return true
		}
	}
	return false
}

// ValidateBillingCycle checks if a billing cycle is valid
func ValidateBillingCycle(cycle string) bool {
	for _, c := range BillingCycles {
		if c == cycle {
			return true
		}
	}
	return false
}

// ValidateSubscriptionStatus checks if a subscription status is valid
func ValidateSubscriptionStatus(status string) bool {
	for _, s := range SubscriptionStatuses {
		if s == status {
			return true
		}
	}
	return false
}

// ValidateSubscriptionName checks if a subscription name is valid (legacy)
func ValidateSubscriptionName(name string) bool {
	_, exists := DefaultFeatures[name]
	return exists
}

// ValidateFeatureName checks if a feature name is valid for a given subscription (legacy)
func ValidateFeatureName(subscriptionName, featureName string) bool {
	features, exists := DefaultFeatures[subscriptionName]
	if !exists {
		return false
	}
	
	for _, feature := range features {
		if feature == featureName {
			return true
		}
	}
	return false
}

// GetDefaultFeaturesForSubscription returns the default features for a subscription type (legacy)
func GetDefaultFeaturesForSubscription(subscriptionName string) []string {
	features, exists := DefaultFeatures[subscriptionName]
	if !exists {
		return []string{}
	}
	return features
}