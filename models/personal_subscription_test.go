package models

import (
	"testing"
	"time"
)

func TestValidateProvider(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		expected bool
	}{
		{"Valid provider Netflix", "Netflix", true},
		{"Valid provider Spotify", "Spotify", true},
		{"Valid provider ChatGPT Pro", "ChatGPT Pro", true},
		{"Invalid provider", "InvalidProvider", false},
		{"Empty provider", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateProvider(tt.provider)
			if result != tt.expected {
				t.Errorf("ValidateProvider(%s) = %v, want %v", tt.provider, result, tt.expected)
			}
		})
	}
}

func TestValidateBillingCycle(t *testing.T) {
	tests := []struct {
		name         string
		billingCycle string
		expected     bool
	}{
		{"Valid monthly cycle", "monthly", true},
		{"Valid quarterly cycle", "quarterly", true},
		{"Valid annually cycle", "annually", true},
		{"Invalid cycle", "weekly", false},
		{"Empty cycle", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateBillingCycle(tt.billingCycle)
			if result != tt.expected {
				t.Errorf("ValidateBillingCycle(%s) = %v, want %v", tt.billingCycle, result, tt.expected)
			}
		})
	}
}

func TestValidateSubscriptionStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   string
		expected bool
	}{
		{"Valid active status", "active", true},
		{"Valid paused status", "paused", true},
		{"Valid cancelled status", "cancelled", true},
		{"Valid expired status", "expired", true},
		{"Invalid status", "invalid", false},
		{"Empty status", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateSubscriptionStatus(tt.status)
			if result != tt.expected {
				t.Errorf("ValidateSubscriptionStatus(%s) = %v, want %v", tt.status, result, tt.expected)
			}
		})
	}
}

