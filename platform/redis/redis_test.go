package redis

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

type testStruct struct {
	ID   int
	Name string
}

func newTestRedisClient() *redis.Client {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	return redis.NewClient(&redis.Options{
		Addr: addr,
		DB:   15, // use a test DB
	})
}

func flushTestDB(rdb *redis.Client) {
	rdb.FlushDB(context.Background())
}

func TestCacheService_SetGetDelete(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[testStruct](rdb, 5*time.Minute)
	ctx := context.Background()
	key := "test:key"
	val := &testStruct{ID: 1, Name: "test"}

	// Set
	if err := cache.Set(ctx, key, val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Get
	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || !reflect.DeepEqual(*got, *val) {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}

	// Delete
	if err := cache.Delete(ctx, key); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Get after delete
	got, err = cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get after delete failed: %v", err)
	}

	if got != nil {
		t.Errorf("Expected nil after delete, got %+v", got)
	}
}

func TestCacheService_SetTTL(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[testStruct](rdb, 10*time.Minute)
	ctx := context.Background()
	key := "test:ttl"
	val := &testStruct{ID: 2, Name: "ttl"}

	ttl := 1 * time.Second
	if err := cache.SetTTL(ctx, key, val, ttl); err != nil {
		t.Fatalf("SetTTL failed: %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || !reflect.DeepEqual(*got, *val) {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}

	time.Sleep(2 * time.Second)

	got, err = cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get after TTL expired failed: %v", err)
	}

	if got != nil {
		t.Errorf("Expected nil after TTL expired, got %+v", got)
	}
}

func TestCacheService_InvalidateByPattern(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[testStruct](rdb, 5*time.Minute)
	ctx := context.Background()

	keys := []string{"pattern:1:reset_pin_otp:login", "pattern:2:reset_pin_otp:pin", "pattern:3:reset_pin_otp:other"}
	val := &testStruct{ID: 3, Name: "pattern"}

	for _, k := range keys {
		if err := cache.Set(ctx, k, val); err != nil {
			t.Fatalf("Set failed: %v", err)
		}
	}

	if err := cache.InvalidateByPattern(ctx, "pattern:*:reset_pin_otp:other"); err != nil {
		t.Fatalf("InvalidateByPattern failed: %v", err)
	}

	for _, k := range keys {
		got, err := cache.Get(ctx, k)
		if err != nil {
			t.Errorf("Get after InvalidateByPattern failed: %v", err)
		}

		if got != nil {
			t.Errorf("Expected nil after InvalidateByPattern, got %+v", got)
		}
	}
}

func TestCacheService_InvalidateAll(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[testStruct](rdb, 5*time.Minute)
	ctx := context.Background()

	keys := []string{"all:1", "all:2"}
	val := &testStruct{ID: 4, Name: "all"}

	for _, k := range keys {
		if err := cache.Set(ctx, k, val); err != nil {
			t.Fatalf("Set failed: %v", err)
		}
	}

	if err := cache.InvalidateAll(ctx); err != nil {
		t.Fatalf("InvalidateAll failed: %v", err)
	}

	for _, k := range keys {
		got, err := cache.Get(ctx, k)
		if err != nil {
			t.Errorf("Get after InvalidateAll failed: %v", err)
		}

		if got != nil {
			t.Errorf("Expected nil after InvalidateAll, got %+v", got)
		}
	}
}

func TestCacheService_GetClient(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()

	cache := NewCacheService[testStruct](rdb, 1*time.Minute)
	if cache.GetClient() != rdb {
		t.Errorf("GetClient did not return the original redis client")
	}
}

func TestCacheService_Get_UnmarshalError(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[testStruct](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "badjson"
	// Set a value that is not valid JSON for testStruct
	if err := rdb.Set(ctx, key, "notjson", 0).Err(); err != nil {
		t.Fatalf("Failed to set raw value: %v", err)
	}

	_, err := cache.Get(ctx, key)
	if err == nil {
		t.Errorf("Expected error on unmarshal, got nil")
	}
}

func TestCacheService_Set_MarshalError(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	type badStruct struct {
		F func()
	}

	cache := NewCacheService[badStruct](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "badmarshal"
	val := &badStruct{}

	err := cache.Set(ctx, key, val)
	if err == nil {
		t.Errorf("Expected marshal error, got nil")
	}
}

func TestCacheService_SetTTL_MarshalError(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	type badStruct struct {
		F func()
	}

	cache := NewCacheService[badStruct](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "badmarshalttl"
	val := &badStruct{}

	err := cache.SetTTL(ctx, key, val, 1*time.Second)
	if err == nil {
		t.Errorf("Expected marshal error, got nil")
	}
}

func TestCacheService_Delete_Error(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[testStruct](rdb, 1*time.Minute)
	ctx := context.Background()

	// Unlink with no keys should not error
	if err := cache.Delete(ctx); err != nil {
		t.Errorf("Delete with no keys should not error, got %v", err)
	}
}

func TestCacheService_InvalidateByPattern_ScanError(t *testing.T) {
	// This test is a placeholder for error handling.
	// go-redis does not provide a way to easily force Scan to error without a broken connection.
	// You may use a mock library for more advanced error simulation.
}

func TestCacheService_InvalidateByPattern_UnlinkError(t *testing.T) {
	// This test is a placeholder for error handling.
	// go-redis does not provide a way to easily force Unlink to error without a broken connection.
	// You may use a mock library for more advanced error simulation.
}

func TestCacheService_Get_NotFound(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[testStruct](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "notfound"

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got != nil {
		t.Errorf("Expected nil for not found key, got %+v", got)
	}
}

func TestCacheService_Set_And_Get_WithDifferentTypes(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	type anotherStruct struct {
		Field string
		Num   int
	}

	cache := NewCacheService[anotherStruct](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "another"
	val := &anotherStruct{Field: "foo", Num: 42}

	if err := cache.Set(ctx, key, val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || !reflect.DeepEqual(*got, *val) {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}
}

func TestCacheService_Set_And_Get_NilPointer(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[testStruct](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "nilpointer"

	err := cache.Set(ctx, key, nil)
	if err == nil {
		t.Errorf("Expected error when setting nil pointer, got nil")
	}
}

func TestCacheService_Set_And_Get_EmptyStruct(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	type emptyStruct struct{}

	cache := NewCacheService[emptyStruct](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "empty"

	val := &emptyStruct{}
	if err := cache.Set(ctx, key, val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || !reflect.DeepEqual(*got, *val) {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}
}

func TestCacheService_Set_And_Get_Slice(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	type sliceStruct struct {
		Items []int
	}

	cache := NewCacheService[sliceStruct](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "slice"

	val := &sliceStruct{Items: []int{1, 2, 3}}
	if err := cache.Set(ctx, key, val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || !reflect.DeepEqual(*got, *val) {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}
}

func TestCacheService_Set_And_Get_Map(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	type mapStruct struct {
		M map[string]int
	}

	cache := NewCacheService[mapStruct](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "map"

	val := &mapStruct{M: map[string]int{"a": 1, "b": 2}}
	if err := cache.Set(ctx, key, val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || !reflect.DeepEqual(*got, *val) {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}
}

func TestCacheService_Set_And_Get_PrimitiveType(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[int](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "primitive"

	val := 123
	if err := cache.Set(ctx, key, &val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || *got != val {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}
}

func TestCacheService_Set_And_Get_StringType(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[string](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "string"

	val := "hello"
	if err := cache.Set(ctx, key, &val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || *got != val {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}
}

func TestCacheService_Set_And_Get_BoolType(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[bool](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "bool"

	val := true
	if err := cache.Set(ctx, key, &val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || *got != val {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}
}

func TestCacheService_Set_And_Get_FloatType(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[float64](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "float"

	val := 3.1415
	if err := cache.Set(ctx, key, &val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || *got != val {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}
}

func TestCacheService_Set_And_Get_ComplexType(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	type complexStruct struct {
		A int
		B string
		C []float64
		D map[string]bool
	}

	cache := NewCacheService[complexStruct](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "complex"

	val := &complexStruct{
		A: 10,
		B: "bar",
		C: []float64{1.1, 2.2},
		D: map[string]bool{"x": true, "y": false},
	}
	if err := cache.Set(ctx, key, val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || !reflect.DeepEqual(*got, *val) {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}
}

func TestCacheService_Set_And_Get_JSONCompatibility(t *testing.T) {
	rdb := newTestRedisClient()
	defer rdb.Close()
	flushTestDB(rdb)

	cache := NewCacheService[testStruct](rdb, 1*time.Minute)
	ctx := context.Background()
	key := "jsoncompat"
	val := &testStruct{ID: 99, Name: "json"}

	// Marshal manually and set via redis client
	data, err := json.Marshal(val)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	if err := rdb.Set(ctx, key, data, 0).Err(); err != nil {
		t.Fatalf("redis.Set failed: %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got == nil || !reflect.DeepEqual(*got, *val) {
		t.Errorf("Get returned wrong value: got %+v, want %+v", got, val)
	}
}
