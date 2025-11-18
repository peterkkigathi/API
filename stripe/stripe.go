package stripe

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nipunapamuditha/contextalarm/logging"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/checkout/session"
	"github.com/stripe/stripe-go/v76/customer"
	"github.com/stripe/stripe-go/v76/paymentintent"

	"github.com/stripe/stripe-go/v76/subscription"
	"github.com/stripe/stripe-go/v76/webhook"
)

type StripeService struct {
	DB *sql.DB
}

type CreateCheckoutSessionRequest struct {
	SuccessURL string `json:"success_url"`
	CancelURL  string `json:"cancel_url"`
}

type CreateCheckoutSessionResponse struct {
	SessionID string `json:"session_id"`
	URL       string `json:"url"`
}

type SubscriptionStatus struct {
	Active     bool   `json:"active"`
	Status     string `json:"status"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	CancelAt   string `json:"cancel_at,omitempty"`
	CustomerID string `json:"customer_id"`
}

type PaymentIntentResponse struct {
	ClientSecret string `json:"client_secret"`
	Amount       int64  `json:"amount"`
	Currency     string `json:"currency"`
}

type PricingResponse struct {
	Price struct {
		UnitAmount int64  `json:"unit_amount"`
		Currency   string `json:"currency"`
		Recurring  struct {
			Interval string `json:"interval"`
		} `json:"recurring"`
		Product struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"product"`
	} `json:"price"`
}

func NewStripeService(db *sql.DB) *StripeService {
	// Initialize Stripe with your secret key
	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")
	if stripe.Key == "" {
		logging.LogError("stripe", "missing_secret_key", fmt.Errorf("STRIPE_SECRET_KEY not set"), map[string]interface{}{
			"env_var": "STRIPE_SECRET_KEY",
		})
		log.Printf("WARNING: STRIPE_SECRET_KEY environment variable is not set")
	} else {
		logging.LogInfo("stripe", "Stripe service initialized successfully", map[string]interface{}{
			"key_length": len(stripe.Key),
		})
	}
	return &StripeService{DB: db}
}

// CreateCheckovvutSession creates a Stripe checkout session for pro plan subscription
func (s *StripeService) CreateCheckoutSession(c *gin.Context, userEmail string, req CreateCheckoutSessionRequest) (*CreateCheckoutSessionResponse, error) {
	logging.LogInfo("stripe", "Creating checkout session", map[string]interface{}{
		"user_email":  userEmail,
		"success_url": req.SuccessURL,
		"cancel_url":  req.CancelURL,
	})

	// Get or create Stripe customer
	customerID, err := s.getOrCreateCustomer(userEmail)
	if err != nil {
		logging.LogError("stripe", "get_or_create_customer_failed", err, map[string]interface{}{
			"user_email": userEmail,
		})
		return nil, fmt.Errorf("failed to get/create customer: %v", err)
	}

	logging.LogInfo("stripe", "Customer ID retrieved", map[string]interface{}{
		"user_email":  userEmail,
		"customer_id": customerID,
	})

	// Get price ID from environment (you'll need to create this in Stripe dashboard)
	priceID := os.Getenv("STRIPE_PRO_PLAN_PRICE_ID")
	if priceID == "" {
		logging.LogError("stripe", "missing_price_id", fmt.Errorf("STRIPE_PRO_PLAN_PRICE_ID not configured"), map[string]interface{}{
			"user_email": userEmail,
		})
		return nil, fmt.Errorf("STRIPE_PRO_PLAN_PRICE_ID not configured")
	}

	logging.LogInfo("stripe", "Price ID retrieved", map[string]interface{}{
		"user_email": userEmail,
		"price_id":   priceID,
	})

	// Create checkout session
	params := &stripe.CheckoutSessionParams{
		Customer: stripe.String(customerID),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		SuccessURL: stripe.String(req.SuccessURL),
		CancelURL:  stripe.String(req.CancelURL),
		Metadata: map[string]string{
			"user_email": userEmail,
		},
	}

	logging.LogInfo("stripe", "Calling Stripe API to create session", map[string]interface{}{
		"user_email":  userEmail,
		"customer_id": customerID,
		"price_id":    priceID,
	})

	checkoutSession, err := session.New(params)
	if err != nil {
		logging.LogError("stripe", "stripe_api_create_session_failed", err, map[string]interface{}{
			"user_email":  userEmail,
			"customer_id": customerID,
			"price_id":    priceID,
		})

		// If the error is "No such customer", try to create a new customer
		if strings.Contains(err.Error(), "No such customer") {
			logging.LogInfo("stripe", "Customer not found, clearing and creating new customer", map[string]interface{}{
				"user_email":  userEmail,
				"customer_id": customerID,
			})

			// Clear the invalid customer ID from database
			_, updateErr := s.DB.Exec("UPDATE users SET stripe_customer_id = NULL WHERE email = ?", userEmail)
			if updateErr != nil {
				logging.LogError("stripe", "failed_to_clear_customer_id", updateErr, map[string]interface{}{
					"user_email": userEmail,
				})
				return nil, fmt.Errorf("failed to clear invalid customer ID: %v", updateErr)
			}

			// Recursively call getOrCreateCustomer to create a new customer
			newCustomerID, newErr := s.getOrCreateCustomer(userEmail)
			if newErr != nil {
				return nil, fmt.Errorf("failed to create new customer: %v", newErr)
			}

			// Try creating the session again with the new customer
			params.Customer = stripe.String(newCustomerID)
			checkoutSession, err = session.New(params)
			if err != nil {
				logging.LogError("stripe", "stripe_api_create_session_failed_retry", err, map[string]interface{}{
					"user_email":      userEmail,
					"new_customer_id": newCustomerID,
					"price_id":        priceID,
				})
				return nil, fmt.Errorf("failed to create checkout session with new customer: %v", err)
			}

			logging.LogInfo("stripe", "Checkout session created successfully with new customer", map[string]interface{}{
				"user_email":      userEmail,
				"new_customer_id": newCustomerID,
				"session_id":      checkoutSession.ID,
				"session_url":     checkoutSession.URL,
			})
		} else {
			return nil, fmt.Errorf("failed to create checkout session: %v", err)
		}
	}

	logging.LogInfo("stripe", "Checkout session created successfully", map[string]interface{}{
		"user_email":  userEmail,
		"session_id":  checkoutSession.ID,
		"session_url": checkoutSession.URL,
	})

	return &CreateCheckoutSessionResponse{
		SessionID: checkoutSession.ID,
		URL:       checkoutSession.URL,
	}, nil
}

