# PubSub with Distributed Locking

This package provides a Redis-based publish-subscribe mechanism with distributed locking to prevent duplicate processing of expired key events across multiple server instances.

## Features

- **Distributed Locking**: Prevents multiple servers from processing the same expired key
- **Processed Key Tracking**: Uses Redis TTL-based keys to track processed items
- **Configurable TTL**: Customizable time-to-live for processed key markers
- **Automatic Cleanup**: Redis automatically removes processed keys after TTL expires
- **Comprehensive Logging**: Detailed logging with server ID tracking
- **Race Condition Protection**: Double-check mechanism after lock acquisition

## Architecture

### Main Components

1. **`handleMessage`**: Main message routing function
2. **`handleExpiredKeyMessage`**: Handles expired key messages with distributed locking
3. **`processExpiredKeyEvent`**: Processes and routes the actual event after lock acquisition

### Helper Functions

- **`isKeyAlreadyProcessed`**: Quick check if key was already processed
- **`createDistributedMutex`**: Creates configured distributed mutex
- **`acquireDistributedLock`**: Attempts to acquire the distributed lock
- **`doubleCheckAndMarkProcessed`**: Race condition protection and key marking
- **`markKeyAsProcessed`**: Marks key as processed with TTL
- **`releaseLock`** / **`releaseLockEarly`**: Lock cleanup functions

## Usage

### Basic Usage (Default 1-hour TTL)

```go
client := goredislib.NewClient(&goredislib.Options{
    Addr: "localhost:6379",
})

pool := goredis.NewPool(client)
rs := redsync.New(pool)

pubsub := NewPubSub(client, logger, serverID, subscribers, rs)
```

### Custom TTL Configuration

```go
pubsub := NewPubSubWithOptions(client, logger, serverID, subscribers, rs, PubSubOptions{
    ProcessedKeyTTL: 30 * time.Minute, // Custom 30-minute TTL
})
```

### TTL Recommendations

- **High-frequency events**: 5-15 minutes
- **Normal business logic**: 1 hour (default)
- **Critical transactions**: 24 hours
- **Low-frequency events**: 2-4 hours

## Redis Key Structure

### Lock Keys
```
pubsub:lock:{expired_key}
```

### Processed Keys
```
pubsub:processed:{expired_key}:{server_id_prefix}
```

### Key Values
Processed keys store: `{full_server_id}|{unix_timestamp}`

## Distributed Locking Flow

1. **Quick Check**: Check if key already processed (fast Redis EXISTS)
2. **Lock Acquisition**: Attempt to acquire distributed lock
3. **Double Check**: Verify key wasn't processed while acquiring lock
4. **Mark Processed**: Set processed key with TTL
5. **Process Event**: Route event to registered handlers
6. **Release Lock**: Clean up distributed lock

## Configuration Options

### Mutex Configuration
- **Expiry**: 5 minutes (prevents deadlocks)
- **Tries**: 1 (fail fast approach)
- **Retry Delay**: 50ms

### Processed Key TTL
- **Default**: 1 hour
- **Configurable**: Any duration via `PubSubOptions`

## Testing

The package includes comprehensive tests:

- **`TestDistributedLockingMultipleServers`**: Tests concurrent processing prevention
- **`TestDistributedLockingSequentialProcessing`**: Tests sequential processing
- **`TestDistributedLockingWithNonExpiredMessages`**: Tests regular message handling
- **`TestProcessedKeyTTLConfiguration`**: Tests TTL configuration options
- **`TestProcessedKeyNamingConvention`**: Tests key naming and cleanup

Run tests:
```bash
go test -v
```

## Cleanup and Maintenance

### Automatic Cleanup
- Processed keys automatically expire after TTL
- No manual intervention required

### Manual Cleanup (for testing/debugging)
```go
// Get processed keys pattern
pattern := pubsub.GetProcessedKeysPattern() // Returns: "pubsub:processed:*"

// Manual cleanup
err := pubsub.CleanupProcessedKeys(ctx)
```

## Error Handling

- **Redis Connection Errors**: Logged but processing continues
- **Lock Acquisition Failures**: Logged and processing skipped
- **Processing Failures**: Logged with full context including server ID

## Performance Considerations

- **Lock Expiry**: 5-minute expiry prevents deadlocks but allows processing
- **Single Try**: Fail-fast approach reduces latency
- **TTL-based Cleanup**: Automatic Redis cleanup prevents memory bloat
- **Efficient Checks**: Quick Redis EXISTS checks before expensive lock operations

## Best Practices

1. **Choose appropriate TTL** based on event frequency and criticality
2. **Monitor processed key patterns** in Redis for debugging
3. **Use server-specific processed keys** to allow debugging by server
4. **Configure proper Redis memory policies** for TTL-based cleanup
5. **Monitor lock acquisition success rates** for system health
