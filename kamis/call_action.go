package kamis

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
)

// CallAction calls an arbitrary KAMIS Open-API action and returns the raw JSON payload.
//
// This is useful for endpoints not yet modeled with strongly-typed Go structs.
// For the meaning of each action and its parameters/fields, see:
// - docs/kamis/overview.md
// - docs/kamis/endpoints/*.md
func (c *Client) CallAction(ctx context.Context, action string, query url.Values) (json.RawMessage, error) {
	if strings.ToLower(c.cfg.ReturnType) != "json" {
		return nil, errors.New("kamis: CallAction currently supports JSON ReturnType only")
	}
	if strings.TrimSpace(action) == "" {
		return nil, errors.New("kamis: action is required")
	}

	var raw json.RawMessage
	if err := c.do(ctx, action, query, &raw); err != nil {
		return nil, err
	}

	// Try to map logical errors from the `data` field (docs: 응답 메세지).
	var envelope struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err == nil {
		if apiErr := apiErrorFromData(envelope.Data); apiErr != nil {
			return nil, apiErr
		}
	}

	return raw, nil
}

