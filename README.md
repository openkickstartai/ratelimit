# ratelimit

Production-grade rate limiter with sliding window algorithm.

## Install

```bash
go get github.com/openkickstartai/ratelimit
```

## Usage

```go
package main

import (
    "net/http"
    "github.com/openkickstartai/ratelimit"
)

func main() {
    limiter := ratelimit.New(ratelimit.Config{
        Rate:   100,
        Window: time.Minute,
        Burst:  10,
    })
    http.Handle("/api/", limiter.Middleware(apiHandler))
    http.ListenAndServe(":8080", nil)
}
```

## Features

- Sliding window counter (more accurate than fixed window)
- Per-key rate limiting (by IP, API key, user ID)
- Configurable burst allowance
- Proper 429 + Retry-After headers
- Prometheus metrics
- Redis backend for distributed deployments
- In-memory backend for single-instance

## Testing

```bash
go test -v ./...
go test -bench=. ./...
```
