package main

import (
	"context"
	"fmt" // for optional debug prints
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nipunapamuditha/contextalarm/api"
	"github.com/nipunapamuditha/contextalarm/azurequeue"
	"github.com/nipunapamuditha/contextalarm/db"
	"github.com/nipunapamuditha/contextalarm/gemini"
	"github.com/nipunapamuditha/contextalarm/logging"
	"github.com/nipunapamuditha/contextalarm/stripe"
	"github.com/nipunapamuditha/contextalarm/users"

	// -------- Monitoring --------
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	// -------- Tracing --------
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
)

// =======================================================
// 📌 GLOBAL PROMETHEUS METRICS
// =======================================================
var (
	HttpRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests processed",
		},
		[]string{"method", "path", "status"},
	)

	RequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)
)

func initMetrics() {
	prometheus.MustRegister(HttpRequests)
	prometheus.MustRegister(RequestDuration)
}

// =======================================================
// 📌 SAFE INIT TRACING (NO PANIC)
// =======================================================
func initTracing(ctx context.Context) *trace.TracerProvider {
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithInsecure(),
		otlptracehttp.WithEndpoint("localhost:4318"),
	)

	if err != nil {
		log.Printf("Tracing disabled (no collector running): %v", err)
		return trace.NewTracerProvider()
	}

	tp := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(resource.Default()),
	)

	otel.SetTracerProvider(tp)
	return tp
}