// CreatePaymentIntent creates a payment intent for one-time payments
func (s *StripeService) CreatePaymentIntent(c *gin.Context, userEmail string, amount int64) (*PaymentIntentResponse, error) {
	// Get or create Stripe customer
	customerID, err := s.getOrCreateCustomer(userEmail)
	if err != nil {
		return nil, fmt.Errorf("failed to get/create customer: %v", err)
	}

	// Create payment intent
	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(amount),
		Currency: stripe.String("usd"),
		Customer: stripe.String(customerID),
		Metadata: map[string]string{
			"user_email": userEmail,
		},
	}

	intent, err := paymentintent.New(params)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment intent: %v", err)
	}

	return &PaymentIntentResponse{
		ClientSecret: intent.ClientSecret,
		Amount:       intent.Amount,
		Currency:     string(intent.Currency),
	}, nil
}

// GetPricing retrieves pricing information for the pro plan
func (s *StripeService) GetPricing() (*PricingResponse, error) {
	logging.LogInfo("stripe", "Getting pricing information", nil)

	// Get price ID from environment
	priceID := os.Getenv("STRIPE_PRO_PLAN_PRICE_ID")
	if priceID == "" {
		logging.LogError("stripe", "missing_price_id", fmt.Errorf("STRIPE_PRO_PLAN_PRICE_ID not configured"), nil)
		return nil, fmt.Errorf("STRIPE_PRO_PLAN_PRICE_ID not configured")
	}

	// Get Stripe secret key
	stripeKey := os.Getenv("STRIPE_SECRET_KEY")
	if stripeKey == "" {
		logging.LogError("stripe", "missing_stripe_key", fmt.Errorf("STRIPE_SECRET_KEY not configured"), nil)
		return nil, fmt.Errorf("STRIPE_SECRET_KEY not configured")
	}

	// Make direct HTTP request to Stripe API to get price information
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", fmt.Sprintf("https://api.stripe.com/v1/prices/%s", priceID), nil)
	if err != nil {
		logging.LogError("stripe", "failed_to_create_request", err, map[string]interface{}{
			"price_id": priceID,
		})
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+stripeKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		logging.LogError("stripe", "failed_to_fetch_price", err, map[string]interface{}{
			"price_id": priceID,
		})
		return nil, fmt.Errorf("failed to fetch price from Stripe: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		logging.LogError("stripe", "stripe_api_error", fmt.Errorf("stripe API returned %d: %s", resp.StatusCode, string(body)), map[string]interface{}{
			"price_id":      priceID,
			"status_code":   resp.StatusCode,
			"response_body": string(body),
		})
		return nil, fmt.Errorf("stripe API returned %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logging.LogError("stripe", "failed_to_read_response", err, map[string]interface{}{
			"price_id": priceID,
		})
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	// Parse the Stripe price response
	var stripePrice struct {
		ID         string `json:"id"`
		Active     bool   `json:"active"`
		Currency   string `json:"currency"`
		UnitAmount int64  `json:"unit_amount"`
		Recurring  struct {
			Interval string `json:"interval"`
		} `json:"recurring"`
		Product string `json:"product"` // This is the product ID, not an object
	}

	if err := json.Unmarshal(body, &stripePrice); err != nil {
		logging.LogError("stripe", "failed_to_parse_price_response", err, map[string]interface{}{
			"price_id": priceID,
			"response": string(body),
		})
		return nil, fmt.Errorf("failed to parse price response: %v", err)
	}

	// Now fetch the product details
	productReq, err := http.NewRequest("GET", fmt.Sprintf("https://api.stripe.com/v1/products/%s", stripePrice.Product), nil)
	if err != nil {
		logging.LogError("stripe", "failed_to_create_product_request", err, map[string]interface{}{
			"product_id": stripePrice.Product,
		})
		// Use default product info if we can't fetch it
		response := &PricingResponse{}
		response.Price.UnitAmount = stripePrice.UnitAmount
		response.Price.Currency = stripePrice.Currency
		response.Price.Recurring.Interval = stripePrice.Recurring.Interval
		response.Price.Product.Name = "Context Alarm Pro Plan"
		response.Price.Product.Description = "Extended alarm duration, more concurrent alarms, and AI-powered features"
		return response, nil
	}

	productReq.Header.Set("Authorization", "Bearer "+stripeKey)
	productReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	productResp, err := client.Do(productReq)
	if err != nil {
		logging.LogError("stripe", "failed_to_fetch_product", err, map[string]interface{}{
			"product_id": stripePrice.Product,
		})
		// Use default product info if we can't fetch it
		response := &PricingResponse{}
		response.Price.UnitAmount = stripePrice.UnitAmount
		response.Price.Currency = stripePrice.Currency
		response.Price.Recurring.Interval = stripePrice.Recurring.Interval
		response.Price.Product.Name = "Context Alarm Pro Plan"
		response.Price.Product.Description = "Extended alarm duration, more concurrent alarms, and AI-powered features"
		return response, nil
	}
	defer productResp.Body.Close()

	var stripeProduct struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if productResp.StatusCode == http.StatusOK {
		productBody, err := io.ReadAll(productResp.Body)
		if err == nil {
			json.Unmarshal(productBody, &stripeProduct)
		}
	}

	logging.LogInfo("stripe", "Pricing information retrieved successfully", map[string]interface{}{
		"price_id":     priceID,
		"unit_amount":  stripePrice.UnitAmount,
		"currency":     stripePrice.Currency,
		"interval":     stripePrice.Recurring.Interval,
		"product_name": stripeProduct.Name,
	})

	// Build the response
	response := &PricingResponse{}
	response.Price.UnitAmount = stripePrice.UnitAmount
	response.Price.Currency = stripePrice.Currency
	response.Price.Recurring.Interval = stripePrice.Recurring.Interval

	// Use product info if available, otherwise use defaults
	if stripeProduct.Name != "" {
		response.Price.Product.Name = stripeProduct.Name
		response.Price.Product.Description = stripeProduct.Description
	} else {
		response.Price.Product.Name = "Context Alarm Pro Plan"
		response.Price.Product.Description = "Extended alarm duration, more concurrent alarms, and AI-powered features"
	}

	return response, nil
}

