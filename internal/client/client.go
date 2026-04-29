package client

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type Client struct {
	host           string
	integrationKey string
	secretKey      string
	httpClient     *http.Client
}

type APIResponse struct {
	Stat          string          `json:"stat"`
	Response      json.RawMessage `json:"response"`
	Metadata      *Metadata       `json:"metadata,omitempty"`
	Message       string          `json:"message,omitempty"`
	MessageDetail string          `json:"message_detail,omitempty"`
}

type Metadata struct {
	NextOffset   *int `json:"next_offset,omitempty"`
	TotalObjects *int `json:"total_objects,omitempty"`
}

type User struct {
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Email     string `json:"email,omitempty"`
	RealName  string `json:"realname,omitempty"`
	Status    string `json:"status,omitempty"`
	Notes     string `json:"notes,omitempty"`
	FirstName string `json:"firstname,omitempty"`
	LastName  string `json:"lastname,omitempty"`
}

type Group struct {
	GroupID     string `json:"group_id"`
	Name        string `json:"name"`
	Description string `json:"desc,omitempty"`
	Status      string `json:"status,omitempty"`
}

type Admin struct {
	AdminID string `json:"admin_id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone,omitempty"`
	Role    string `json:"role,omitempty"`
	Status  string `json:"status,omitempty"`
}

