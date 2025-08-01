package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ActionRequest struct {
	UserID    string `json:"userID"`
	ActionType string `json:"actionType"`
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

type Client struct {
	baseURL string
	client  *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) RecordAction(userID, actionType string, timestamp int64) error {
	req := ActionRequest{
		UserID:     userID,
		ActionType: actionType,
		Timestamp:  timestamp,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %v", err)
	}

	resp, err := c.client.Post(c.baseURL+"/action", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status: %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	fmt.Printf("✅ Action recorded: %s - %s (count: %.0f)\n", userID, actionType, result["count"])
	return nil
}

func (c *Client) GetActionCount(userID, actionType string) (*ActionCountResponse, error) {
	url := fmt.Sprintf("%s/action/count?userID=%s&actionType=%s", c.baseURL, userID, actionType)
	
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status: %d, body: %s", resp.StatusCode, string(body))
	}

	var result ActionCountResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return &result, nil
}

func (c *Client) GetUserStatus(userID string) (*UserStatusResponse, error) {
	url := fmt.Sprintf("%s/user/status?userID=%s", c.baseURL, userID)
	
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status: %d, body: %s", resp.StatusCode, string(body))
	}

	var result UserStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return &result, nil
}

func (c *Client) HealthCheck() error {
	resp, err := c.client.Get(c.baseURL + "/health")
	if err != nil {
		return fmt.Errorf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status: %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	fmt.Printf("✅ Health check: %s\n", result["status"])
	return nil
}

func main() {
	client := NewClient("http://localhost:8080")

	fmt.Println("🚀 User Activity Tracking Service Client")
	fmt.Println("=====================================")

	// Health check
	fmt.Println("\n1. Health Check:")
	if err := client.HealthCheck(); err != nil {
		fmt.Printf("❌ Health check failed: %v\n", err)
		return
	}

	// Test user actions
	userID := "user123"
	
	fmt.Println("\n2. Recording Actions:")
	
	// Record multiple actions
	actions := []struct {
		actionType string
		timestamp  int64
	}{
		{"login", time.Now().Unix()},
		{"view_page", time.Now().Unix()},
		{"click_button", time.Now().Unix()},
		{"login", time.Now().Unix()},
		{"view_page", time.Now().Unix()},
		{"click_button", time.Now().Unix()},
		{"login", time.Now().Unix()},
		{"view_page", time.Now().Unix()},
		{"click_button", time.Now().Unix()},
		{"login", time.Now().Unix()},
		{"view_page", time.Now().Unix()},
		{"click_button", time.Now().Unix()},
	}

	for _, action := range actions {
		if err := client.RecordAction(userID, action.actionType, action.timestamp); err != nil {
			fmt.Printf("❌ Failed to record action: %v\n", err)
		}
		time.Sleep(100 * time.Millisecond) // Small delay between requests
	}

	// Get action counts
	fmt.Println("\n3. Action Counts:")
	actionTypes := []string{"login", "view_page", "click_button"}
	
	for _, actionType := range actionTypes {
		count, err := client.GetActionCount(userID, actionType)
		if err != nil {
			fmt.Printf("❌ Failed to get count for %s: %v\n", actionType, err)
			continue
		}
		fmt.Printf("📊 %s: %d actions\n", actionType, count.Count)
	}

	// Get user status
	fmt.Println("\n4. User Status:")
	status, err := client.GetUserStatus(userID)
	if err != nil {
		fmt.Printf("❌ Failed to get user status: %v\n", err)
		return
	}
	
	statusEmoji := "🟢"
	if status.Status == "inactive" {
		statusEmoji = "🔴"
	}
	fmt.Printf("%s User %s is %s\n", statusEmoji, status.UserID, status.Status)

	fmt.Println("\n✅ All tests completed!")
} 