// =======================================================
// 📌 MAIN FUNCTION
// =======================================================
func main() {

	fmt.Println(">>> MAIN START") // diagnostic

	// ---------------------------
	// Init Logging + DB
	// ---------------------------
	logging.Initialize_logging_to_file()
	fmt.Println(">>> LOGGING INITIALIZED") // diagnostic

	database := db.Initialize_database()
	fmt.Println(">>> DB INITIALIZED") // diagnostic

	if database == nil {
		log.Println("❌ DATABASE INITIALIZATION FAILED — FIX .env OR NETWORK SETTINGS")
		return
	}

	// =======================================================
	// 🔥 DATABASE CONNECTION TEST (NEW)
	// =======================================================
	log.Println("🔍 Testing database connection...")
	if err := database.Ping(); err != nil {
		log.Fatalf("❌ Database connection FAILED: %v", err)
	} else {
		log.Println("✅ Database connection OK!")
	}

	// ---------------------------
	// Init Gemini
	// ---------------------------
	geminiService, err := gemini.NewGeminiService(database)
	if err != nil {
		logging.LogError("app", "gemini_service_init", err, nil)
		log.Fatalf("Failed to initialize Gemini service: %v", err)
	}
	defer geminiService.Close()
	logging.LogInfo("app", "Gemini service initialized successfully", nil)

	// ---------------------------
	// Init Monitoring & Tracing
	// ---------------------------
	initMetrics()
	ctx := context.Background()
	tp := initTracing(ctx)
	defer tp.Shutdown(ctx)

	// ---------------------------
	// Router
	// ---------------------------
	router := gin.Default()

	// =======================================================
	// 📌 METRICS MIDDLEWARE
	// =======================================================
	router.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()

		duration := time.Since(start).Seconds()
		status := c.Writer.Status()

		HttpRequests.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
			http.StatusText(status),
		).Inc()

		RequestDuration.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
		).Observe(duration)
	})

	// =======================================================
	// 📌 EXISTING LOGGING MIDDLEWARE
	// =======================================================
	router.Use(func(c *gin.Context) {
		start := time.Now()
		userEmail, _ := c.Get("userEmail")
		logging.LogRequest(c.Request.Method, c.Request.URL.Path, c.ClientIP(), c.Request.UserAgent(), userEmail)

		c.Next()

		duration := time.Since(start)
		logging.LogResponse(c.Request.Method, c.Request.URL.Path, c.Writer.Status(), duration, userEmail)
	})

	// =======================================================
	// 📌 CORS (UNCHANGED)
	// =======================================================
	router.Use(func(c *gin.Context) {

		origin := c.Request.Header.Get("Origin")
		allowedOrigins := []string{
			"http://localhost:3000",
			"http://192.168.2.12:3000",
			"https://subman.online",
			"https://www.subman.online",
			"https://submanager.nipunak.online",
			"https://submanager.com",
			"https://www.submanager.com",
			"https://api.submanager.com",
			"https://demo.newsloop.xyz",
			"https://www.newsloop.xyz",
			"https://newsloop.xyz",
			"https://submanager.newsloop.xyz",
			"https://v0-subscription-manager-build.vercel.app",
			"https://98e8bffcacbe4bacad7c3a920f93f345-b21d50e9-7565-46f2-a56b-a28875.fly.dev",
		}

		for _, allowedOrigin := range allowedOrigins {
			if origin == allowedOrigin {
				c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				break
			}
		}

		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Cookie")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "Set-Cookie")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// =======================================================
	// 📌 PROMETHEUS METRICS ENDPOINT
	// =======================================================
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// =======================================================
	// 📌 ALL YOUR EXISTING ROUTES (UNCHANGED)
	// =======================================================
	v1 := router.Group("/v1")

	// Logout
	v1.POST("/logout", func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		log.Printf("Processing logout request from origin: '%s'", origin)

		if origin == "http://localhost:3000" {
			c.SetSameSite(http.SameSiteLaxMode)
			c.SetCookie("Authorization", "", -1, "/", "", false, true)
		} else if origin == "https://subman.online" || origin == "https://www.subman.online" {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", "", -1, "/", "", true, true)
		} else if origin == "https://submanager.nipunak.online" {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", "", -1, "/", "", true, true)
		} else if origin == "https://submanager.com" || origin == "https://www.submanager.com" {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", "", -1, "/", "", true, true)
		} else if origin == "https://submanager.newsloop.xyz" {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", "", -1, "/", "", true, true)
		} else if origin == "https://98e8bffcacbe4bacad7c3a920f93f345-b21d50e9-7565-46f2-a56b-a28875.fly.dev" {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", "", -1, "/", "", true, true)
		} else {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", "", -1, "/", ".newsloop.xyz", true, true)
		}

		log.Printf("User successfully logged out at %s from origin: %s", time.Now().Format(time.RFC3339), origin)
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Successfully logged out"})
	})

	// Signup/Login
	v1.POST("/signuporlogin", func(c *gin.Context) {
		status, err, jwrtoken, new_status := users.UserSignUp(c, database)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		origin := c.Request.Header.Get("Origin")
		log.Printf("Setting cookie for origin: '%s'", origin)

		if origin == "http://localhost:3000" {
			c.SetSameSite(http.SameSiteLaxMode)
			c.SetCookie("Authorization", jwrtoken, 3600, "/", "", false, true)
		} else if origin == "https://subman.online" || origin == "https://www.subman.online" {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", jwrtoken, 3600, "/", "", true, true)
		} else if origin == "https://submanager.nipunak.online" {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", jwrtoken, 3600, "/", "", true, true)
		} else if origin == "https://submanager.com" || origin == "https://www.submanager.com" {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", jwrtoken, 3600, "/", "", true, true)
		} else if origin == "https://submanager.newsloop.xyz" {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", jwrtoken, 3600, "/", "", true, true)
		} else if origin == "https://98e8bffcacbe4bacad7c3a920f93f345-b21d50e9-7565-46f2-a56b-a28875.fly.dev" {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", jwrtoken, 3600, "/", "", true, true)
		} else {
			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("Authorization", jwrtoken, 3600, "/", ".newsloop.xyz", true, true)
		}

		log.Printf("Cookie set successfully for token: %s...", jwrtoken[:20])
		log.Printf("Response headers being sent: %v", c.Writer.Header())

		c.JSON(status, gin.H{
			"message":       "User signed up successfully",
			"existing_user": new_status,
		})
	})

	// Test Gemini Chat
	v1.POST("/test-chat", func(c *gin.Context) {
		var req gemini.ChatRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
			return
		}

		testUserID := "test@example.com"
		log.Printf("[TEST] Processing test chat - Message: '%s', ConversationID: '%s'", req.Message, req.ConversationID)

		response, err := geminiService.ProcessChat(c.Request.Context(), testUserID, req)
		if err != nil {
			log.Printf("[TEST] Error processing chat: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process chat"})
			return
		}

		c.JSON(http.StatusOK, response)
	})

	// Stripe
	stripeService := stripe.NewStripeService(database)
	logging.LogInfo("app", "Stripe service initialized", nil)

	// Azure Queue
	queueService, err := azurequeue.NewQueueService()
	if err != nil {
		logging.LogError("app", "queue_service_init", err, nil)
		log.Printf("Warning: Failed to initialize Azure Queue service: %v", err)
	} else {
		logging.LogInfo("app", "Azure Queue service initialized successfully", nil)
	}

	// API Routes
	api.SetupConversationRoutes(v1, database, geminiService)
	api.SetupUserRoutes(v1, database)
	api.SetupDashboardRoutes(v1, database)
	api.SetupStripeRoutes(v1, database, stripeService)
	api.SetupSubscriptionRoutes(v1, database)
	api.SetupPersonalSubscriptionRoutes(v1, database)

	if queueService != nil {
		api.SetupQueueRoutes(v1, queueService)
	}

	// Stripe webhook
	router.POST("/api/v1/stripe/webhook", func(c *gin.Context) {
		handler := api.NewStripeHandler(database, stripeService)
		handler.HandleWebhook(c)
	})

	// Health
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":      "healthy",
			"service":     "SubManager API",
			"version":     "v1.2.1",
			"timestamp":   time.Now().UTC(),
			"environment": "Azure Container Apps",
			"domain":      "api.subman.online",
		})
	})

	// CI/CD
	router.GET("/ci-cd", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "success",
			"message": "CI/CD pipeline deployed successfully(peterkigathi)!",
			"time":    time.Now().UTC(),
		})
	})

	// Start API Server
	logging.LogInfo("app", "All API routes configured including health check", nil)
	logging.LogInfo("app", "🚀 SubManager API v1.2.1 starting on port 9090 - Deployed via Azure Container Apps!", nil)
	log.Println("🚀 SubManager API v1.2.1 starting on port 9090 - Deployed via Azure Container Apps!")
	log.Println("🌐 Production URL: https://api.subman.online")

	router.Run("0.0.0.0:9090")
}
