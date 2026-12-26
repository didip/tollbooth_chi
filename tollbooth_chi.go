// Package tollbooth_chi provides rate-limiting middleware for Chi.
package tollbooth_chi

import (
	"net/http"

	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
)

// LimitHandler returns Chi middleware that rate-limits requests with lmt.
// It behaves exactly like tollbooth.HTTPMiddleware.
func LimitHandler(lmt *limiter.Limiter) func(http.Handler) http.Handler {
	return tollbooth.HTTPMiddleware(lmt)
}
