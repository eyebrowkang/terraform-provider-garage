// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	defaultTimeout = 30 * time.Second
)

// Client is a minimal Garage admin API client.
type Client struct {
	baseURL   *url.URL
	token     string
	http      *http.Client
	userAgent string
}

// Config configures the Garage admin API client.
type Config struct {
	Endpoint  string
	Token     string
	Insecure  bool
	Timeout   time.Duration
	UserAgent string
}

// New creates a new API client.
func New(cfg Config) (*Client, error) {
	if cfg.Endpoint == "" {
		return nil, fmt.Errorf("endpoint is required")
	}
	if cfg.Token == "" {
		return nil, fmt.Errorf("token is required")
	}

	baseURL, err := url.Parse(cfg.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint: %w", err)
	}
	if baseURL.Scheme == "" {
		return nil, fmt.Errorf("endpoint must include scheme, e.g. https://example.com")
	}

	baseTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("default transport is %T, expected *http.Transport", http.DefaultTransport)
	}
	transport := baseTransport.Clone()
	if cfg.Insecure {
		if transport.TLSClientConfig == nil {
			transport.TLSClientConfig = &tls.Config{}
		}
		transport.TLSClientConfig.InsecureSkipVerify = true
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   defaultTimeout,
	}
	if cfg.Timeout > 0 {
		httpClient.Timeout = cfg.Timeout
	}

	return &Client{
		baseURL:   baseURL,
		token:     cfg.Token,
		http:      httpClient,
		userAgent: cfg.UserAgent,
	}, nil
}

func (c *Client) GetKeyInfo(ctx context.Context, id string, search string, showSecret bool) (*KeyInfo, error) {
	query := url.Values{}
	if id != "" {
		query.Set("id", id)
	}
	if search != "" {
		query.Set("search", search)
	}
	if showSecret {
		query.Set("showSecretKey", "true")
	}

	var resp KeyInfo
	if err := c.doJSON(ctx, http.MethodGet, "/v2/GetKeyInfo", query, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) CreateKey(ctx context.Context, payload CreateKeyRequest) (*KeyInfo, error) {
	var resp KeyInfo
	if err := c.doJSON(ctx, http.MethodPost, "/v2/CreateKey", nil, payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) UpdateKey(ctx context.Context, id string, payload UpdateKeyRequest) (*KeyInfo, error) {
	query := url.Values{}
	query.Set("id", id)

	var resp KeyInfo
	if err := c.doJSON(ctx, http.MethodPost, "/v2/UpdateKey", query, payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) DeleteKey(ctx context.Context, id string) error {
	query := url.Values{}
	query.Set("id", id)
	return c.doJSON(ctx, http.MethodPost, "/v2/DeleteKey", query, nil, nil)
}

func (c *Client) CreateBucket(ctx context.Context, payload CreateBucketRequest) (*BucketInfo, error) {
	var resp BucketInfo
	if err := c.doJSON(ctx, http.MethodPost, "/v2/CreateBucket", nil, payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) UpdateBucket(ctx context.Context, id string, payload UpdateBucketRequest) (*BucketInfo, error) {
	query := url.Values{}
	query.Set("id", id)

	var resp BucketInfo
	if err := c.doJSON(ctx, http.MethodPost, "/v2/UpdateBucket", query, payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) DeleteBucket(ctx context.Context, id string) error {
	query := url.Values{}
	query.Set("id", id)
	return c.doJSON(ctx, http.MethodPost, "/v2/DeleteBucket", query, nil, nil)
}

func (c *Client) GetBucketInfo(ctx context.Context, id string, globalAlias string, search string) (*BucketInfo, error) {
	query := url.Values{}
	if id != "" {
		query.Set("id", id)
	}
	if globalAlias != "" {
		query.Set("globalAlias", globalAlias)
	}
	if search != "" {
		query.Set("search", search)
	}

	var resp BucketInfo
	if err := c.doJSON(ctx, http.MethodGet, "/v2/GetBucketInfo", query, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) AddBucketAlias(ctx context.Context, payload any) (*BucketInfo, error) {
	var resp BucketInfo
	if err := c.doJSON(ctx, http.MethodPost, "/v2/AddBucketAlias", nil, payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) RemoveBucketAlias(ctx context.Context, payload any) (*BucketInfo, error) {
	var resp BucketInfo
	if err := c.doJSON(ctx, http.MethodPost, "/v2/RemoveBucketAlias", nil, payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) AllowBucketKey(ctx context.Context, payload BucketKeyPermRequest) (*BucketInfo, error) {
	var resp BucketInfo
	if err := c.doJSON(ctx, http.MethodPost, "/v2/AllowBucketKey", nil, payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) DenyBucketKey(ctx context.Context, payload BucketKeyPermRequest) (*BucketInfo, error) {
	var resp BucketInfo
	if err := c.doJSON(ctx, http.MethodPost, "/v2/DenyBucketKey", nil, payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) doJSON(ctx context.Context, method string, path string, query url.Values, body any, out any) error {
	endpoint := c.buildURL(path, query)

	tflog.Debug(ctx, "garage API request", map[string]any{
		"method":   method,
		"endpoint": endpoint,
	})

	var bodyReader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		bodyReader = bytes.NewReader(payload)
	}

	request, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if c.userAgent != "" {
		request.Header.Set("User-Agent", c.userAgent)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer response.Body.Close()

	tflog.Debug(ctx, "garage API response", map[string]any{
		"method":      method,
		"endpoint":    endpoint,
		"status_code": response.StatusCode,
	})

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		bodyText := readErrorBody(response.Body)
		return &APIError{Method: method, Path: path, StatusCode: response.StatusCode, Body: bodyText}
	}

	if out == nil {
		return nil
	}

	decoder := json.NewDecoder(response.Body)
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func (c *Client) buildURL(path string, query url.Values) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	base := *c.baseURL
	base.Path = strings.TrimSuffix(base.Path, "/")
	base.Path = base.Path + path
	if query != nil {
		base.RawQuery = query.Encode()
	}
	return base.String()
}

func readErrorBody(reader io.Reader) string {
	const maxBodyBytes = 8192
	b, _ := io.ReadAll(io.LimitReader(reader, maxBodyBytes))
	return strings.TrimSpace(string(b))
}
