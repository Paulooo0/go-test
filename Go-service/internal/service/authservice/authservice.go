package authservice

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthTokens struct {
	AccessToken  string
	RefreshToken string
	CSRFToken    string
}

type AuthService struct {
	backendAPIURL string
	logger        *slog.Logger
	tokens        AuthTokens
	tokenMutex    sync.RWMutex
	tokenExpiry   time.Time
}

func NewAuthService(backendAPIURL string, logger *slog.Logger) *AuthService {
	return &AuthService{
		backendAPIURL: backendAPIURL,
		logger:        logger,
	}
}

func (as *AuthService) GetTokens(username, password string) (AuthTokens, error) {
	as.tokenMutex.Lock()
	defer as.tokenMutex.Unlock()

	// Return cached tokens if still valid
	if as.tokens.AccessToken != "" && time.Now().Before(as.tokenExpiry) {
		as.logger.Debug("using cached tokens")
		return as.tokens, nil
	}

	tokens, expiry, err := as.login(username, password)
	if err != nil {
		return AuthTokens{}, err
	}

	// Cache tokens with 1 minute buffer before expiry
	as.tokens = tokens
	as.tokenExpiry = expiry.Add(-time.Minute)

	return tokens, nil
}

// GetToken returns just the access token for backward compatibility
func (as *AuthService) GetToken(username, password string) (string, error) {
	tokens, err := as.GetTokens(username, password)
	return tokens.AccessToken, err
}

func (as *AuthService) login(username, password string) (AuthTokens, time.Time, error) {
	url := fmt.Sprintf("%s/api/v1/auth/login", as.backendAPIURL)

	payload := LoginRequest{
		Username: username,
		Password: password,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		as.logger.Error("failed to marshal login request", "error", err)
		return AuthTokens{}, time.Time{}, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		as.logger.Error("failed to create login request", "error", err)
		return AuthTokens{}, time.Time{}, err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		as.logger.Error("failed to send login request", "url", url, "error", err)
		return AuthTokens{}, time.Time{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		as.logger.Error("login failed", "statusCode", resp.StatusCode)
		return AuthTokens{}, time.Time{}, fmt.Errorf("login failed with status %d", resp.StatusCode)
	}

	// Extract tokens from Set-Cookie headers
	accessToken := extractToken(resp, "accessToken")
	refreshToken := extractToken(resp, "refreshToken")
	csrfToken := extractToken(resp, "csrfToken")

	if accessToken == "" {
		as.logger.Error("no access token found in login response")
		return AuthTokens{}, time.Time{}, fmt.Errorf("no access token in response")
	}

	if refreshToken == "" {
		as.logger.Error("no refresh token found in login response")
		return AuthTokens{}, time.Time{}, fmt.Errorf("no refresh token in response")
	}

	if csrfToken == "" {
		as.logger.Warn("no CSRF token found in login response")
	}

	// Default to 15 minutes (900000 ms based on .env)
	expiry := time.Now().Add(15 * time.Minute)

	as.logger.Info("successfully logged in", "username", username)
	return AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		CSRFToken:    csrfToken,
	}, expiry, nil
}

func extractToken(resp *http.Response, tokenName string) string {
	for _, cookie := range resp.Cookies() {
		if cookie.Name == tokenName && cookie.Value != "" {
			return cookie.Value
		}
	}
	return ""
}

