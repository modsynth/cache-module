package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

func setupTestCache(t *testing.T) (*Client, *miniredis.Miniredis) {
	t.Helper()

	// Start miniredis server
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("Failed to start miniredis: %v", err)
	}

	// Create cache client
	config := &Config{
		Addr:     mr.Addr(),
		Password: "",
		DB:       0,
	}
	client := New(config)

	return client, mr
}

func TestNew(t *testing.T) {
	client, mr := setupTestCache(t)
	defer mr.Close()
	defer client.Close()

	if client == nil {
		t.Fatal("Expected cache client to be created")
	}
	if client.redis == nil {
		t.Fatal("Expected cache client to have redis connection")
	}
}

func TestSetAndGet(t *testing.T) {
	client, mr := setupTestCache(t)
	defer mr.Close()
	defer client.Close()

	ctx := context.Background()

	t.Run("sets and gets string value", func(t *testing.T) {
		key := "test-key"
		value := "test-value"

		err := client.Set(ctx, key, value, time.Minute)
		if err != nil {
			t.Fatalf("Failed to set value: %v", err)
		}

		result, err := client.Get(ctx, key)
		if err != nil {
			t.Fatalf("Failed to get value: %v", err)
		}
		if result != value {
			t.Errorf("Expected value %s, got %s", value, result)
		}
	})

	t.Run("returns error for non-existent key", func(t *testing.T) {
		_, err := client.Get(ctx, "non-existent-key")
		if err == nil {
			t.Error("Expected error for non-existent key")
		}
	})

	t.Run("respects TTL expiration", func(t *testing.T) {
		key := "ttl-key"
		value := "ttl-value"

		// Set with very short TTL
		err := client.Set(ctx, key, value, 1*time.Millisecond)
		if err != nil {
			t.Fatalf("Failed to set value: %v", err)
		}

		// Fast forward time in miniredis
		mr.FastForward(2 * time.Millisecond)

		// Key should be expired
		_, err = client.Get(ctx, key)
		if err == nil {
			t.Error("Expected error for expired key")
		}
	})
}

func TestSetJSONAndGetJSON(t *testing.T) {
	client, mr := setupTestCache(t)
	defer mr.Close()
	defer client.Close()

	ctx := context.Background()

	type TestData struct {
		Name  string `json:"name"`
		Age   int    `json:"age"`
		Email string `json:"email"`
	}

	t.Run("sets and gets JSON value", func(t *testing.T) {
		key := "json-key"
		data := TestData{
			Name:  "John Doe",
			Age:   30,
			Email: "john@example.com",
		}

		err := client.SetJSON(ctx, key, data, time.Minute)
		if err != nil {
			t.Fatalf("Failed to set JSON value: %v", err)
		}

		var result TestData
		err = client.GetJSON(ctx, key, &result)
		if err != nil {
			t.Fatalf("Failed to get JSON value: %v", err)
		}

		if result.Name != data.Name {
			t.Errorf("Expected name %s, got %s", data.Name, result.Name)
		}
		if result.Age != data.Age {
			t.Errorf("Expected age %d, got %d", data.Age, result.Age)
		}
		if result.Email != data.Email {
			t.Errorf("Expected email %s, got %s", data.Email, result.Email)
		}
	})

	t.Run("returns error for invalid JSON", func(t *testing.T) {
		key := "invalid-json-key"
		// Set raw string that's not valid JSON
		err := client.Set(ctx, key, "not a json", time.Minute)
		if err != nil {
			t.Fatalf("Failed to set value: %v", err)
		}

		var result TestData
		err = client.GetJSON(ctx, key, &result)
		if err == nil {
			t.Error("Expected error for invalid JSON")
		}
	})

	t.Run("returns error for non-existent JSON key", func(t *testing.T) {
		var result TestData
		err := client.GetJSON(ctx, "non-existent-json-key", &result)
		if err == nil {
			t.Error("Expected error for non-existent key")
		}
	})
}

func TestDelete(t *testing.T) {
	client, mr := setupTestCache(t)
	defer mr.Close()
	defer client.Close()

	ctx := context.Background()

	t.Run("deletes single key", func(t *testing.T) {
		key := "delete-key"
		value := "delete-value"

		// Set a value
		client.Set(ctx, key, value, time.Minute)

		// Delete it
		err := client.Delete(ctx, key)
		if err != nil {
			t.Fatalf("Failed to delete key: %v", err)
		}

		// Verify it's gone
		_, err = client.Get(ctx, key)
		if err == nil {
			t.Error("Expected error when getting deleted key")
		}
	})

	t.Run("deletes multiple keys", func(t *testing.T) {
		keys := []string{"key1", "key2", "key3"}

		// Set multiple values
		for _, key := range keys {
			client.Set(ctx, key, "value", time.Minute)
		}

		// Delete all at once
		err := client.Delete(ctx, keys...)
		if err != nil {
			t.Fatalf("Failed to delete keys: %v", err)
		}

		// Verify all are gone
		for _, key := range keys {
			_, err := client.Get(ctx, key)
			if err == nil {
				t.Errorf("Expected error when getting deleted key %s", key)
			}
		}
	})
}

func TestExists(t *testing.T) {
	client, mr := setupTestCache(t)
	defer mr.Close()
	defer client.Close()

	ctx := context.Background()

	t.Run("returns true for existing key", func(t *testing.T) {
		key := "exists-key"
		client.Set(ctx, key, "value", time.Minute)

		exists, err := client.Exists(ctx, key)
		if err != nil {
			t.Fatalf("Failed to check existence: %v", err)
		}
		if !exists {
			t.Error("Expected key to exist")
		}
	})

	t.Run("returns false for non-existent key", func(t *testing.T) {
		exists, err := client.Exists(ctx, "non-existent-key")
		if err != nil {
			t.Fatalf("Failed to check existence: %v", err)
		}
		if exists {
			t.Error("Expected key to not exist")
		}
	})
}

func TestPing(t *testing.T) {
	client, mr := setupTestCache(t)
	defer mr.Close()
	defer client.Close()

	ctx := context.Background()

	t.Run("successfully pings server", func(t *testing.T) {
		err := client.Ping(ctx)
		if err != nil {
			t.Fatalf("Failed to ping server: %v", err)
		}
	})
}

func TestClose(t *testing.T) {
	client, mr := setupTestCache(t)
	defer mr.Close()

	t.Run("closes connection successfully", func(t *testing.T) {
		err := client.Close()
		if err != nil {
			t.Fatalf("Failed to close connection: %v", err)
		}
	})
}
