package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

type ActionRequest struct {
	UserID    string `json:"userID" binding:"required"`
	ActionType string `json:"actionType" binding:"required"`
	Timestamp int64  `json:"timestamp"`
}

type ActionCountResponse struct {
	UserID    string `json:"userID"`
	ActionType string `json:"actionType"`
	Count     int64  `json:"count"`
}

type UserStatusResponse struct {
	UserID string `json:"userID"`
	Status string `json:"status"`
}

type Service struct {
	redisClient *redis.Client
	ctx         context.Context
	activeThreshold int64
	timeWindow     time.Duration
}

func NewService(redisAddr string, activeThreshold int64, timeWindow time.Duration) *Service {
	client := redis.NewClient(&redis.Options{
		Addr: redisAddr,
		DB:   0,
	})

	return &Service{
		redisClient:     client,
		ctx:            context.Background(),
		activeThreshold: activeThreshold,
		timeWindow:     timeWindow,
	}
}

func (s *Service) RecordAction(c *gin.Context) {
	var req ActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Use current timestamp if not provided
	if req.Timestamp == 0 {
		req.Timestamp = time.Now().Unix()
	}

	// Create Redis key with TTL
	key := fmt.Sprintf("action:%s:%s", req.UserID, req.ActionType)
	
	// Increment counter and set TTL
	pipe := s.redisClient.Pipeline()
	incr := pipe.Incr(s.ctx, key)
	pipe.Expire(s.ctx, key, s.timeWindow)
	
	_, err := pipe.Exec(s.ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record action"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Action recorded successfully",
		"count":   incr.Val(),
	})
}

func (s *Service) GetActionCount(c *gin.Context) {
	userID := c.Query("userID")
	actionType := c.Query("actionType")

	if userID == "" || actionType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userID and actionType are required"})
		return
	}

	key := fmt.Sprintf("action:%s:%s", userID, actionType)
	count, err := s.redisClient.Get(s.ctx, key).Int64()
	if err == redis.Nil {
		count = 0
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get action count"})
		return
	}

	response := ActionCountResponse{
		UserID:     userID,
		ActionType: actionType,
		Count:      count,
	}

	c.JSON(http.StatusOK, response)
}

func (s *Service) GetUserStatus(c *gin.Context) {
	userID := c.Query("userID")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userID is required"})
		return
	}

	// Get all action keys for this user
	pattern := fmt.Sprintf("action:%s:*", userID)
	keys, err := s.redisClient.Keys(s.ctx, pattern).Result()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user actions"})
		return
	}

	var totalCount int64
	for _, key := range keys {
		count, err := s.redisClient.Get(s.ctx, key).Int64()
		if err == redis.Nil {
			continue
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get action count"})
			return
		}
		totalCount += count
	}

	status := "inactive"
	if totalCount > s.activeThreshold {
		status = "active"
	}

	response := UserStatusResponse{
		UserID: userID,
		Status: status,
	}

	c.JSON(http.StatusOK, response)
}

func (s *Service) HealthCheck(c *gin.Context) {
	_, err := s.redisClient.Ping(s.ctx).Result()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func main() {
	// Configuration
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	activeThreshold := int64(getEnvAsInt("ACTIVE_THRESHOLD", 10))
	timeWindow := time.Duration(getEnvAsInt("TIME_WINDOW_HOURS", 24)) * time.Hour

	// Initialize service
	service := NewService(redisAddr, activeThreshold, timeWindow)

	// Setup router
	r := gin.Default()
	
	// Routes
	r.POST("/action", service.RecordAction)
	r.GET("/action/count", service.GetActionCount)
	r.GET("/user/status", service.GetUserStatus)
	r.GET("/health", service.HealthCheck)

	// Start server
	port := getEnv("PORT", "8080")
	log.Printf("Starting server on port %s", port)
	log.Fatal(r.Run(":" + port))
}

func getEnv(key, defaultValue string) string {
	if value := getEnvVar(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := getEnvVar(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvVar(key string) string {
	// In a real application, you'd use os.Getenv(key)
	// For this demo, we'll return empty string to use defaults
	return ""
} 