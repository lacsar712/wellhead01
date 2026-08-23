package choke

import (
	"context"
	"fmt"
	"strings"
)

func HandleDispatch(ctx context.Context, endpoint string, payload []byte) error {
	if strings.TrimSpace(endpoint) == "" {
		return fmt.Errorf("empty Choke endpoint")
	}
	// Carry ctx through to the outbound call so entry cancellation
	// reaches the HTTP client instead of stranding on a background ctx.
	return PostOutbound(ctx, endpoint, payload)
}