type Integration struct {
	IntegrationKey string `json:"integration_key"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Notes          string `json:"notes,omitempty"`
	SecretKey      string `json:"secret_key,omitempty"`
}

func NewClient(host, integrationKey, secretKey string) *Client {
	return &Client{
		host:           host,
		integrationKey: integrationKey,
		secretKey:      secretKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) sign(method, path string, params url.Values, dateStr string) string {
	canonParams := canonicalizeParams(params)
	canon := strings.Join([]string{dateStr, strings.ToUpper(method), strings.ToLower(c.host), path, canonParams}, "\n")
	mac := hmac.New(sha1.New, []byte(c.secretKey))
	mac.Write([]byte(canon))
	return hex.EncodeToString(mac.Sum(nil))
}

func canonicalizeParams(params url.Values) string {
	if params == nil {
		return ""
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		vals := params[k]
		sort.Strings(vals)
		for _, v := range vals {
			parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(v))
		}
	}
	return strings.Join(parts, "&")
}

func (c *Client) DoRequest(ctx context.Context, method, path string, params url.Values) (json.RawMessage, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}

		result, retryable, err := c.doRequestOnce(ctx, method, path, params)
		if err == nil {
			return result, nil
		}
		lastErr = err
		if !retryable {
			return nil, err
		}
	}
	return nil, lastErr
}

func (c *Client) doRequestOnce(ctx context.Context, method, path string, params url.Values) (json.RawMessage, bool, error) {
	dateStr := time.Now().UTC().Format(time.RFC1123Z)
	sig := c.sign(method, path, params, dateStr)
	auth := base64.StdEncoding.EncodeToString([]byte(c.integrationKey + ":" + sig))

	reqURL := fmt.Sprintf("https://%s%s", c.host, path)

	var body io.Reader
	if method == http.MethodGet {
		if len(params) > 0 {
			reqURL += "?" + params.Encode()
		}
	} else {
		if params != nil {
			body = strings.NewReader(params.Encode())
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, body)
	if err != nil {
		return nil, false, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Date", dateStr)
	if method != http.MethodGet && method != http.MethodDelete {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 429 {
		return nil, true, fmt.Errorf("rate limited (HTTP 429)")
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, false, fmt.Errorf("reading response: %w", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, false, fmt.Errorf("decoding response (status %d, body: %s): %w", resp.StatusCode, string(respBody), err)
	}

	if apiResp.Stat != "OK" {
		return nil, false, fmt.Errorf("API error: %s (%s)", apiResp.Message, apiResp.MessageDetail)
	}

	return apiResp.Response, false, nil
}

func (c *Client) doListAll(ctx context.Context, path string, params url.Values) ([]json.RawMessage, error) {
	if params == nil {
		params = url.Values{}
	}
	params.Set("limit", "300")
	offset := 0
	var allItems []json.RawMessage

	for {
		params.Set("offset", fmt.Sprintf("%d", offset))
		result, err := c.DoRequest(ctx, http.MethodGet, path, params)
		if err != nil {
			return nil, err
		}

		var items []json.RawMessage
		if err := json.Unmarshal(result, &items); err != nil {
			return nil, fmt.Errorf("decoding list response: %w", err)
		}
		allItems = append(allItems, items...)

		if len(items) < 300 {
			break
		}
		offset += len(items)
	}

	return allItems, nil
}

// --- Users ---

func (c *Client) GetUser(ctx context.Context, userID string) (*User, error) {
	result, err := c.DoRequest(ctx, http.MethodGet, fmt.Sprintf("/admin/v1/users/%s", userID), nil)
	if err != nil {
		return nil, err
	}
	var user User
	if err := json.Unmarshal(result, &user); err != nil {
		return nil, fmt.Errorf("decoding user: %w", err)
	}
	return &user, nil
}

func (c *Client) ListUsers(ctx context.Context) ([]User, error) {
	items, err := c.doListAll(ctx, "/admin/v1/users", nil)
	if err != nil {
		return nil, err
	}
	users := make([]User, 0, len(items))
	for _, item := range items {
		var u User
		if err := json.Unmarshal(item, &u); err != nil {
			return nil, fmt.Errorf("decoding user: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

func (c *Client) CreateUser(ctx context.Context, params url.Values) (*User, error) {
	result, err := c.DoRequest(ctx, http.MethodPost, "/admin/v1/users", params)
	if err != nil {
		return nil, err
	}
	var user User
	if err := json.Unmarshal(result, &user); err != nil {
		return nil, fmt.Errorf("decoding user: %w", err)
	}
	return &user, nil
}

func (c *Client) UpdateUser(ctx context.Context, userID string, params url.Values) (*User, error) {
	result, err := c.DoRequest(ctx, http.MethodPost, fmt.Sprintf("/admin/v1/users/%s", userID), params)
	if err != nil {
		return nil, err
	}
	var user User
	if err := json.Unmarshal(result, &user); err != nil {
		return nil, fmt.Errorf("decoding user: %w", err)
	}
	return &user, nil
}

func (c *Client) DeleteUser(ctx context.Context, userID string) error {
	_, err := c.DoRequest(ctx, http.MethodDelete, fmt.Sprintf("/admin/v1/users/%s", userID), nil)
	return err
}

// --- Groups ---

func (c *Client) GetGroup(ctx context.Context, groupID string) (*Group, error) {
	result, err := c.DoRequest(ctx, http.MethodGet, fmt.Sprintf("/admin/v1/groups/%s", groupID), nil)
	if err != nil {
		return nil, err
	}
	var group Group
	if err := json.Unmarshal(result, &group); err != nil {
		return nil, fmt.Errorf("decoding group: %w", err)
	}
	return &group, nil
}

func (c *Client) ListGroups(ctx context.Context) ([]Group, error) {
	items, err := c.doListAll(ctx, "/admin/v1/groups", nil)
	if err != nil {
		return nil, err
	}
	groups := make([]Group, 0, len(items))
	for _, item := range items {
		var g Group
		if err := json.Unmarshal(item, &g); err != nil {
			return nil, fmt.Errorf("decoding group: %w", err)
		}
		groups = append(groups, g)
	}
	return groups, nil
}

func (c *Client) CreateGroup(ctx context.Context, params url.Values) (*Group, error) {
	result, err := c.DoRequest(ctx, http.MethodPost, "/admin/v1/groups", params)
	if err != nil {
		return nil, err
	}
	var group Group
	if err := json.Unmarshal(result, &group); err != nil {
		return nil, fmt.Errorf("decoding group: %w", err)
	}
	return &group, nil
}

func (c *Client) UpdateGroup(ctx context.Context, groupID string, params url.Values) (*Group, error) {
	result, err := c.DoRequest(ctx, http.MethodPost, fmt.Sprintf("/admin/v1/groups/%s", groupID), params)
	if err != nil {
		return nil, err
	}
	var group Group
	if err := json.Unmarshal(result, &group); err != nil {
		return nil, fmt.Errorf("decoding group: %w", err)
	}
	return &group, nil
}

func (c *Client) DeleteGroup(ctx context.Context, groupID string) error {
	_, err := c.DoRequest(ctx, http.MethodDelete, fmt.Sprintf("/admin/v1/groups/%s", groupID), nil)
	return err
}

// --- Admins ---

func (c *Client) GetAdmin(ctx context.Context, adminID string) (*Admin, error) {
	result, err := c.DoRequest(ctx, http.MethodGet, fmt.Sprintf("/admin/v1/admins/%s", adminID), nil)
	if err != nil {
		return nil, err
	}
	var admin Admin
	if err := json.Unmarshal(result, &admin); err != nil {
		return nil, fmt.Errorf("decoding admin: %w", err)
	}
	return &admin, nil
}

func (c *Client) CreateAdmin(ctx context.Context, params url.Values) (*Admin, error) {
	result, err := c.DoRequest(ctx, http.MethodPost, "/admin/v1/admins", params)
	if err != nil {
		return nil, err
	}
	var admin Admin
	if err := json.Unmarshal(result, &admin); err != nil {
		return nil, fmt.Errorf("decoding admin: %w", err)
	}
	return &admin, nil
}

func (c *Client) UpdateAdmin(ctx context.Context, adminID string, params url.Values) (*Admin, error) {
	result, err := c.DoRequest(ctx, http.MethodPost, fmt.Sprintf("/admin/v1/admins/%s", adminID), params)
	if err != nil {
		return nil, err
	}
	var admin Admin
	if err := json.Unmarshal(result, &admin); err != nil {
		return nil, fmt.Errorf("decoding admin: %w", err)
	}
	return &admin, nil
}

func (c *Client) DeleteAdmin(ctx context.Context, adminID string) error {
	_, err := c.DoRequest(ctx, http.MethodDelete, fmt.Sprintf("/admin/v1/admins/%s", adminID), nil)
	return err
}

// --- Integrations ---

func (c *Client) GetIntegration(ctx context.Context, integrationKey string) (*Integration, error) {
	result, err := c.DoRequest(ctx, http.MethodGet, fmt.Sprintf("/admin/v1/integrations/%s", integrationKey), nil)
	if err != nil {
		return nil, err
	}
	var integration Integration
	if err := json.Unmarshal(result, &integration); err != nil {
		return nil, fmt.Errorf("decoding integration: %w", err)
	}
	return &integration, nil
}

func (c *Client) CreateIntegration(ctx context.Context, params url.Values) (*Integration, error) {
	result, err := c.DoRequest(ctx, http.MethodPost, "/admin/v1/integrations", params)
	if err != nil {
		return nil, err
	}
	var integration Integration
	if err := json.Unmarshal(result, &integration); err != nil {
		return nil, fmt.Errorf("decoding integration: %w", err)
	}
	return &integration, nil
}

func (c *Client) UpdateIntegration(ctx context.Context, integrationKey string, params url.Values) (*Integration, error) {
	result, err := c.DoRequest(ctx, http.MethodPost, fmt.Sprintf("/admin/v1/integrations/%s", integrationKey), params)
	if err != nil {
		return nil, err
	}
	var integration Integration
	if err := json.Unmarshal(result, &integration); err != nil {
		return nil, fmt.Errorf("decoding integration: %w", err)
	}
	return &integration, nil
}

func (c *Client) DeleteIntegration(ctx context.Context, integrationKey string) error {
	_, err := c.DoRequest(ctx, http.MethodDelete, fmt.Sprintf("/admin/v1/integrations/%s", integrationKey), nil)
	return err
}

// --- User-Group Associations ---

func (c *Client) AssociateUserGroup(ctx context.Context, userID, groupID string) error {
	params := url.Values{"group_id": {groupID}}
	_, err := c.DoRequest(ctx, http.MethodPost, fmt.Sprintf("/admin/v1/users/%s/groups", userID), params)
	return err
}

func (c *Client) DisassociateUserGroup(ctx context.Context, userID, groupID string) error {
	_, err := c.DoRequest(ctx, http.MethodDelete, fmt.Sprintf("/admin/v1/users/%s/groups/%s", userID, groupID), nil)
	return err
}

func (c *Client) GetUserGroups(ctx context.Context, userID string) ([]Group, error) {
	items, err := c.doListAll(ctx, fmt.Sprintf("/admin/v1/users/%s/groups", userID), nil)
	if err != nil {
		return nil, err
	}
	groups := make([]Group, 0, len(items))
	for _, item := range items {
		var g Group
		if err := json.Unmarshal(item, &g); err != nil {
			return nil, fmt.Errorf("decoding group: %w", err)
		}
		groups = append(groups, g)
	}
	return groups, nil
}