// HandleWebhook processes Stripe webhooks
func (s *StripeService) HandleWebhook(c *gin.Context) error {
	body, err := c.GetRawData()
	if err != nil {
		logging.LogError("stripe", "webhook_body_read_failed", err, map[string]interface{}{
			"path": c.Request.URL.Path,
		})
		return fmt.Errorf("failed to read request body: %v", err)
	}

	// Get webhook secret from environment
	webhookSecret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	if webhookSecret == "" {
		logging.LogError("stripe", "webhook_secret_missing", fmt.Errorf("STRIPE_WEBHOOK_SECRET not configured"), nil)
		return fmt.Errorf("STRIPE_WEBHOOK_SECRET not configured")
	}

	// Verify webhook signature with API version mismatch handling
	event, err := webhook.ConstructEventWithOptions(body, c.GetHeader("Stripe-Signature"), webhookSecret, webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})
	if err != nil {
		logging.LogError("stripe", "webhook_signature_verification_failed", err, map[string]interface{}{
			"path": c.Request.URL.Path,
		})
		return fmt.Errorf("failed to verify webhook signature: %v", err)
	}

	logging.LogInfo("stripe", "Webhook event received", map[string]interface{}{
		"event_type": event.Type,
		"event_id":   event.ID,
	})

	// Handle different event types
	switch event.Type {
	case "checkout.session.completed":
		return s.handleCheckoutSessionCompleted(event.Data.Object)
	case "customer.subscription.created":
		return s.handleSubscriptionCreated(event.Data.Object)
	case "customer.subscription.updated":
		return s.handleSubscriptionUpdated(event.Data.Object)
	case "customer.subscription.deleted":
		return s.handleSubscriptionDeleted(event.Data.Object)
	case "customer.subscription.resumed":
		return s.handleSubscriptionResumed(event.Data.Object)
	case "invoice.payment_succeeded":
		return s.handleInvoicePaymentSucceeded(event.Data.Object)
	case "invoice.payment_failed":
		return s.handleInvoicePaymentFailed(event.Data.Object)
	default:
		logging.LogInfo("stripe", "Unhandled webhook event type", map[string]interface{}{
			"event_type": event.Type,
		})
		return nil
	}
}

