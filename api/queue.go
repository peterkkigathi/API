package api

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nipunapamuditha/contextalarm/azurequeue"
	"github.com/nipunapamuditha/contextalarm/logging"
	"github.com/nipunapamuditha/contextalarm/middleware"
	"github.com/nipunapamuditha/contextalarm/utils"
)

// QueueHandler handles Azure Queue operations
type QueueHandler struct {
	queueService *azurequeue.QueueService
}

// NewQueueHandler creates a new queue handler instance
func NewQueueHandler(queueService *azurequeue.QueueService) *QueueHandler {
	return &QueueHandler{
		queueService: queueService,
	}
}

// SendUserEmailToQueue handles POST /api/v1/queue/send-email
// This endpoint sends the authenticated user's email to Azure Storage Queue
func (h *QueueHandler) SendUserEmailToQueue(c *gin.Context) {
	log.Printf("[Queue API] Received request to send email to queue from IP: %s", c.ClientIP())
	
	// Get user email from context (set by authentication middleware)
	userEmail, exists := c.Get("userEmail")
	if !exists {
		log.Printf("[Queue API] ERROR: User email not found in context (authentication failed)")
		logging.LogError("queue", "user_email_missing", nil, map[string]interface{}{
			"ip":   c.ClientIP(),
			"path": c.Request.URL.Path,
		})
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	email := userEmail.(string)
	log.Printf("[Queue API] Processing request for user: %s", email)

	// Send email to Azure Storage Queue
	log.Printf("[Queue API] Calling queue service to send email: %s", email)
	err := h.queueService.SendUserEmail(c.Request.Context(), email)
	if err != nil {
		log.Printf("[Queue API] ERROR: Failed to send email to queue for %s: %v", email, err)
		logging.LogError("queue", "send_email_failed", err, map[string]interface{}{
			"email": email,
			"ip":    c.ClientIP(),
		})
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to send email to queue", nil, nil)
		return
	}

	log.Printf("[Queue API] ✅ Successfully sent email '%s' to queue '%s'", email, h.queueService.GetQueueName())
	logging.LogInfo("queue", "Email sent to Azure Storage Queue successfully", map[string]interface{}{
		"email":      email,
		"queue_name": h.queueService.GetQueueName(),
		"ip":         c.ClientIP(),
	})

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"message":    "Email sent to queue successfully",
		"email":      email,
		"queue_name": h.queueService.GetQueueName(),
	})
}

// SetupQueueRoutes sets up all Azure Queue related routes
func SetupQueueRoutes(router *gin.RouterGroup, queueService *azurequeue.QueueService) {
	handler := NewQueueHandler(queueService)

	// Apply authentication middleware
	protected := router.Group("/")
	protected.Use(middleware.RequireAuth())

	// Queue routes
	protected.POST("/queue/send-email", handler.SendUserEmailToQueue)
}