func TestPersonalSubscriptionStruct(t *testing.T) {
	now := time.Now()
	nextBilling := time.Date(2024, 2, 15, 0, 0, 0, 0, time.UTC)
	
	subscription := PersonalSubscription{
		ID:               1,
		UserEmail:        "test@example.com",
		SubscriptionName: "Netflix Premium",
		Provider:         "Netflix",
		MonthlyCost:      15.99,
		BillingCycle:     "monthly",
		NextBillingDate:  &nextBilling,
		Status:           "active",
		Description:      "4K streaming plan",
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if subscription.ID != 1 {
		t.Errorf("Expected ID to be 1, got %d", subscription.ID)
	}
	if subscription.UserEmail != "test@example.com" {
		t.Errorf("Expected UserEmail to be 'test@example.com', got %s", subscription.UserEmail)
	}
	if subscription.SubscriptionName != "Netflix Premium" {
		t.Errorf("Expected SubscriptionName to be 'Netflix Premium', got %s", subscription.SubscriptionName)
	}
	if subscription.Provider != "Netflix" {
		t.Errorf("Expected Provider to be 'Netflix', got %s", subscription.Provider)
	}
	if subscription.MonthlyCost != 15.99 {
		t.Errorf("Expected MonthlyCost to be 15.99, got %f", subscription.MonthlyCost)
	}
	if subscription.BillingCycle != "monthly" {
		t.Errorf("Expected BillingCycle to be 'monthly', got %s", subscription.BillingCycle)
	}
	if subscription.Status != "active" {
		t.Errorf("Expected Status to be 'active', got %s", subscription.Status)
	}
}

func TestSubscriptionStatsStruct(t *testing.T) {
	now := time.Now()
	nextBilling := time.Date(2024, 2, 15, 0, 0, 0, 0, time.UTC)
	
	upcomingBill := PersonalSubscription{
		ID:               1,
		UserEmail:        "test@example.com",
		SubscriptionName: "Netflix Premium",
		Provider:         "Netflix",
		MonthlyCost:      15.99,
		BillingCycle:     "monthly",
		NextBillingDate:  &nextBilling,
		Status:           "active",
		Description:      "4K streaming plan",
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	stats := SubscriptionStats{
		TotalSubscriptions:  5,
		ActiveSubscriptions: 4,
		TotalMonthlyCost:    67.95,
		UpcomingBills:       []PersonalSubscription{upcomingBill},
	}

	if stats.TotalSubscriptions != 5 {
		t.Errorf("Expected TotalSubscriptions to be 5, got %d", stats.TotalSubscriptions)
	}
	if stats.ActiveSubscriptions != 4 {
		t.Errorf("Expected ActiveSubscriptions to be 4, got %d", stats.ActiveSubscriptions)
	}
	if stats.TotalMonthlyCost != 67.95 {
		t.Errorf("Expected TotalMonthlyCost to be 67.95, got %f", stats.TotalMonthlyCost)
	}
	if len(stats.UpcomingBills) != 1 {
		t.Errorf("Expected 1 upcoming bill, got %d", len(stats.UpcomingBills))
	}
}

func TestCreateSubscriptionRequestStruct(t *testing.T) {
	nextBilling := "2024-02-15"
	
	request := CreateSubscriptionRequest{
		SubscriptionName: "Netflix Premium",
		Provider:         "Netflix",
		MonthlyCost:      15.99,
		BillingCycle:     "monthly",
		NextBillingDate:  &nextBilling,
		Description:      "4K streaming plan",
	}

	if request.SubscriptionName != "Netflix Premium" {
		t.Errorf("Expected SubscriptionName to be 'Netflix Premium', got %s", request.SubscriptionName)
	}
	if request.Provider != "Netflix" {
		t.Errorf("Expected Provider to be 'Netflix', got %s", request.Provider)
	}
	if request.MonthlyCost != 15.99 {
		t.Errorf("Expected MonthlyCost to be 15.99, got %f", request.MonthlyCost)
	}
	if request.BillingCycle != "monthly" {
		t.Errorf("Expected BillingCycle to be 'monthly', got %s", request.BillingCycle)
	}
}

func TestUpdateSubscriptionRequestStruct(t *testing.T) {
	cost := 19.99
	nextBilling := "2024-02-15"
	
	request := UpdateSubscriptionRequest{
		SubscriptionName: "Netflix Premium Plus",
		Provider:         "Netflix",
		MonthlyCost:      &cost,
		BillingCycle:     "monthly",
		NextBillingDate:  &nextBilling,
		Status:           "active",
		Description:      "4K streaming with extra screens",
	}

	if request.SubscriptionName != "Netflix Premium Plus" {
		t.Errorf("Expected SubscriptionName to be 'Netflix Premium Plus', got %s", request.SubscriptionName)
	}
	if request.Provider != "Netflix" {
		t.Errorf("Expected Provider to be 'Netflix', got %s", request.Provider)
	}
	if *request.MonthlyCost != 19.99 {
		t.Errorf("Expected MonthlyCost to be 19.99, got %f", *request.MonthlyCost)
	}
	if request.Status != "active" {
		t.Errorf("Expected Status to be 'active', got %s", request.Status)
	}
}

func TestCommonProvidersContainsExpectedServices(t *testing.T) {
	expectedProviders := []string{"Netflix", "Spotify", "ChatGPT Pro", "GitHub Pro", "Adobe Creative Cloud"}
	
	for _, expected := range expectedProviders {
		found := false
		for _, provider := range CommonProviders {
			if provider == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected provider '%s' not found in CommonProviders", expected)
		}
	}
}

func TestBillingCyclesContainsExpectedValues(t *testing.T) {
	expectedCycles := []string{"monthly", "quarterly", "semi-annually", "annually"}
	
	if len(BillingCycles) != len(expectedCycles) {
		t.Errorf("Expected %d billing cycles, got %d", len(expectedCycles), len(BillingCycles))
	}
	
	for _, expected := range expectedCycles {
		found := false
		for _, cycle := range BillingCycles {
			if cycle == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected billing cycle '%s' not found in BillingCycles", expected)
		}
	}
}

func TestSubscriptionStatusesContainsExpectedValues(t *testing.T) {
	expectedStatuses := []string{"active", "paused", "cancelled", "expired"}
	
	if len(SubscriptionStatuses) != len(expectedStatuses) {
		t.Errorf("Expected %d subscription statuses, got %d", len(expectedStatuses), len(SubscriptionStatuses))
	}
	
	for _, expected := range expectedStatuses {
		found := false
		for _, status := range SubscriptionStatuses {
			if status == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected subscription status '%s' not found in SubscriptionStatuses", expected)
		}
	}
}