// GetSubscriptionStatus gets the current subscription status for a user
func (s *StripeService) GetSubscriptionStatus(userEmail string) (*SubscriptionStatus, error) {
	logging.LogInfo("stripe", "Checking subscription status", map[string]interface{}{
		"user_email": userEmail,
	})

	// Get customer ID from database
	var customerID sql.NullString
	err := s.DB.QueryRow("SELECT stripe_customer_id FROM users WHERE email = ?", userEmail).Scan(&customerID)
	if err != nil {
		if err == sql.ErrNoRows {
			logging.LogInfo("stripe", "User not found in database", map[string]interface{}{
				"user_email": userEmail,
			})
			// Return inactive status for user not found
			return &SubscriptionStatus{
				Active:     false,
				Status:     "inactive",
				StartDate:  "",
				EndDate:    "",
				CancelAt:   "",
				CustomerID: "",
			}, nil
		}
		logging.LogError("stripe", "database_query_error", err, map[string]interface{}{
			"user_email": userEmail,
			"query":      "SELECT stripe_customer_id FROM users WHERE email = ?",
		})
		return nil, fmt.Errorf("failed to get customer ID: %v", err)
	}

	if !customerID.Valid || customerID.String == "" {
		logging.LogInfo("stripe", "No Stripe customer ID found", map[string]interface{}{
			"user_email": userEmail,
		})
		// Return inactive status for no customer ID
		return &SubscriptionStatus{
			Active:     false,
			Status:     "inactive",
			StartDate:  "",
			EndDate:    "",
			CancelAt:   "",
			CustomerID: "",
		}, nil
	}

	logging.LogInfo("stripe", "Found customer ID", map[string]interface{}{
		"user_email":  userEmail,
		"customer_id": customerID.String,
	})

	// Get all subscriptions from Stripe (not just active ones)
	params := &stripe.SubscriptionListParams{
		Customer: stripe.String(customerID.String),
		Status:   stripe.String("all"), // Get all statuses to handle cancelled subscriptions
	}

	iter := subscription.List(params)
	if iter.Err() != nil {
		logging.LogError("stripe", "stripe_api_error", iter.Err(), map[string]interface{}{
			"user_email":  userEmail,
			"customer_id": customerID,
			"operation":   "subscription.List",
		})
		return nil, fmt.Errorf("failed to list subscriptions: %v", iter.Err())
	}

	// Find the most recent subscription
	var latestSub *stripe.Subscription
	for iter.Next() {
		sub := iter.Subscription()
		if latestSub == nil || sub.Created > latestSub.Created {
			latestSub = sub
		}
	}

	if latestSub == nil {
		logging.LogInfo("stripe", "No subscription found", map[string]interface{}{
			"user_email":  userEmail,
			"customer_id": customerID.String,
		})
		// Return inactive status for no subscription
		return &SubscriptionStatus{
			Active:     false,
			Status:     "inactive",
			StartDate:  "",
			EndDate:    "",
			CancelAt:   "",
			CustomerID: customerID.String,
		}, nil
	}

	logging.LogInfo("stripe", "Found subscription", map[string]interface{}{
		"user_email":           userEmail,
		"customer_id":          customerID.String,
		"subscription_id":      latestSub.ID,
		"subscription_status":  latestSub.Status,
		"cancel_at_period_end": latestSub.CancelAtPeriodEnd,
	})

	// Determine if subscription is active based on status and cancel_at_period_end
	isActive := latestSub.Status == "active" && !latestSub.CancelAtPeriodEnd

	// Format dates
	startDate := ""
	if latestSub.StartDate > 0 {
		startDate = time.Unix(latestSub.StartDate, 0).Format(time.RFC3339)
	}

	endDate := ""
	if latestSub.CurrentPeriodEnd > 0 {
		endDate = time.Unix(latestSub.CurrentPeriodEnd, 0).Format(time.RFC3339)
	}

	cancelAt := ""
	if latestSub.CancelAt > 0 {
		cancelAt = time.Unix(latestSub.CancelAt, 0).Format(time.RFC3339)
	}

	// Handle special case: cancelled but still active (grace period)
	if latestSub.Status == "active" && latestSub.CancelAtPeriodEnd {
		logging.LogInfo("stripe", "Subscription cancelled but still active (grace period)", map[string]interface{}{
			"user_email":         userEmail,
			"subscription_id":    latestSub.ID,
			"current_period_end": time.Unix(latestSub.CurrentPeriodEnd, 0),
		})
	}

	return &SubscriptionStatus{
		Active:     isActive,
		Status:     string(latestSub.Status),
		StartDate:  startDate,
		EndDate:    endDate,
		CancelAt:   cancelAt,
		CustomerID: customerID.String,
	}, nil
}

