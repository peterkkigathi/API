package logging

import (
	"log"
	"os"
	"time"
)

var (
	// Logger instances for different components
	AppLogger    *log.Logger
	APILogger    *log.Logger
	DBLogger     *log.Logger
	StripeLogger *log.Logger
	AuthLogger   *log.Logger
)

func Initialize_logging_to_file() {
	// Create log file with timestamp
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	logFileName := "contextalarm.log"

	file, err := os.OpenFile(logFileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal(err)
	}

	// Set up main logger
	log.SetOutput(file)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Create specialized loggers
	AppLogger = log.New(file, "[APP] ", log.LstdFlags|log.Lshortfile)
	APILogger = log.New(file, "[API] ", log.LstdFlags|log.Lshortfile)
	DBLogger = log.New(file, "[DB] ", log.LstdFlags|log.Lshortfile)
	StripeLogger = log.New(file, "[STRIPE] ", log.LstdFlags|log.Lshortfile)
	AuthLogger = log.New(file, "[AUTH] ", log.LstdFlags|log.Lshortfile)

	AppLogger.Println("=== Application Starting ===")
	AppLogger.Printf("Log file: %s", logFileName)
	AppLogger.Printf("Timestamp: %s", timestamp)
}

// LogRequest logs incoming HTTP requests
func LogRequest(method, path, remoteAddr, userAgent string, userEmail interface{}) {
	APILogger.Printf("REQUEST: %s %s | IP: %s | User-Agent: %s | User: %v",
		method, path, remoteAddr, userAgent, userEmail)
}

// LogResponse logs HTTP responses
func LogResponse(method, path string, statusCode int, duration time.Duration, userEmail interface{}) {
	APILogger.Printf("RESPONSE: %s %s | Status: %d | Duration: %v | User: %v",
		method, path, statusCode, duration, userEmail)
}

// LogError logs errors with context
func LogError(component, operation string, err error, context map[string]interface{}) {
	var logger *log.Logger
	switch component {
	case "api":
		logger = APILogger
	case "db":
		logger = DBLogger
	case "stripe":
		logger = StripeLogger
	case "auth":
		logger = AuthLogger
	default:
		logger = AppLogger
	}

	logger.Printf("ERROR in %s: %v | Context: %+v", operation, err, context)
}

// LogInfo logs informational messages
func LogInfo(component, message string, data interface{}) {
	var logger *log.Logger
	switch component {
	case "api":
		logger = APILogger
	case "db":
		logger = DBLogger
	case "stripe":
		logger = StripeLogger
	case "auth":
		logger = AuthLogger
	default:
		logger = AppLogger
	}

	logger.Printf("INFO: %s | Data: %+v", message, data)
}
