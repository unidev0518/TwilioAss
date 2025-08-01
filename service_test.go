package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestService(t *testing.T) (*Service, *miniredis.Miniredis, func()) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}

	service := NewService(mr.Addr(), 10, 24*time.Hour)

	cleanup := func() {
		mr.Close()
	}

	return service, mr, cleanup
}

func TestRecordAction(t *testing.T) {
	service, mr, cleanup := setupTestService(t)
	defer cleanup()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/action", service.RecordAction)

	// Test valid action
	reqBody := ActionRequest{
		UserID:     "testuser",
		ActionType: "login",
		Timestamp:  time.Now().Unix(),
	}

	jsonData, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/action", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Action recorded successfully", response["message"])

	// Verify Redis key was created
	key := "action:testuser:login"
	val, err := mr.Get(key)
	assert.NoError(t, err)
	assert.Equal(t, "1", val)

	// Test invalid request
	req = httptest.NewRequest("POST", "/action", bytes.NewBuffer([]byte(`{"invalid": "json"`)))
	req.Header.Set("Content-Type", "application/json")

	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetActionCount(t *testing.T) {
	service, mr, cleanup := setupTestService(t)
	defer cleanup()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/action/count", service.GetActionCount)

	// Set up test data in Redis
	key := "action:testuser:login"
	mr.Set(key, "5")

	// Test valid request
	req := httptest.NewRequest("GET", "/action/count?userID=testuser&actionType=login", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response ActionCountResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "testuser", response.UserID)
	assert.Equal(t, "login", response.ActionType)
	assert.Equal(t, int64(5), response.Count)

	// Test missing parameters
	req = httptest.NewRequest("GET", "/action/count?userID=testuser", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	// Test non-existent action
	req = httptest.NewRequest("GET", "/action/count?userID=testuser&actionType=nonexistent", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), response.Count)
}

func TestGetUserStatus(t *testing.T) {
	service, mr, cleanup := setupTestService(t)
	defer cleanup()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/user/status", service.GetUserStatus)

	// Set up test data - user with 15 total actions (should be active)
	mr.Set("action:testuser:login", "5")
	mr.Set("action:testuser:view_page", "7")
	mr.Set("action:testuser:click_button", "3")

	// Test active user
	req := httptest.NewRequest("GET", "/user/status?userID=testuser", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response UserStatusResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "testuser", response.UserID)
	assert.Equal(t, "active", response.Status)

	// Test inactive user
	mr.Del("action:testuser:login")
	mr.Del("action:testuser:view_page")
	mr.Del("action:testuser:click_button")

	req = httptest.NewRequest("GET", "/user/status?userID=testuser", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "inactive", response.Status)

	// Test missing userID
	req = httptest.NewRequest("GET", "/user/status", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHealthCheck(t *testing.T) {
	service, _, cleanup := setupTestService(t)
	defer cleanup()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/health", service.HealthCheck)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "healthy", response["status"])
}

func TestServiceIntegration(t *testing.T) {
	service, _, cleanup := setupTestService(t)
	defer cleanup()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/action", service.RecordAction)
	r.GET("/action/count", service.GetActionCount)
	r.GET("/user/status", service.GetUserStatus)

	// Record multiple actions
	actions := []ActionRequest{
		{UserID: "user1", ActionType: "login", Timestamp: time.Now().Unix()},
		{UserID: "user1", ActionType: "view_page", Timestamp: time.Now().Unix()},
		{UserID: "user1", ActionType: "login", Timestamp: time.Now().Unix()},
		{UserID: "user1", ActionType: "click_button", Timestamp: time.Now().Unix()},
	}

	for _, action := range actions {
		jsonData, _ := json.Marshal(action)
		req := httptest.NewRequest("POST", "/action", bytes.NewBuffer(jsonData))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	// Check action counts
	req := httptest.NewRequest("GET", "/action/count?userID=user1&actionType=login", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var countResponse ActionCountResponse
	err := json.Unmarshal(w.Body.Bytes(), &countResponse)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), countResponse.Count)

	// Check user status (should be inactive with only 4 actions, threshold is 10)
	req = httptest.NewRequest("GET", "/user/status?userID=user1", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var statusResponse UserStatusResponse
	err = json.Unmarshal(w.Body.Bytes(), &statusResponse)
	assert.NoError(t, err)
	assert.Equal(t, "inactive", statusResponse.Status)

	// Add more actions to make user active
	for i := 0; i < 10; i++ {
		action := ActionRequest{UserID: "user1", ActionType: "view_page", Timestamp: time.Now().Unix()}
		jsonData, _ := json.Marshal(action)
		req := httptest.NewRequest("POST", "/action", bytes.NewBuffer(jsonData))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	// Check user status again (should be active now)
	req = httptest.NewRequest("GET", "/user/status?userID=user1", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	err = json.Unmarshal(w.Body.Bytes(), &statusResponse)
	assert.NoError(t, err)
	assert.Equal(t, "active", statusResponse.Status)
}