// CancelSubscription cancels a user's subscription
func (s *StripeService) CancelSubscription(userEmail string) (*SubscriptionStatus, error) {
	// Get customer ID from database
	var customerID sql.NullString
	err := s.DB.QueryRow("SELECT stripe_customer_id FROM users WHERE email = ?", userEmail).Scan(&customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer ID: %v", err)
	}

	if !customerID.Valid || customerID.String == "" {
		return nil, fmt.Errorf("no subscription found for user")
	}

	// Get subscription from Stripe
	params := &stripe.SubscriptionListParams{
		Customer: stripe.String(customerID.String),
		Status:   stripe.String("active"),
	}

	iter := subscription.List(params)
	if !iter.Next() {
		return nil, fmt.Errorf("no active subscription found")
	}

	sub := iter.Subscription()

	// Cancel subscription
	cancelParams := &stripe.SubscriptionParams{
		CancelAtPeriodEnd: stripe.Bool(true),
	}

	_, err = subscription.Update(sub.ID, cancelParams)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel subscription: %v", err)
	}

	// Note: We don't update the database here because the webhook will handle it
	// The user should still have access until the period ends
	logging.LogInfo("stripe", "Subscription cancelled at period end", map[string]interface{}{
		"user_email":         userEmail,
		"subscription_id":    sub.ID,
		"current_period_end": time.Unix(sub.CurrentPeriodEnd, 0),
	})

	// Return the updated subscription status
	// After cancellation, the subscription is still active but set to cancel at period end
	return &SubscriptionStatus{
		Active:     false,    // active = false because it's cancelled
		Status:     "active", // status = "active" because it's still active until period ends
		StartDate:  time.Unix(sub.StartDate, 0).Format(time.RFC3339),
		EndDate:    time.Unix(sub.CurrentPeriodEnd, 0).Format(time.RFC3339),
		CancelAt:   time.Unix(time.Now().Unix(), 0).Format(time.RFC3339), // Set to now since we just cancelled
		CustomerID: customerID.String,
	}, nil
}

