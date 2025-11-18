package users

import (
	"database/sql"
	"log"
	"net/http"
	"strings"
	"time"

	"cloud.google.com/go/auth/credentials/idtoken"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"github.com/nipunapamuditha/contextalarm/utils"
)

type User struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	UniqueID  string `json:"unique_id"`
}

var requestBody struct {
	Token string `json:"token"`
}

func UserSignUp(c *gin.Context, db *sql.DB) (int, error, string, int) {

	var signup_user User

	if err := c.BindJSON(&requestBody); err != nil {
		log.Printf("Error binding JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return http.StatusBadRequest, err, "", 0
	}

	token := requestBody.Token // google auth token
	if len(token) > 0 {
		log.Printf("Received token (len=%d)", len(token))
	}

	G_token, err := utils.GetEnvVariable("GOOGLE_CLIENT_ID")
	if err != nil {
		log.Printf("Error in getting google auth token %v", err)
		return http.StatusInternalServerError, err, "", 0
	} // Validate the token
	payload, err := idtoken.Validate(c.Request.Context(), token, G_token)
	if err != nil {
		log.Printf("ID token validation failed: %v", err)
		if len(token) > 10 && token[:2] == "ya" {
			log.Printf("Token appears to be a Google access token (starts with 'ya'), but ID token is required")
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token - expected Google ID token, not access token"})
		return http.StatusUnauthorized, err, "", 0
	}

	// Assign the values to user object (robustly)
	if v, ok := payload.Claims["email"].(string); ok {
		signup_user.Email = strings.ToLower(v)
	}
	if v, ok := payload.Claims["given_name"].(string); ok {
		signup_user.FirstName = v
	}
	if v, ok := payload.Claims["family_name"].(string); ok {
		signup_user.LastName = v
	}
	// Prefer stable Google subject identifier over JTI
	if v, ok := payload.Claims["sub"].(string); ok {
		signup_user.UniqueID = v
	}

	if signup_user.Email == "" {
		log.Printf("Missing email claim in ID token")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email not present in ID token"})
		return http.StatusBadRequest, nil, "", 0
	}

	log.Printf("User signup/login attempt: %+v", signup_user)

	// Check if user already exists in database
	rows, err := db.Query("SELECT first_name, last_name, email, unique_id, created_at, updated_at, phone_number, phone_verified, verification_attempts, last_verification_attempt, pro_plan, stripe_customer_id FROM users WHERE email = ?", signup_user.Email)
	if err != nil {

		log.Printf("DB Query error %v", err)
		return http.StatusInternalServerError, err, "", 0

	}

	defer rows.Close()

	if rows.Next() {

		log.Printf("User with email %s already exists", signup_user.Email)

		jwttoken, err := GenerateJWTToken(signup_user.Email)
		if err != nil {
			log.Printf("Error in generating JWT token %v", err)
			return http.StatusInternalServerError, err, "", 1
		}

		return http.StatusOK, nil, jwttoken, 1

	} else {

		log.Printf("inserting user into the database")

		// Insert or update the user atomically (idempotent signups)
		// Automatically set dummy phone number and mark as verified for new users
		dummyPhoneNumber := "+19999999999"
		_, err := db.Exec(
			"INSERT INTO users (first_name, last_name, email, unique_id, phone_number, phone_verified) VALUES (?, ?, ?, ?, ?, ?) "+
				"ON DUPLICATE KEY UPDATE first_name=VALUES(first_name), last_name=VALUES(last_name), unique_id=VALUES(unique_id), updated_at=CURRENT_TIMESTAMP",
			signup_user.FirstName, signup_user.LastName, signup_user.Email, signup_user.UniqueID, dummyPhoneNumber, true,
		)
		if err != nil {
			log.Printf("DB Insert error %v", err)
			return http.StatusInternalServerError, err, "", 0
		}

		log.Printf("New user created with dummy phone number %s (verified: true)", dummyPhoneNumber)

		// Generate a JWT token for the user

		tokenString, err := GenerateJWTToken(signup_user.Email)
		if err != nil {
			log.Printf("Error in generating JWT token %v", err)
			return http.StatusInternalServerError, err, "", 0
		}

		// checkeing weather the user is new or not

		return http.StatusOK, nil, tokenString, 0
	}

}

func GenerateJWTToken(useremail string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": useremail,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	jwtSecret, err := utils.GetEnvVariable("JWT_SECRET")
	if err != nil {
		log.Printf("Error in getting JWT secret: %v", err)

		return "", err
	}

	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		log.Printf("Error in generating JWT token: %v", err)
		return "", err
	}

	log.Printf("Token generated successfully: %v", tokenString)
	return tokenString, nil
}
