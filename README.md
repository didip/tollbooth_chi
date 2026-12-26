## tollbooth_chi

[Chi](https://github.com/go-chi/chi) middleware for rate limiting HTTP requests.

Requires [tollbooth](https://github.com/didip/tollbooth) v9 and Go 1.25 or newer.

`tollbooth_chi.LimitHandler` is the same as `tollbooth.HTTPMiddleware`, so you can also use `tollbooth.HTTPMiddleware` directly.

## Five Minutes Tutorial

```go
package main

import (
	"net/http"

	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/didip/tollbooth_chi"
	"github.com/go-chi/chi/v5"
)

func main() {
	// Create a limiter that allows 1 request per second.
	lmt := tollbooth.NewLimiter(1, nil)

	// Pick how to find the client IP address. Defaults to RemoteAddr.
	lmt.SetIPLookup(limiter.IPLookup{
		Name:           "X-Real-IP",
		IndexFromRight: 0,
	})

	r := chi.NewRouter()

	r.Use(tollbooth_chi.LimitHandler(lmt))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, world!"))
	})

	http.ListenAndServe(":12345", r)
}
```
