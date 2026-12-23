package repoapi

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Connection struct {
	Client *Client
	URL    string
	Local  bool
}

func (c *Client) Health(ctx context.Context) error {
	var result struct {
		Status string `json:"status"`
	}

	err := c.getJSON(
		ctx,
		"/api/v1/health",
		false,
		&result,
	)
	if err != nil {
		return err
	}

	if result.Status != "ok" {
		return fmt.Errorf(
			"unexpected repository status: %s",
			result.Status,
		)
	}

	return nil
}

func Connect(
	ctx context.Context,
	primaryURL string,
	localURL string,
) (Connection, error) {
	primary, err := NewClient(primaryURL, "")
	if err != nil {
		return Connection{}, err
	}

	var localErr error

	if localURL != "" &&
		strings.TrimRight(localURL, "/") != primary.baseURL {
		local, err := NewClient(localURL, "")

		if err == nil {
			err = checkHealth(ctx, local, 2*time.Second)
		}

		if err == nil {
			return Connection{
				Client: local,
				URL:    local.baseURL,
				Local:  true,
			}, nil
		}

		localErr = fmt.Errorf(
			"local repository: %w",
			err,
		)
	}

	if err := ctx.Err(); err != nil {
		return Connection{}, err
	}

	if err := checkHealth(
		ctx,
		primary,
		5*time.Second,
	); err != nil {
		return Connection{}, errors.Join(
			localErr,
			fmt.Errorf("primary repository: %w", err),
		)
	}

	return Connection{
		Client: primary,
		URL:    primary.baseURL,
		Local:  false,
	}, nil
}

func checkHealth(
	ctx context.Context,
	client *Client,
	timeout time.Duration,
) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	return client.Health(ctx)
}