// ResumeSubscription resumes a user's cancelled subscription
func (s *StripeService) ResumeSubscription(userEmail string) (*SubscriptionStatus, error) {
	// Get customer ID from database
	var customerID sql.NullString
	err := s.DB.QueryRow("SELECT stripe_customer_id FROM users WHERE email = ?", userEmail).Scan(&customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer ID: %v", err)
	}

	if !customerID.Valid || customerID.String == "" {
		return nil, fmt.Errorf("no subscription found for user")
	}

	// Get subscription from Stripe
	params := &stripe.SubscriptionListParams{
		Customer: stripe.String(customerID.String),
		Status:   stripe.String("active"),
	}

	iter := subscription.List(params)
	if !iter.Next() {
		return nil, fmt.Errorf("no active subscription found")
	}

	sub := iter.Subscription()

	// Check if subscription is set to cancel at period end
	if !sub.CancelAtPeriodEnd {
		return nil, fmt.Errorf("subscription is not cancelled")
	}

	// Resume subscription by removing cancel_at_period_end flag
	resumeParams := &stripe.SubscriptionParams{
		CancelAtPeriodEnd: stripe.Bool(false),
	}

	_, err = subscription.Update(sub.ID, resumeParams)
	if err != nil {
		return nil, fmt.Errorf("failed to resume subscription: %v", err)
	}

	// Update database to set pro_plan = true
	_, err = s.DB.Exec("UPDATE users SET pro_plan = true WHERE email = ?", userEmail)
	if err != nil {
		return nil, fmt.Errorf("failed to update database: %v", err)
	}

	logging.LogInfo("stripe", "Subscription resumed successfully", map[string]interface{}{
		"user_email":      userEmail,
		"subscription_id": sub.ID,
	})

	// Return the updated subscription status
	// After resuming, the subscription is fully active again
	return &SubscriptionStatus{
		Active:     true,     // active = true because it's fully active again
		Status:     "active", // status = "active" because it's active
		StartDate:  time.Unix(sub.StartDate, 0).Format(time.RFC3339),
		EndDate:    time.Unix(sub.CurrentPeriodEnd, 0).Format(time.RFC3339),
		CancelAt:   "", // No cancellation date since it's resumed
		CustomerID: customerID.String,
	}, nil
}

// Helper functions
func (s *StripeService) getOrCreateCustomer(userEmail string) (string, error) {
	logging.LogInfo("stripe", "Getting or creating customer", map[string]interface{}{
		"user_email": userEmail,
	})

	// Check if customer already exists in database
	var customerID sql.NullString
	err := s.DB.QueryRow("SELECT stripe_customer_id FROM users WHERE email = ?", userEmail).Scan(&customerID)
	if err == nil && customerID.Valid && customerID.String != "" {
		logging.LogInfo("stripe", "Found existing customer ID in database", map[string]interface{}{
			"user_email":  userEmail,
			"customer_id": customerID.String,
		})

		// Verify the customer actually exists in Stripe
		customerObj, err := customer.Get(customerID.String, nil)
		if err != nil {
			logging.LogError("stripe", "customer_not_found_in_stripe", err, map[string]interface{}{
				"user_email":  userEmail,
				"customer_id": customerID.String,
			})

			// Customer doesn't exist in Stripe, clear the database and create new one
			logging.LogInfo("stripe", "Clearing invalid customer ID from database", map[string]interface{}{
				"user_email":  userEmail,
				"customer_id": customerID.String,
			})

			_, updateErr := s.DB.Exec("UPDATE users SET stripe_customer_id = NULL WHERE email = ?", userEmail)
			if updateErr != nil {
				logging.LogError("stripe", "failed_to_clear_customer_id", updateErr, map[string]interface{}{
					"user_email": userEmail,
				})
				return "", fmt.Errorf("failed to clear invalid customer ID: %v", updateErr)
			}
		} else {
			logging.LogInfo("stripe", "Customer verified in Stripe", map[string]interface{}{
				"user_email":       userEmail,
				"customer_id":      customerID.String,
				"customer_email":   customerObj.Email,
				"customer_created": customerObj.Created,
			})

			// Double-check that the customer email matches
			if customerObj.Email != userEmail {
				logging.LogError("stripe", "customer_email_mismatch", fmt.Errorf("customer email mismatch"), map[string]interface{}{
					"user_email":     userEmail,
					"customer_id":    customerID.String,
					"customer_email": customerObj.Email,
				})

				// Clear the mismatched customer ID and create new one
				_, updateErr := s.DB.Exec("UPDATE users SET stripe_customer_id = NULL WHERE email = ?", userEmail)
				if updateErr != nil {
					logging.LogError("stripe", "failed_to_clear_customer_id", updateErr, map[string]interface{}{
						"user_email": userEmail,
					})
					return "", fmt.Errorf("failed to clear mismatched customer ID: %v", updateErr)
				}
			} else {
				return customerID.String, nil
			}
		}
	}

	// Create new customer in Stripe
	logging.LogInfo("stripe", "Creating new customer in Stripe", map[string]interface{}{
		"user_email": userEmail,
	})

	params := &stripe.CustomerParams{
		Email: stripe.String(userEmail),
	}

	customer, err := customer.New(params)
	if err != nil {
		logging.LogError("stripe", "failed_to_create_customer", err, map[string]interface{}{
			"user_email": userEmail,
		})
		return "", fmt.Errorf("failed to create customer: %v", err)
	}

	logging.LogInfo("stripe", "Customer created successfully", map[string]interface{}{
		"user_email":  userEmail,
		"customer_id": customer.ID,
	})

	// Update database with customer ID
	_, err = s.DB.Exec("UPDATE users SET stripe_customer_id = ? WHERE email = ?", customer.ID, userEmail)
	if err != nil {
		logging.LogError("stripe", "failed_to_update_database", err, map[string]interface{}{
			"user_email":  userEmail,
			"customer_id": customer.ID,
		})
		return "", fmt.Errorf("failed to update database: %v", err)
	}

	logging.LogInfo("stripe", "Customer ID saved to database", map[string]interface{}{
		"user_email":  userEmail,
		"customer_id": customer.ID,
	})

	return customer.ID, nil
}

