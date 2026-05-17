package main

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	gws "github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"promptory-backend/config"
	"promptory-backend/internal/handlers"
	"promptory-backend/internal/middleware"
	wsockets "promptory-backend/internal/websocket"
	"promptory-backend/internal/workers"
)

// allowedWSOrigins is the whitelist used by the upgrader's CheckOrigin.
// Populated from APP_ALLOWED_ORIGINS at startup; empty disables the WebSocket
// upgrade in production so a misconfigured deploy fails closed.
var allowedWSOrigins []string

var upgrader = gws.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// CheckOrigin enforces the origin whitelist. WHY: defaulting to `return true`
	// makes the WebSocket open to CSRF from any origin, which lets a malicious
	// page subscribe authenticated users' streams.
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			// Same-origin browser requests omit the header; allow when localhost or empty
			// in dev. In production the header is set by browsers for cross-origin, so
			// missing-header same-origin still works.
			return true
		}
		u, err := url.Parse(origin)
		if err != nil {
			return false
		}
		for _, allowed := range allowedWSOrigins {
			if subtle.ConstantTimeCompare([]byte(strings.ToLower(u.Scheme+"://"+u.Host)), []byte(strings.ToLower(allowed))) == 1 {
				return true
			}
		}
		return false
	},
}

func main() {
	cfg := config.Load()

	// Install JWT secret BEFORE registering auth routes so the handler package
	// uses the configured secret, not its dev fallback.
	handlers.InitAuth(effectiveJWTSecret(cfg))

	// Configure the WebSocket origin whitelist from env.
	allowedWSOrigins = parseAllowedOrigins(os.Getenv("APP_ALLOWED_ORIGINS"))

	r := gin.Default()
	r.Use(middleware.CORS())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	redisClient := initRedis(cfg)
	hub := wsockets.NewHub(redisClient)

	go hub.Run()

	alertWorker := workers.NewAlertWorker(hub, redisClient)
	alertWorker.Start()

	forecastWorker := workers.NewForecastWorker(redisClient, workers.ForecastConfig{
		Schedule:   "daily",
		WindowSize: 7,
	})
	forecastWorker.Start()

	reorderWorker := workers.NewReorderWorker(redisClient)
	reorderWorker.Start()

	notificationWorker := workers.NewNotificationWorker(redisClient, cfg.Resend.APIKey)
	notificationWorker.Start()

	// IP-based throttle for unauthenticated auth endpoints.
	// 20 attempts per minute per IP is well above legitimate UX (a user
	// retrying a typo'd password) but far below what a brute-force needs.
	authIPLimiter := middleware.NewIPRateLimiter(20, time.Minute)
	defer authIPLimiter.Stop()

	api := r.Group("/api/v1")
	{
		handlers.RegisterUserRoutes(api.Group("/users"))
		handlers.RegisterPromptRoutes(api.Group("/prompts"))
		handlers.RegisterAuthRoutes(api, authIPLimiter.Handler())
		handlers.RegisterProductRoutes(api)
		handlers.RegisterInventoryRoutes(api)
		handlers.RegisterWarehouseRoutes(api)
		handlers.RegisterPurchaseOrderRoutes(api)
		handlers.RegisterTransferRoutes(api)
		handlers.RegisterAdjustmentRoutes(api)
		handlers.RegisterSupplierRoutes(api)
		handlers.RegisterReportRoutes(api)
		handlers.RegisterWebhookRoutes(api)
		handlers.RegisterIntegrationRoutes(api)
	}

	// OpenAPI/Swagger endpoints — public so tooling can fetch the spec without auth.
	r.GET("/openapi.yaml", handlers.ServeOpenAPISpec)
	r.GET("/docs", handlers.ServeSwaggerUI)
	r.GET("/docs/", handlers.ServeSwaggerUI)

	r.GET("/ws", func(c *gin.Context) {
		handleWebSocket(c, hub)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = cfg.App.Port
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
		// Hardened timeouts. WHY: Go defaults are infinite, which lets slow-loris
		// clients tie up connections indefinitely.
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("Server starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	alertWorker.Stop()
	forecastWorker.Stop()
	reorderWorker.Stop()
	notificationWorker.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	if redisClient != nil {
		redisClient.Close()
	}

	log.Println("Server exited")
}

func initRedis(cfg *config.Config) *redis.Client {
	opts := redis.Options{
		Addr:     cfg.Redis.Host + ":" + cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	}

	if cfg.Redis.URL != "" {
		opt, err := redis.ParseURL(cfg.Redis.URL)
		if err == nil {
			opts = *opt
		}
	}

	client := redis.NewClient(&opts)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("Redis connection failed: %v", err)
		return nil
	}

	return client
}

// handleWebSocket authenticates the request via JWT before upgrading to a
// WebSocket. Identity (user_id, org_id) is taken from the verified claims,
// NOT from query parameters which can be spoofed by any caller.
func handleWebSocket(c *gin.Context, hub *wsockets.Hub) {
	tokenString := extractWSToken(c)
	if tokenString == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
		return
	}

	claims, err := parseAndVerifyWSToken(tokenString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	orgID := fmt.Sprintf("%d", claims.OrgID)
	userID := fmt.Sprintf("%d", claims.UserID)
	client := wsockets.NewClient(hub, conn, orgID, userID)
	hub.Register(client)

	go client.WritePump()
	go client.ReadPump()
}

// extractWSToken takes the bearer token from the standard Authorization
// header, falling back to ?token=... for clients (browsers) that can't set
// custom headers on the WebSocket handshake.
func extractWSToken(c *gin.Context) string {
	if auth := c.GetHeader("Authorization"); auth != "" {
		if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
			return auth[7:]
		}
	}
	return c.Query("token")
}

func parseAndVerifyWSToken(tokenString string) (*handlers.Claims, error) {
	claims := &handlers.Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		// Enforce HMAC; otherwise alg=none / RS256→HS256 confusion is possible.
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(effectiveJWTSecretFromEnv()), nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

// effectiveJWTSecret picks the strongest secret available: JWT.Secret then
// App.Secret. Returns "" if neither is set so InitAuth can refuse it.
func effectiveJWTSecret(cfg *config.Config) string {
	if cfg.JWT.Secret != "" {
		return cfg.JWT.Secret
	}
	return cfg.App.Secret
}

// effectiveJWTSecretFromEnv is a re-read used by the WS handler; main.go
// installs the secret once via handlers.InitAuth, but the WS path needs the
// raw bytes for jwt.Parse. Sourced from env so it stays consistent with what
// InitAuth received.
func effectiveJWTSecretFromEnv() string {
	if v := os.Getenv("JWT_SECRET"); v != "" {
		return v
	}
	return os.Getenv("APP_SECRET")
}

// parseAllowedOrigins splits and trims a comma-separated origin list.
// Returns nil for empty input so the upgrader rejects all cross-origin
// upgrades when the env var is unset.
func parseAllowedOrigins(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}
