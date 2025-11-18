package middleware

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/nipunapamuditha/contextalarm/logging"
	"github.com/nipunapamuditha/contextalarm/users"
	"github.com/nipunapamuditha/contextalarm/utils"
)

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Try to load .env file (for local development), but don't fail if it doesn't exist
		_ = godotenv.Load(".env")

		// Get cookie
		tokenstring, err := c.Cookie("Authorization")
		if err != nil {
			logging.LogError("auth", "cookie_missing", err, map[string]interface{}{
				"ip":         c.ClientIP(),
				"user_agent": c.Request.UserAgent(),
				"path":       c.Request.URL.Path,
			})
			utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "Authentication cookie missing", nil, nil)
			c.Abort()
			return
		}

		token, err := jwt.Parse(tokenstring, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil {
			logging.LogError("auth", "token_parsing", err, map[string]interface{}{
				"ip":   c.ClientIP(),
				"path": c.Request.URL.Path,
			})
			utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "Invalid authentication token", nil, nil)
			c.Abort()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			if time.Now().Unix() > int64(claims["exp"].(float64)) {
				logging.LogError("auth", "token_expired", fmt.Errorf("token expired"), map[string]interface{}{
					"ip":         c.ClientIP(),
					"path":       c.Request.URL.Path,
					"user_email": claims["sub"],
				})
				utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "Authentication token expired", nil, nil)
				c.Abort()
				return
			}

			// Set user email and ID in context for later use
			userEmail := claims["sub"].(string)
			c.Set("userEmail", userEmail)

			// For simplicity, we'll use email as userID for now
			// In a real system, you'd want to have a proper user ID
			c.Set("userID", userEmail)

			c.Next()
		} else {
			logging.LogError("auth", "invalid_token_claims", fmt.Errorf("invalid token claims"), map[string]interface{}{
				"ip":   c.ClientIP(),
				"path": c.Request.URL.Path,
			})
			utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "Invalid authentication token", nil, nil)
			c.Abort()
			return
		}
	}
}

// Legacy function for backwards compatibility
func RequireAuthLegacy(c *gin.Context, db *sql.DB) error {

	log.Println(c)

	// get ookier
	tokenstring, err := c.Cookie("Authorization")

	if err != nil {
		log.Printf("Error in getting cookie %v", err)
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "Authentication cookie missing", nil, nil)
		return err
	}

	tokem, err := jwt.Parse(tokenstring, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			log.Printf("Unexpected signing method: %v", token.Header["alg"])
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}

		return []byte(os.Getenv("JWT_SECRET")), nil

	})

	if claims, ok := tokem.Claims.(jwt.MapClaims); ok && tokem.Valid {

		if time.Now().Unix() > int64(claims["exp"].(float64)) {
			log.Println("Token expired")
			utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "Authentication token expired", nil, nil)
		}

		// validate the  get db and set values in context

		fmt.Println(claims["sub"])

		rows, err := db.Query("SELECT first_name, last_name, email, unique_id, created_at, updated_at, phone_number, phone_verified, verification_attempts, last_verification_attempt, pro_plan, stripe_customer_id FROM users WHERE email = ?", claims["sub"])
		if err != nil {

			log.Printf("DB Query error to validate user %v", err)
			utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to validate user", nil, nil)

			return err
		}

		defer rows.Close()

		// Prepare to scan each row

		var userss []users.User

		for rows.Next() {
			var user users.User
			var createdAt, updatedAt sql.NullTime
			var phoneNumber sql.NullString
			var phoneVerified sql.NullBool
			var verificationAttempts sql.NullInt32
			var lastVerificationAttempt sql.NullTime
			var proPlan sql.NullBool
			var stripeCustomerID sql.NullString

			err := rows.Scan(
				&user.FirstName, &user.LastName, &user.Email, &user.UniqueID,
				&createdAt, &updatedAt, &phoneNumber, &phoneVerified,
				&verificationAttempts, &lastVerificationAttempt, &proPlan, &stripeCustomerID,
			)
			if err != nil {
				log.Printf("Error scanning row: %v", err)

				utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to validate user", nil, nil)
				return err
			}
			userss = append(userss, user) // Add user to the slice
		}

		if err = rows.Err(); err != nil {
			log.Printf("Row iteration error: %v", err)
			utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to validate user", nil, nil)
			return err

		}

		// Log or process the result
		if len(userss) > 0 {
			user := userss[0]
			log.Printf("User: %+v\n", user)
			c.Set("user", user)
		}

	} else {
		log.Println(err)
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "Invalid authentication token", nil, nil)
		return err
	}

	// validate

	// if valid, continue
	return nil
}
