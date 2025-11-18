package api

import (
	"database/sql"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nipunapamuditha/contextalarm/middleware"
	"github.com/nipunapamuditha/contextalarm/twilio"
	"github.com/nipunapamuditha/contextalarm/utils"
)

type UserHandler struct {
	DB *sql.DB
}

type UserProfile struct {
	ID            string `json:"id"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	Email         string `json:"email"`
	PhoneNumber   string `json:"phone_number,omitempty"`
	PhoneVerified bool   `json:"phone_verified"`
	Avatar        string `json:"avatar,omitempty"`
	CreatedAt     string `json:"created_at"`
	LastLogin     string `json:"last_login,omitempty"`
	ProPlan       bool   `json:"pro_plan"`
}

type UpdateProfileRequest struct {
	FirstName   *string `json:"first_name,omitempty"`
	LastName    *string `json:"last_name,omitempty"`
	Avatar      *string `json:"avatar,omitempty"`
	PhoneNumber *string `json:"phone_number,omitempty"`
}

type PhoneVerificationRequest struct {
	PhoneNumber string `json:"phone_number"`
}

type PhoneVerificationResponse struct {
	Available bool   `json:"available"`
	Message   string `json:"message"`
}

type SendOTPRequest struct {
	PhoneNumber string `json:"phone_number"`
}

type SendOTPResponse struct {
	Success     bool   `json:"success"`
	Message     string `json:"message"`
	PhoneNumber string `json:"phone_number"`
}

type VerifyOTPRequest struct {
	PhoneNumber string `json:"phone_number"`
	OTPCode     string `json:"otp_code"`
}

type VerifyOTPResponse struct {
	Success       bool   `json:"success"`
	Message       string `json:"message"`
	PhoneVerified bool   `json:"phone_verified"`
}

type NotificationSettings struct {
	EmailNotifications bool   `json:"emailNotifications"`
	PushNotifications  bool   `json:"pushNotifications"`
	SMSNotifications   bool   `json:"smsNotifications"`
	WeeklyDigest       bool   `json:"weeklyDigest"`
	Language           string `json:"language"`
	Timezone           string `json:"timezone"`
}

func NewUserHandler(db *sql.DB) *UserHandler {
	return &UserHandler{DB: db}
}

// GetUserProfile handles GET /api/users/profile
func (h *UserHandler) GetUserProfile(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	query := `SELECT first_name, last_name, email, unique_id, COALESCE(phone_number, ''), COALESCE(phone_verified, false), COALESCE(pro_plan, false) FROM users WHERE email = ?`

	var profile UserProfile
	err := h.DB.QueryRow(query, userEmail.(string)).Scan(
		&profile.FirstName, &profile.LastName, &profile.Email, &profile.ID, &profile.PhoneNumber, &profile.PhoneVerified, &profile.ProPlan)

	if err == sql.ErrNoRows {
		utils.JSONError(c, http.StatusNotFound, utils.ErrorCodeNotFound, "User profile not found", nil, nil)
		return
	}
	if err != nil {
		log.Printf("Error fetching user profile: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to get user profile", nil, nil)
		return
	}

	// Set default values for missing fields
	profile.CreatedAt = "2025-01-01 00:00:00" // Default since we don't have this in current schema
	profile.LastLogin = ""                    // Default since we don't have this in current schema

	c.JSON(http.StatusOK, profile)
}

// UpdateUserProfile handles PUT /api/users/profile
func (h *UserHandler) UpdateUserProfile(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid request", err.Error(), nil)
		return
	}

	// Build dynamic query based on provided fields
	var setParts []string
	var args []interface{}

	if req.FirstName != nil {
		setParts = append(setParts, "first_name = ?")
		args = append(args, *req.FirstName)
	}
	if req.LastName != nil {
		setParts = append(setParts, "last_name = ?")
		args = append(args, *req.LastName)
	}
	if req.PhoneNumber != nil {
		setParts = append(setParts, "phone_number = ?")
		args = append(args, *req.PhoneNumber)
	}
	// Note: Avatar field doesn't exist in current schema, but keeping for future compatibility

	if len(setParts) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No fields to update"})
		return
	}

	args = append(args, userEmail.(string))
	query := "UPDATE users SET " + strings.Join(setParts, ", ") + " WHERE email = ?"

	result, err := h.DB.Exec(query, args...)
	if err != nil {
		log.Printf("Error updating user profile: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to update profile", nil, nil)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		utils.JSONError(c, http.StatusNotFound, utils.ErrorCodeNotFound, "User not found", nil, nil)
		return
	}

	// Fetch and return updated profile
	var profile UserProfile
	getQuery := `SELECT first_name, last_name, email, unique_id, COALESCE(phone_number, ''), COALESCE(phone_verified, false), COALESCE(pro_plan, false) FROM users WHERE email = ?`
	err = h.DB.QueryRow(getQuery, userEmail.(string)).Scan(
		&profile.FirstName, &profile.LastName, &profile.Email, &profile.ID, &profile.PhoneNumber, &profile.PhoneVerified, &profile.ProPlan)

	if err != nil {
		log.Printf("Error fetching updated profile: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Profile updated but failed to fetch", nil, nil)
		return
	}

	profile.CreatedAt = "2025-01-01 00:00:00"
	profile.LastLogin = ""

	c.JSON(http.StatusOK, profile)
}

// DeleteUserAccount handles DELETE /api/users/account
func (h *UserHandler) DeleteUserAccount(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	// Start transaction for cascading deletes
	tx, err := h.DB.Begin()
	if err != nil {
		log.Printf("Error starting transaction: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete account"})
		return
	}
	defer tx.Rollback()

	// Delete user's context alarms
	_, err = tx.Exec("DELETE FROM context_alarms WHERE user_id = ?", userEmail.(string))
	if err != nil {
		log.Printf("Error deleting user alarms: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete account"})
		return
	}

	// Delete user's conversation messages
	_, err = tx.Exec(`DELETE FROM messages WHERE conversation_id IN 
					  (SELECT id FROM conversations WHERE user_id = ?)`, userEmail.(string))
	if err != nil {
		log.Printf("Error deleting user messages: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete account"})
		return
	}

	// Delete user's conversations
	_, err = tx.Exec("DELETE FROM conversations WHERE user_id = ?", userEmail.(string))
	if err != nil {
		log.Printf("Error deleting user conversations: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete account"})
		return
	}

	// Finally delete the user
	result, err := tx.Exec("DELETE FROM users WHERE email = ?", userEmail.(string))
	if err != nil {
		log.Printf("Error deleting user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete account"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		log.Printf("Error committing transaction: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete account"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Account deleted successfully"})
}

// GetNotificationSettings handles GET /api/users/notification-settings
func (h *UserHandler) GetNotificationSettings(c *gin.Context) {
	// For now, return default settings since we don't have this table in current schema
	// This can be extended when notification settings table is added
	defaultSettings := NotificationSettings{
		EmailNotifications: true,
		PushNotifications:  false,
		SMSNotifications:   false,
		WeeklyDigest:       true,
		Language:           "en",
		Timezone:           "UTC",
	}

	c.JSON(http.StatusOK, defaultSettings)
}

// UpdateNotificationSettings handles PUT /api/users/notification-settings
func (h *UserHandler) UpdateNotificationSettings(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	var req NotificationSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid request", err.Error(), nil)
		return
	}

	// For now, just return the received settings since we don't have notification settings table
	// This endpoint can be fully implemented when the table is added
	log.Printf("Notification settings update requested for user %s: %+v", userEmail.(string), req)

	c.JSON(http.StatusOK, req)
}

// CheckUserPhoneNumber handles GET /api/users/check-phone
func (h *UserHandler) CheckUserPhoneNumber(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Check if the authenticated user has a phone number
	var phoneNumber sql.NullString
	query := "SELECT phone_number FROM users WHERE email = ?"
	err := h.DB.QueryRow(query, userEmail.(string)).Scan(&phoneNumber)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	if err != nil {
		log.Printf("Error checking user phone number: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check phone number"})
		return
	}

	response := PhoneVerificationResponse{
		Available: !phoneNumber.Valid || phoneNumber.String == "",
	}

	if response.Available {
		response.Message = "User does not have a phone number"
	} else {
		response.Message = "User has a phone number registered"
	}

	c.JSON(http.StatusOK, response)
}

// SendOTP handles POST /api/users/send-otp
func (h *UserHandler) SendOTP(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req SendOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	// Initialize Twilio OTP service
	otpService, err := twilio.NewOTPService()
	if err != nil {
		log.Printf("Error initializing Twilio service: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to initialize SMS service", nil, nil)
		return
	}

	// Validate phone number format
	if err := otpService.ValidatePhoneNumber(req.PhoneNumber); err != nil {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeValidation, "Invalid phone number format", err.Error(), map[string]string{"phone_number": "Invalid format"})
		return
	}

	// Check rate limiting - max 3 attempts per hour
	var attemptCount int
	hourAgo := time.Now().Add(-time.Hour)
	err = h.DB.QueryRow(
		"SELECT COUNT(*) FROM otp_codes WHERE user_email = ? AND created_at > ? AND phone_number = ?",
		userEmail.(string), hourAgo, req.PhoneNumber,
	).Scan(&attemptCount)

	if err != nil {
		log.Printf("Error checking rate limit: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to send OTP", nil, nil)
		return
	}

	if attemptCount >= 3 {
		utils.JSONError(c, http.StatusTooManyRequests, utils.ErrorCodeRateLimited, "Too many OTP requests. Please try again later.", nil, nil)
		return
	}

	// Generate OTP
	otpCode, err := otpService.GenerateOTP()
	if err != nil {
		log.Printf("Error generating OTP: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to generate OTP", nil, nil)
		return
	}

	// Send OTP via Twilio
	if err := otpService.SendOTP(req.PhoneNumber, otpCode); err != nil {
		log.Printf("Error sending OTP: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to send OTP", nil, nil)
		return
	}

	// Store OTP in database (expires in 10 minutes)
	expiresAt := time.Now().Add(10 * time.Minute)
	_, err = h.DB.Exec(
		"INSERT INTO otp_codes (user_email, phone_number, otp_code, expires_at) VALUES (?, ?, ?, ?)",
		userEmail.(string), req.PhoneNumber, otpCode, expiresAt,
	)
	if err != nil {
		log.Printf("Error storing OTP: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to send OTP", nil, nil)
		return
	}

	response := SendOTPResponse{
		Success:     true,
		Message:     "OTP sent successfully",
		PhoneNumber: req.PhoneNumber,
	}

	c.JSON(http.StatusOK, response)
}

// VerifyOTP handles POST /api/users/verify-otp
func (h *UserHandler) VerifyOTP(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	var req VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid request", err.Error(), nil)
		return
	}

	// Check if OTP exists and is valid
	var otpID int
	var storedOTP string
	var expiresAt time.Time
	var verified bool

	err := h.DB.QueryRow(
		"SELECT id, otp_code, expires_at, verified FROM otp_codes WHERE user_email = ? AND phone_number = ? ORDER BY created_at DESC LIMIT 1",
		userEmail.(string), req.PhoneNumber,
	).Scan(&otpID, &storedOTP, &expiresAt, &verified)

	if err == sql.ErrNoRows {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "No OTP found for this phone number", nil, nil)
		return
	}
	if err != nil {
		log.Printf("Error retrieving OTP: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to verify OTP", nil, nil)
		return
	}

	// Check if OTP is already used
	if verified {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "OTP has already been used", nil, nil)
		return
	}

	// Check if OTP has expired
	if time.Now().After(expiresAt) {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "OTP has expired", nil, nil)
		return
	}

	// Verify OTP code
	if storedOTP != req.OTPCode {
		// Increment verification attempts
		_, err = h.DB.Exec(
			"UPDATE users SET verification_attempts = verification_attempts + 1 WHERE email = ?",
			userEmail.(string),
		)
		if err != nil {
			log.Printf("Error updating verification attempts: %v", err)
		}

		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeValidation, "Invalid OTP code", nil, map[string]string{"otp_code": "Incorrect code"})
		return
	}

	// Start transaction for atomic updates
	tx, err := h.DB.Begin()
	if err != nil {
		log.Printf("Error starting transaction: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to verify phone number", nil, nil)
		return
	}
	defer tx.Rollback()

	// Mark OTP as verified
	_, err = tx.Exec("UPDATE otp_codes SET verified = TRUE WHERE id = ?", otpID)
	if err != nil {
		log.Printf("Error marking OTP as verified: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to verify phone number", nil, nil)
		return
	}

	// Update user's phone number and verification status
	_, err = tx.Exec(
		"UPDATE users SET phone_number = ?, phone_verified = TRUE, verification_attempts = 0 WHERE email = ?",
		req.PhoneNumber, userEmail.(string),
	)
	if err != nil {
		log.Printf("Error updating user phone number: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to verify phone number", nil, nil)
		return
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		log.Printf("Error committing transaction: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to verify phone number", nil, nil)
		return
	}

	response := VerifyOTPResponse{
		Success:       true,
		Message:       "Phone number verified successfully",
		PhoneVerified: true,
	}

	c.JSON(http.StatusOK, response)
}

// SetupUserRoutes sets up all user management related routes
func SetupUserRoutes(router *gin.RouterGroup, db *sql.DB) {
	handler := NewUserHandler(db)

	// Apply authentication middleware
	protected := router.Group("/")
	protected.Use(middleware.RequireAuth())

	// User profile routes
	protected.GET("/users/profile", handler.GetUserProfile)
	protected.PUT("/users/profile", handler.UpdateUserProfile)
	protected.DELETE("/users/account", handler.DeleteUserAccount)

	// Phone number verification route
	protected.GET("/users/check-phone", handler.CheckUserPhoneNumber)

	// Notification settings routes
	protected.GET("/users/notification-settings", handler.GetNotificationSettings)
	protected.PUT("/users/notification-settings", handler.UpdateNotificationSettings)

	// OTP routes
	protected.POST("/users/send-otp", handler.SendOTP)
	protected.POST("/users/verify-otp", handler.VerifyOTP)
}