func (s *StripeService) handleCheckoutSessionCompleted(obj map[string]interface{}) error {
	// Convert map to JSON and then unmarshal to get the session
	objBytes, err := json.Marshal(obj)
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %v", err)
	}

	var session stripe.CheckoutSession
	err = json.Unmarshal(objBytes, &session)
	if err != nil {
		return fmt.Errorf("failed to unmarshal checkout session: %v", err)
	}

	userEmail := session.Metadata["user_email"]
	if userEmail == "" {
		return fmt.Errorf("no user email in session metadata")
	}

	// Update user to pro plan
	_, err = s.DB.Exec("UPDATE users SET pro_plan = true WHERE email = ?", userEmail)
	if err != nil {
		return fmt.Errorf("failed to update user pro plan: %v", err)
	}

	log.Printf("User %s upgraded to pro plan via checkout session", userEmail)
	return nil
}

func (s *StripeService) handleSubscriptionCreated(obj map[string]interface{}) error {
	// Convert map to JSON and then unmarshal to get the subscription
	objBytes, err := json.Marshal(obj)
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %v", err)
	}

	var sub stripe.Subscription
	err = json.Unmarshal(objBytes, &sub)
	if err != nil {
		return fmt.Errorf("failed to unmarshal subscription: %v", err)
	}

	// Get user email from customer
	customer, err := customer.Get(sub.Customer.ID, nil)
	if err != nil {
		return fmt.Errorf("failed to get customer: %v", err)
	}

	// Update user to pro plan
	_, err = s.DB.Exec("UPDATE users SET pro_plan = true WHERE email = ?", customer.Email)
	if err != nil {
		return fmt.Errorf("failed to update user pro plan: %v", err)
	}

	log.Printf("User %s subscription created", customer.Email)
	return nil
}

