package repoapi

import (
	"context"
	"fmt"
)

func (c *Client) CheckAdmin(ctx context.Context) error {
	var result struct {
		Status string `json:"status"`
	}

	err := c.getJSON(
		ctx,
		"/api/v1/admin/status",
		true,
		&result,
	)
	if err != nil {
		return err
	}

	if result.Status != "authorized" {
		return fmt.Errorf("unexpected admin status")
	}

	return nil
}
