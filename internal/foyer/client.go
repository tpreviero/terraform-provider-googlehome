package foyer

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

const defaultBaseURL = "https://googlehomefoyer-pa.clients6.google.com/$rpc/google.internal.home.foyer.v1.AutomationService"

// Client talks to the (undocumented) Google Home Foyer AutomationService.
type Client struct {
	httpClient *http.Client
	baseURL    string
	authToken  string
	houseID    string
}

// NewClient builds a Foyer client. If baseURL is empty the public Foyer endpoint is used.
func NewClient(authToken, houseID, baseURL string) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    baseURL,
		authToken:  authToken,
		houseID:    houseID,
	}
}

// HouseID exposes the configured structure id (used for diagnostics).
func (c *Client) HouseID() string { return c.houseID }

// call POSTs an array-protobuf body to the named RPC method and returns the raw response body.
func (c *Client) call(ctx context.Context, method string, body []byte) ([]byte, error) {
	url := fmt.Sprintf("%s/%s", c.baseURL, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("content-type", "application/json+protobuf")
	req.Header.Set("authorization", "Bearer "+c.authToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s request failed: %w", method, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading %s response: %w", method, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned HTTP %d: %s", method, resp.StatusCode, truncate(string(respBody), 500))
	}
	return respBody, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
