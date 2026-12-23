package repoapi

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

type Client struct {
	baseURL  string
	adminKey string
	http     *http.Client
}

type HTTPError struct {
	StatusCode int
	Message    string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf(
		"repository HTTP %d: %s",
		e.StatusCode,
		e.Message,
	)
}

func NewClient(baseURL, adminKey string) (*Client, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	if parsed.Hostname() == "" ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.User != nil ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return nil, fmt.Errorf("invalid repository URL")
	}

	if adminKey != "" && parsed.Scheme != "https" {
		host := parsed.Hostname()

		if host != "localhost" && !net.ParseIP(host).IsLoopback() {
			return nil, fmt.Errorf("admin connection requires HTTPS")
		}
	}

	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		adminKey: adminKey,
		http: &http.Client{
			CheckRedirect: func(
				req *http.Request,
				via []*http.Request,
			) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (c *Client) newRequest(
	ctx context.Context,
	method string,
	endpoint string,
	body io.Reader,
	admin bool,
) (*http.Request, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		method,
		c.baseURL+endpoint,
		body,
	)
	if err != nil {
		return nil, err
	}

	if admin {
		if c.adminKey == "" {
			return nil, fmt.Errorf("admin key is required")
		}

		req.Header.Set("Authorization", "Bearer "+c.adminKey)
	}

	return req, nil
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()

		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		return nil, &HTTPError{
			StatusCode: resp.StatusCode,
			Message:    strings.TrimSpace(string(body)),
		}
	}

	return resp, nil
}

func (c *Client) getJSON(
	ctx context.Context,
	endpoint string,
	admin bool,
	target any,
) error {
	req, err := c.newRequest(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
		admin,
	)
	if err != nil {
		return err
	}

	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	const maxResponseSize = 32 << 20

	data, err := io.ReadAll(
		io.LimitReader(resp.Body, maxResponseSize+1),
	)
	if err != nil {
		return err
	}

	if len(data) > maxResponseSize {
		return fmt.Errorf("repository response is too large")
	}

	return json.Unmarshal(data, target)
}