func (s *StripeService) handleSubscriptionUpdated(obj map[string]interface{}) error {
	// Convert map to JSON and then unmarshal to get the subscription
	objBytes, err := json.Marshal(obj)
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %v", err)
	}

	var sub stripe.Subscription
	err = json.Unmarshal(objBytes, &sub)
	if err != nil {
		return fmt.Errorf("failed to unmarshal subscription: %v", err)
	}

	// Get user email from customer
	customer, err := customer.Get(sub.Customer.ID, nil)
	if err != nil {
		return fmt.Errorf("failed to get customer: %v", err)
	}

	// Update user pro plan status based on subscription status
	// A subscription is considered active if it's active AND not set to cancel at period end
	// However, if the subscription is set to cancel at period end, we should NOT immediately remove pro access
	// The user should keep access until the period actually ends
	if sub.Status == "active" && sub.CancelAtPeriodEnd {
		// Subscription is cancelled but still active - don't change pro_plan status
		// User should keep access until period ends
		log.Printf("User %s subscription cancelled but still active - keeping pro access until period ends", customer.Email)
	} else if sub.Status == "canceled" {
		// Subscription period has ended - remove pro access
		_, err = s.DB.Exec("UPDATE users SET pro_plan = false WHERE email = ?", customer.Email)
		if err != nil {
			return fmt.Errorf("failed to update user pro plan: %v", err)
		}
		log.Printf("User %s subscription period ended - removed pro access", customer.Email)
	} else {
		// Normal subscription update - update pro_plan status
		proPlan := sub.Status == "active" && !sub.CancelAtPeriodEnd
		_, err = s.DB.Exec("UPDATE users SET pro_plan = ? WHERE email = ?", proPlan, customer.Email)
		if err != nil {
			return fmt.Errorf("failed to update user pro plan: %v", err)
		}
	}

	log.Printf("User %s subscription updated to status: %s, cancel_at_period_end: %t", customer.Email, sub.Status, sub.CancelAtPeriodEnd)
	return nil
}

func (s *StripeService) handleSubscriptionDeleted(obj map[string]interface{}) error {
	// Convert map to JSON and then unmarshal to get the subscription
	objBytes, err := json.Marshal(obj)
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %v", err)
	}

	var sub stripe.Subscription
	err = json.Unmarshal(objBytes, &sub)
	if err != nil {
		return fmt.Errorf("failed to unmarshal subscription: %v", err)
	}

	// Get user email from customer
	customer, err := customer.Get(sub.Customer.ID, nil)
	if err != nil {
		return fmt.Errorf("failed to get customer: %v", err)
	}

	// Update user to remove pro plan
	_, err = s.DB.Exec("UPDATE users SET pro_plan = false WHERE email = ?", customer.Email)
	if err != nil {
		return fmt.Errorf("failed to update user pro plan: %v", err)
	}

	log.Printf("User %s subscription deleted", customer.Email)
	return nil
}

func (s *StripeService) handleSubscriptionResumed(obj map[string]interface{}) error {
	// Convert map to JSON and then unmarshal to get the subscription
	objBytes, err := json.Marshal(obj)
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %v", err)
	}

	var sub stripe.Subscription
	err = json.Unmarshal(objBytes, &sub)
	if err != nil {
		return fmt.Errorf("failed to unmarshal subscription: %v", err)
	}

	// Get user email from customer
	customer, err := customer.Get(sub.Customer.ID, nil)
	if err != nil {
		return fmt.Errorf("failed to get customer: %v", err)
	}

	// Update user to pro plan since subscription is resumed
	_, err = s.DB.Exec("UPDATE users SET pro_plan = true WHERE email = ?", customer.Email)
	if err != nil {
		return fmt.Errorf("failed to update user pro plan: %v", err)
	}

	log.Printf("User %s subscription resumed", customer.Email)
	return nil
}

func (s *StripeService) handleInvoicePaymentSucceeded(obj map[string]interface{}) error {
	// Convert map to JSON and then unmarshal to get the invoice
	objBytes, err := json.Marshal(obj)
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %v", err)
	}

	var invoice stripe.Invoice
	err = json.Unmarshal(objBytes, &invoice)
	if err != nil {
		return fmt.Errorf("failed to unmarshal invoice: %v", err)
	}

	// Get user email from customer
	customer, err := customer.Get(invoice.Customer.ID, nil)
	if err != nil {
		return fmt.Errorf("failed to get customer: %v", err)
	}

	log.Printf("Payment succeeded for user %s, invoice: %s", customer.Email, invoice.ID)
	return nil
}

func (s *StripeService) handleInvoicePaymentFailed(obj map[string]interface{}) error {
	// Convert map to JSON and then unmarshal to get the invoice
	objBytes, err := json.Marshal(obj)
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %v", err)
	}

	var invoice stripe.Invoice
	err = json.Unmarshal(objBytes, &invoice)
	if err != nil {
		return fmt.Errorf("failed to unmarshal invoice: %v", err)
	}

	// Get user email from customer
	customer, err := customer.Get(invoice.Customer.ID, nil)
	if err != nil {
		return fmt.Errorf("failed to get customer: %v", err)
	}

	log.Printf("Payment failed for user %s, invoice: %s", customer.Email, invoice.ID)
	return nil
}
