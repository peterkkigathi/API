package azurequeue

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azqueue"
	"github.com/joho/godotenv"
	"github.com/nipunapamuditha/contextalarm/logging"
)

// QueueService handles Azure Storage Queue operations
type QueueService struct {
	client    *azqueue.QueueClient
	queueName string
}

// NewQueueService creates a new Azure Queue service instance
func NewQueueService() (*QueueService, error) {
	// Try to load .env file (for local development), but don't fail if it doesn't exist
	_ = godotenv.Load(".env")

	log.Println("[Azure Queue] Initializing Azure Queue service...")
	
	storageAccountName := os.Getenv("AZURE_STORAGE_ACCOUNT_NAME")
	storageAccountKey := os.Getenv("AZURE_STORAGE_ACCOUNT_KEY")
	queueName := os.Getenv("AZURE_QUEUE_NAME")

	log.Printf("[Azure Queue] Environment variables - Account: %s, Queue: %s, Key exists: %v", 
		storageAccountName, queueName, storageAccountKey != "")

	if storageAccountName == "" {
		storageAccountName = "clod1storage" // Default from Azure CLI
		log.Printf("[Azure Queue] Using default storage account: %s", storageAccountName)
	}
	if queueName == "" {
		queueName = "tasks-queue" // Default queue name
		log.Printf("[Azure Queue] Using default queue name: %s", queueName)
	}

	if storageAccountKey == "" {
		err := fmt.Errorf("AZURE_STORAGE_ACCOUNT_KEY environment variable is required")
		logging.LogError("azurequeue", "initialization_failed", err, map[string]interface{}{
			"storage_account": storageAccountName,
			"queue_name":      queueName,
		})
		log.Printf("[Azure Queue] ERROR: %v", err)
		return nil, err
	}

	// Create connection string
	connectionString := fmt.Sprintf("DefaultEndpointsProtocol=https;AccountName=%s;AccountKey=%s;EndpointSuffix=core.windows.net",
		storageAccountName, storageAccountKey)

	log.Printf("[Azure Queue] Creating service client for account: %s", storageAccountName)
	
	// Create queue client
	serviceClient, err := azqueue.NewServiceClientFromConnectionString(connectionString, nil)
	if err != nil {
		logging.LogError("azurequeue", "service_client_creation_failed", err, map[string]interface{}{
			"storage_account": storageAccountName,
			"queue_name":      queueName,
		})
		log.Printf("[Azure Queue] ERROR: Failed to create service client: %v", err)
		return nil, fmt.Errorf("failed to create queue service client: %w", err)
	}

	queueClient := serviceClient.NewQueueClient(queueName)

	log.Printf("[Azure Queue] ✅ Successfully initialized - Account: %s, Queue: %s", storageAccountName, queueName)
	logging.LogInfo("azurequeue", "Azure Queue service initialized successfully", map[string]interface{}{
		"storage_account": storageAccountName,
		"queue_name":      queueName,
	})

	return &QueueService{
		client:    queueClient,
		queueName: queueName,
	}, nil
}

// SendUserEmail sends a user's email to the Azure Storage Queue
func (s *QueueService) SendUserEmail(ctx context.Context, email string) error {
	log.Printf("[Azure Queue] Attempting to send email to queue: %s", email)
	
	// Send just the email as plain text (not JSON) to match consumer service expectations
	log.Printf("[Azure Queue] Sending message to queue '%s': %s", s.queueName, email)

	// Send message to queue (just the plain email string)
	_, err := s.client.EnqueueMessage(ctx, email, nil)
	if err != nil {
		logging.LogError("azurequeue", "enqueue_failed", err, map[string]interface{}{
			"email":      email,
			"queue_name": s.queueName,
			"message":    email,
		})
		log.Printf("[Azure Queue] ERROR: Failed to enqueue message for email %s: %v", email, err)
		return fmt.Errorf("failed to enqueue message: %w", err)
	}

	log.Printf("[Azure Queue] ✅ Successfully sent email '%s' to queue '%s'", 
		email, s.queueName)
	
	logging.LogInfo("azurequeue", "Email sent to Azure Storage Queue successfully", map[string]interface{}{
		"email":      email,
		"queue_name": s.queueName,
	})

	return nil
}

// GetQueueName returns the name of the queue being used
func (s *QueueService) GetQueueName() string {
	return s.queueName
}

