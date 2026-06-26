package foyer

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

// firstQuoted matches the first double-quoted token in a response body. The UpsertAutomation
// insert response returns the new automation id as the first quoted string (same heuristic the
// original Kotlin client used).
var firstQuoted = regexp.MustCompile(`"([^"]*)"`)

// Create inserts a new automation and applies its enabled status. Returns the new id.
func (c *Client) Create(ctx context.Context, a Automation) (string, error) {
	body, err := insertBody(c.houseID, RenderYAML(a))
	if err != nil {
		return "", err
	}
	resp, err := c.call(ctx, "UpsertAutomation", body)
	if err != nil {
		return "", err
	}
	m := firstQuoted.FindSubmatch(resp)
	if m == nil {
		return "", fmt.Errorf("could not parse automation id from UpsertAutomation response: %s", truncate(string(resp), 300))
	}
	id := string(m[1])

	if err := c.SetEnabled(ctx, id, a.Enabled); err != nil {
		return id, fmt.Errorf("automation %s created but setting enabled=%t failed: %w", id, a.Enabled, err)
	}
	return id, nil
}

// Update rewrites an existing automation's script content and re-applies its enabled status.
func (c *Client) Update(ctx context.Context, a Automation) error {
	if a.ID == "" {
		return fmt.Errorf("Update requires a non-empty automation id")
	}
	body, err := updateBody(c.houseID, a.ID, RenderYAML(a))
	if err != nil {
		return err
	}
	if _, err := c.call(ctx, "UpsertAutomation", body); err != nil {
		return err
	}
	return c.SetEnabled(ctx, a.ID, a.Enabled)
}

// SetEnabled flips an automation's enabled status.
func (c *Client) SetEnabled(ctx context.Context, automationID string, enabled bool) error {
	body, err := enableBody(c.houseID, automationID, enabled)
	if err != nil {
		return err
	}
	_, err = c.call(ctx, "UpsertAutomation", body)
	return err
}

// Delete removes an automation by id.
func (c *Client) Delete(ctx context.Context, automationID string) error {
	body, err := deleteBody(c.houseID, automationID)
	if err != nil {
		return err
	}
	_, err = c.call(ctx, "DeleteAutomation", body)
	return err
}

// Exists reports whether an automation id is still present in the structure, by listing
// automations and checking whether the id appears. This is the drift-detection fallback used
// by the resource Read until the full ListAutomations response shape is mapped to fields.
func (c *Client) Exists(ctx context.Context, automationID string) (bool, error) {
	body, err := listBody(c.houseID)
	if err != nil {
		return false, err
	}
	resp, err := c.call(ctx, "ListAutomations", body)
	if err != nil {
		return false, err
	}
	return strings.Contains(string(resp), automationID), nil
}
