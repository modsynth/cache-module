# Cache Module

> Redis cache client wrapper for Go

Part of the [Modsynth](https://github.com/modsynth) ecosystem.

## Features

- Redis client wrapper
- Key-value operations with TTL
- JSON caching support
- Simple API

## Installation

```bash
go get github.com/modsynth/cache-module
```

## Quick Start

```go
package main

import (
    "context"
    "time"
    "github.com/modsynth/cache-module"
)

func main() {
    client := cache.New(&cache.Config{
        Addr:     "localhost:6379",
        Password: "",
        DB:       0,
    })
    defer client.Close()

    ctx := context.Background()

    // Set value
    client.Set(ctx, "key", "value", 10*time.Minute)

    // Get value
    val, _ := client.Get(ctx, "key")

    // JSON caching
    user := map[string]string{"name": "John"}
    client.SetJSON(ctx, "user:1", user, time.Hour)

    var result map[string]string
    client.GetJSON(ctx, "user:1", &result)
}
```

## Version

Current version: `v0.1.0`

## License

MIT
