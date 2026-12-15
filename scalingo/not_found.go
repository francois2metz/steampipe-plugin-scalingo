package scalingo

import (
	"context"
	"net/http"
	"strings"

	scalingohttp "github.com/Scalingo/go-scalingo/v11/http"
	"github.com/Scalingo/go-utils/errors/v3"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
)

func isNotFoundError(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData, err error) bool {
	var requestFailed *scalingohttp.RequestFailedError
	if errors.As(err, &requestFailed) {
		errorsCode := []int{http.StatusNotFound, http.StatusUnauthorized}
		for _, code := range errorsCode {
			if code == requestFailed.Code {
				return true
			}
		}
		return false
	}

	return false
}

// shouldRetryError retries rate-limited calls (HTTP 429) and responses whose
// body is not valid JSON (e.g. a plain-text "Rate limit exceeded" page).
func shouldRetryError(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData, err error) bool {
	var requestFailed *scalingohttp.RequestFailedError
	if errors.As(err, &requestFailed) {
		return requestFailed.Code == http.StatusTooManyRequests
	}
	return strings.Contains(err.Error(), "parse JSON")
}
