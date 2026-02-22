package hfhub

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const defaultBaseURL = "https://huggingface.co/api"

// ==========================================
// 1. LOGIN APIs
// ==========================================

func getHFTokenPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, ".cache", "huggingface", "token"), nil
}

// Login mimics `huggingface_hub.login()` by saving the token to the local cache.
func Login(token string) error {
	tokenPath, err := getHFTokenPath()
	if err != nil {
		return err
	}
	err = os.MkdirAll(filepath.Dir(tokenPath), 0755)
	if err != nil {
		return err
	}
	return os.WriteFile(tokenPath, []byte(strings.TrimSpace(token)), 0600)
}

// Logout mimics `huggingface_hub.logout()` by removing the local cached token.
func Logout() error {
	tokenPath, err := getHFTokenPath()
	if err != nil {
		return err
	}
	err = os.Remove(tokenPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// ==========================================
// 2. SPACE APIs (Client Implementation)
// ==========================================

type Client struct {
	Token      string
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a new API client. If token is empty, it attempts to read the local cache.
func NewClient(token string) *Client {
	if token == "" {
		if tokenPath, err := getHFTokenPath(); err == nil {
			if b, err := os.ReadFile(tokenPath); err == nil {
				token = strings.TrimSpace(string(b))
			}
		}
	}
	return &Client{
		Token:      token,
		BaseURL:    defaultBaseURL,
		HTTPClient: &http.Client{},
	}
}

func (c *Client) doRequest(method, endpoint string, body interface{}) ([]byte, error) {
	url := fmt.Sprintf("%s/%s", c.BaseURL, endpoint)

	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, err
	}

	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API Error %d: %s", resp.StatusCode, string(respBytes))
	}

	return respBytes, nil
}

// CreateSpace creates a new Space repository on Hugging Face.
// repoID can be just the name "my-space" or "org-name/my-space".
func (c *Client) CreateSpace(repoID string, sdk string, private bool) (map[string]interface{}, error) {
	// If repoID contains a '/', the part before it is the organization/user namespace
	name := repoID
	organization := ""
	if parts := strings.Split(repoID, "/"); len(parts) == 2 {
		organization = parts[0]
		name = parts[1]
	}

	payload := CreateSpaceRequest{
		Name:    name,
		Type:    "space",
		SDK:     sdk,
		Private: private,
	}

	endpoint := "repos/create"
	// If creating under an organization, the API usually expects a query param or specific path
	// but the standard 'name' field in the JSON body handles basic creation.
	if organization != "" {
		endpoint = fmt.Sprintf("repos/create?organization=%s", organization)
	}

	resp, err := c.doRequest(http.MethodPost, endpoint, payload)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	err = json.Unmarshal(resp, &result)
	return result, err
}

// GetSpaceRuntime returns the current state and hardware of a Space.
func (c *Client) GetSpaceRuntime(repoID string) (map[string]interface{}, error) {
	endpoint := fmt.Sprintf("spaces/%s/runtime", repoID)
	resp, err := c.doRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	err = json.Unmarshal(resp, &result)
	return result, err
}

// RequestSpaceHardware changes the underlying compute hardware of a Space.
func (c *Client) RequestSpaceHardware(repoID, hardware string) error {
	endpoint := fmt.Sprintf("spaces/%s/hardware", repoID)
	payload := map[string]string{"flavor": hardware}
	_, err := c.doRequest(http.MethodPost, endpoint, payload)
	return err
}

// RequestSpaceStorage requests persistent storage for the Space.
func (c *Client) RequestSpaceStorage(repoID, storageTier string) error {
	endpoint := fmt.Sprintf("spaces/%s/storage", repoID)
	payload := map[string]string{"tier": storageTier}
	_, err := c.doRequest(http.MethodPost, endpoint, payload)
	return err
}

// AddSpaceSecret injects a secure secret into the space.
func (c *Client) AddSpaceSecret(repoID, key, value string) error {
	endpoint := fmt.Sprintf("spaces/%s/secrets", repoID)
	payload := map[string]string{"key": key, "value": value}
	_, err := c.doRequest(http.MethodPost, endpoint, payload)
	return err
}

// DeleteSpaceSecret removes a previously configured secret.
func (c *Client) DeleteSpaceSecret(repoID, key string) error {
	endpoint := fmt.Sprintf("spaces/%s/secrets/%s", repoID, key)
	_, err := c.doRequest(http.MethodDelete, endpoint, nil)
	return err
}

// AddSpaceVariable sets a public environment variable.
func (c *Client) AddSpaceVariable(repoID, key, value string) error {
	endpoint := fmt.Sprintf("spaces/%s/variables", repoID)
	payload := map[string]string{"key": key, "value": value}
	_, err := c.doRequest(http.MethodPost, endpoint, payload)
	return err
}

// DeleteSpaceVariable removes a public environment variable.
func (c *Client) DeleteSpaceVariable(repoID, key string) error {
	endpoint := fmt.Sprintf("spaces/%s/variables/%s", repoID, key)
	_, err := c.doRequest(http.MethodDelete, endpoint, nil)
	return err
}

// RestartSpace reboots the space and forces a rebuild if applicable.
func (c *Client) RestartSpace(repoID string) error {
	endpoint := fmt.Sprintf("spaces/%s/restart", repoID)
	_, err := c.doRequest(http.MethodPost, endpoint, nil)
	return err
}

// PauseSpace pauses a currently running Space.
func (c *Client) PauseSpace(repoID string) error {
	endpoint := fmt.Sprintf("spaces/%s/pause", repoID)
	_, err := c.doRequest(http.MethodPost, endpoint, nil)
	return err
}

// SetSpaceSleepTime sets the timeout in seconds before the space shuts down.
func (c *Client) SetSpaceSleepTime(repoID string, sleepTimeSeconds int) error {
	endpoint := fmt.Sprintf("spaces/%s/sleeptime", repoID)
	payload := map[string]int{"sleep_time": sleepTimeSeconds}
	_, err := c.doRequest(http.MethodPost, endpoint, payload)
	return err
}
