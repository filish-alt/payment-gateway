### Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Key Concepts](#key-concepts)
  - [Worker Pool \& Global Concurrency Control](#worker-pool--global-concurrency-control)
  - [Routine Structure](#routine-structure)
  - [Job Structure \& Retries](#job-structure--retries)
- [Usage Examples](#usage-examples)
  - [Initializing the Worker Pool](#initializing-the-worker-pool)
  - [Spawning a Simple Routine](#spawning-a-simple-routine)
  - [Pushing a Retriable Job](#pushing-a-retriable-job)
  - [Pushing a Retriable Job with a Retry Limit](#pushing-a-retriable-job-with-a-retry-limit)
- [Deep Dive: How It All Fits Together](#deep-dive-how-it-all-fits-together)
  - [Semaphore-Based Worker Pool](#semaphore-based-worker-pool)
  - [Routine Execution Lifecycle](#routine-execution-lifecycle)
  - [Exponential Backoff \& Retry](#exponential-backoff--retry)
  - [Failure, Retry, and Cancellation Handlers](#failure-retry-and-cancellation-handlers)
- [Configuration \& Default Parameters](#configuration--default-parameters)
- [Logging Behavior](#logging-behavior)
- [Thread Safety \& Concurrency Details](#thread-safety--concurrency-details)
- [When to Use This Package](#when-to-use-this-package)
- [Summary](#summary)

---

## Overview

The `promise` package provides a lightweight framework for:

1. **Controlling concurrency** (via a semaphore-based worker pool).
2. **Running named “routines”** with timeouts, optional startup jitter, and cancellation/cleanup callbacks.
3. **Submitting generic “jobs”** that produce a result of type `T`, automatically wrapped in an exponential‐backoff retry strategy (with optional hard retry limits) under the hood.

It is designed to integrate with any Go project or service that needs:

* **Limited parallelism** (e.g., restrict to *N* goroutines at once).
* **Structured retries** for flaky external calls (HTTP requests, database operations, etc.).
* **Consistent naming, logging, and cleanup hooks** for routines and jobs.

By combining a global worker pool with generic “Job\[T]” constructs and a flexible “Routine” abstraction, this package lets you launch background work without reinventing backoff logic or concurrency management each time.

---

## Installation

```bash
go get dev.azure.com/2f-capital/go-packages/promise.git@latest
```

Then in your code:

```go
import "dev.azure.com/2f-capital/go-packages/promise.git"
import "dev.azure.com/2f-capital/go-packages/logit.git" // your preferred logging wrapper
```

> **Note**: Replace `latest` with a specific tag or commit hash if you want reproducible builds.

---

## Key Concepts

### Worker Pool & Global Concurrency Control

* **`InitializeGlobalWorkerPool(maxWorkers int)`**
  When called once (idempotently), this function sets up a global `workerPool` that uses a buffered channel (`sem chan struct{}`) of capacity `maxWorkers`.

  * If you never call `InitializeGlobalWorkerPool`, then each Routine/Job simply spins up an unconstrained goroutine.
  * If you do call it, then all invocations of `ExecuteRoutine` will first attempt to acquire a “token” from that semaphore. If none are available, the routine waits (or returns immediately if the parent context is already done).

### Routine Structure

A `Routine` is a low‐level primitive for launching a named function with:

1. **Name**: Used for structured logging and naming sub‐loggers.
2. **Operation**: The function to execute; signature `func(ctx context.Context, log logit.Logger)`.
3. **NoWait**: If `true`, the routine will bypass the 5‐minute default timeout; otherwise, it will time out.
4. **Timeout**: Custom timeout duration (if `NoWait == false`).
5. **OnCancelled**: An optional callback that is invoked if the routine is cancelled or times out. This callback always uses a fresh `context.Background()` with a 30s hard timeout so that cleanup logic can run even if the parent is gone.
6. **RandomDelayMax**: If >0, the routine will wait for up to a random duration in `[0, RandomDelayMax)` before starting `Operation`. This is useful to “jitter” concurrent starts in systems where many tasks start simultaneously.

**Execution Flow** (see `newRoutineRunnerFunc`):

1. Optionally start a timer (`Timeout`) unless `NoWait == true`.
2. Launch a goroutine to run `executeOperation` (which handles the random delay, panic capture, and then calls `Operation`).
3. Select on:

   * `done` channel (Operation finished).
   * `panicCh` (Operation panicked; logs error).
   * `timeoutCh` (if the routine exceeded its `Timeout`).
   * `parentCtx.Done()` (if the parent context was cancelled or its deadline reached).
4. If timeout or parent cancellation occurs, `handleRoutineTermination` is invoked, which:

   * Logs an error (`“routine timed out”` or `“routine context cancelled”`).
   * Invokes `OnCancelled` (if provided) on a separate background context (30s).
   * Captures any panic inside `OnCancelled` so it cannot bring down the program.

### Job Structure & Retries

A `Job[T]` is a reusable, higher‐level abstraction built on top of `Routine`. It represents an operation that:

* Returns a result of type `T` (or an error).
* Optionally reports success via `OnSuccess(ctx, T) error`.
* Optionally reports retries (`OnRetry`) every time it fails and is about to retry.
* Optionally reports final failure via `OnFailure(ctx, error) error`.

**Key functions**:

1. **`PushJob(ctx, log, params, job)`**

   * Wraps `Job.Operation` in an exponential-backoff loop (via [cenkalti/backoff](https://github.com/cenkalti/backoff)).
   * Retries until either it succeeds, or the total elapsed time exceeds `params.MaxElapsedTime`.
   * On each retry, it calls `job.OnRetry`.
   * Once it finally succeeds (or gives up), it calls `job.OnSuccess` (if the Operation returned no error) or `job.OnFailure` (if backoff gives up).
   * This entire retry logic runs inside a single `Routine`.

2. **`PushJobWithRetryLimit(ctx, log, params, job, maxAttempts)`**

   * Same as `PushJob`, but if the number of attempts reaches `maxAttempts`, the loop returns a permanent error and invokes `OnFailure`.

Under the hood:

* `createRetryOperation` and `createLimitedRetryOperation` each produce a function of type `func(ctx context.Context, log logit.Logger)`.
* They both call `newExponentialBackoff(params)` (which sets up the initial interval, multiplier, and max interval).
* They then do `backoff.RetryNotify(...)`, passing a `wrapOperation` that first checks `ctx.Err()`. If `ctx` has already expired, it returns a permanent error.
* On every retry, `notify(err, nextInterval)` will be invoked, which triggers `job.OnRetry` and logs a warning.
* When the loop ends, `handleFinalJobState` is called:

  * If `err != nil`, it logs “job failed” and invokes `job.OnFailure` on a detached `context.Background()`.
  * Otherwise, logs “job succeeded.”

---

## Usage Examples

Below are concrete examples showing how you might use this package in your own code.

### Initializing the Worker Pool

If you want to limit the total number of concurrent routines across your entire process:

```go
import (
    "context"
    "time"

    "dev.azure.com/2f-capital/go-packages/promise.git"
    "dev.azure.com/2f-capital/go-packages/logit.git"
)

func main() {
    // Limit to at most 10 concurrent routines
    promise.InitializeGlobalWorkerPool(10)

    logger := logit.NewStdLogger() // however you create your logger
    ctx := context.Background()

    // ... now all calls to ExecuteRoutine or PushJob will be rate-limited to 10 at once
}
```

If you never call `InitializeGlobalWorkerPool`, then `ExecuteRoutine` simply does a `go …` without blocking.

---

### Spawning a Simple Routine

Suppose you have a task that needs to run once in the background, with a 2-minute timeout and a custom cleanup if cancelled:

```go
routine := promise.Routine{
    Name:    "example-routine",
    Timeout: 2 * time.Minute,
    Operation: func(ctx context.Context, log logit.Logger) {
        // your actual work here
        log.Info(ctx, "starting work")
        time.Sleep(3 * time.Minute) // this will get cut off at 2m
        log.Info(ctx, "finished work")
    },
    OnCancelled: func(ctx context.Context, log logit.Logger) {
        log.Info(ctx, "cleanup after cancellation")
        // do your cleanup  
    },
    RandomDelayMax: 10 * time.Second, // jitter up to 10s before starting
}

promise.ExecuteRoutine(ctx, routine, logger)
// If ctx is cancelled or after 2 minutes, "cleanup after cancellation" will run for up to 30s.
```

* Because `NoWait` is `false` by default and `Timeout` is `2m`, the operation will be forcibly cancelled after 2 minutes, and `OnCancelled` will run on a 30-second background context.

---

### Pushing a Retriable Job

Imagine you have a function that calls an external HTTP service and you want to retry on any error for up to 10 minutes total, using exponential backoff:

```go
type MyResult struct {
    Data string
}

job := promise.Job[MyResult]{
    Name: "fetch-user-data",
    Operation: func(ctx context.Context) (MyResult, error) {
        // Attempt to fetch from some HTTP endpoint
        resp, err := http.Get("https://api.example.com/data")
        if err != nil {
            return MyResult{}, err
        }
        defer resp.Body.Close()
        if resp.StatusCode != 200 {
            return MyResult{}, fmt.Errorf("status %d", resp.StatusCode)
        }
        var result MyResult
        json.NewDecoder(resp.Body).Decode(&result)
        return result, nil
    },
    OnSuccess: func(ctx context.Context, result MyResult) error {
        log.Info(ctx, "fetched data", zap.String("data", result.Data))
        return nil
    },
    OnRetry: func(ctx context.Context, err error) {
        log.Warn(ctx, "HTTP call failed, will retry", zap.Error(err))
    },
    OnFailure: func(ctx context.Context, err error) error {
        log.Error(ctx, "giving up on fetching data", zap.Error(err))
        // optional: do cleanup, notifications, etc.
        return nil
    },
}

params := promise.RetryParams{
    InitialInterval:     5 * time.Second,
    RandomizationFactor: 0.2,
    Multiplier:          2,
    MaxInterval:         1 * time.Minute,
    MaxElapsedTime:      10 * time.Minute,
}

promise.PushJob(ctx, logger, params, job)
```

* This will keep retrying until either it succeeds, or 10 minutes elapse.
* Each retry will wait somewhere between `5s` and `5s * (1 + randomizationFactor)` on the first attempt, then double (up to `1m`), etc.
* `OnRetry` logs each attempt; `OnFailure` runs once after all retries have been exhausted.

---

### Pushing a Retriable Job with a Retry Limit

If you prefer to stop after, say, 3 attempts (instead of waiting the full 10m):

```go
maxAttempts := int32(3)
promise.PushJobWithRetryLimit(ctx, logger, params, job, maxAttempts)
```

* In this mode, as soon as `attempt >= 3`, the backoff loop returns a permanent error and calls `OnFailure`.
* The `MaxElapsedTime` is still in effect, but once the attempt count hits 3, it stops immediately (even if the total elapsed time is small).

---

## Deep Dive: How It All Fits Together

### Semaphore-Based Worker Pool

* We declare a package‐level variable `var globalWorkerPool *workerPool`.
* `InitializeGlobalWorkerPool(maxWorkers int)` will assign a `workerPool{sem: make(chan struct{}, maxWorkers)}` only the first time it is called (using `sync.Once`).
* Every call to `ExecuteRoutine(...)` checks:

  * If `globalWorkerPool != nil`, it calls `globalWorkerPool.executeRoutine`.
  * Otherwise, it spawns a raw `go newRoutineRunnerFunc(...)()`.

Inside `executeRoutine`:

1. `case wp.sem <- struct{}{}` attempts to acquire a token.
2. If acquired, we launch the actual runner in a new goroutine, and defer releasing that token once the routine completes.
3. If `ctx.Done()` is already closed, we log an error and drop the routine.

This pattern guarantees that at most `maxWorkers` routines are running the “core” logic (`Operation`) concurrently. Any extra attempts to `ExecuteRoutine` will block at the semaphore until a slot frees up.

---

### Routine Execution Lifecycle

1. **Random jitter** (if `RandomDelayMax > 0`):

   * We generate 8 random bytes, assemble them into an `int64`, and take `n % int64(RandomDelayMax)`.
   * If the parent context is canceled during this jitter, we simply return without running `Operation`.

2. **Timeout enforcement** (if `NoWait == false`):

   * We create a `time.NewTimer(timeout)`, defaulting to 5m if `Timeout <= 0`.
   * In the `select` we wait for:

     * `done` (the operation finished).
     * `panicCh` (the operation panicked).
     * `timeoutCh` (the timer fired).
     * `parentCtx.Done()`.

3. **Panic capture**:

   * `executeOperation` is invoked in its own goroutine with a `defer` that recovers any panic and pushes the value onto `panicCh`.
   * In the `select`, reading from `panicCh` logs the panic and does not call `OnCancelled`.

4. **Cancellation & Cleanup**:

   * If the routine times out or the parent context is canceled, `handleRoutineTermination` logs `“routine timed out”` (or `“context cancelled”`) and invokes `OnCancelled` inside a `context.WithTimeout(context.Background(), 30s)`.
   * Any panic inside `OnCancelled` is also captured and logged—so cleanup code cannot crash the entire process.

---

### Exponential Backoff & Retry

* **`newExponentialBackoff(params)`** constructs a `*backoff.ExponentialBackOff` with the given parameters.

* In `createRetryOperation` (unlimited attempts):

  1. We do `ctx, cancel := context.WithTimeout(parentCtx, params.MaxElapsedTime)`. This ensures the entire retry loop cannot exceed `MaxElapsedTime`.
  2. We define an `operation(ctx) error` that (1) calls `job.Operation`, (2) on success calls `job.OnSuccess`, and (3) returns anything else up.
  3. We define a `notify(err, delay)` callback that (a) calls `job.OnRetry`, and (b) logs a warning (with job name, error, and delay).
  4. We call `backoff.RetryNotify(wrapOperation(ctx, operation), eb, notify)`.

     * `wrapOperation` immediately returns a permanent error if `ctx.Err() != nil`, so if the timeout is reached at any point, the backoff loop stops instantly.
  5. Once `RetryNotify` returns (either success or a permanent error), we call `handleFinalJobState`, which either logs “job succeeded” or “job failed” and calls `job.OnFailure` on a detached context.

* In `createLimitedRetryOperation` (hard attempt limit):

  * We keep an `atomic.Int32` counter `attempt`.
  * `operation(ctx)` first checks `if attempt >= maxAttempts`, in which case it returns a `backoff.Permanent(...)` error. Otherwise it runs the real `job.Operation`.
  * `notify` increments `attempt` (atomically) before logging the retry.
  * `limitedOp()` does a final `if attempt >= maxAttempts` check, or if `ctx.Err() != nil`.
  * Once `backoff.RetryNotify` returns, `handleFinalJobState` is invoked just as above.

---

### Failure, Retry, and Cancellation Handlers

* **`OnRetry(ctx, err)`** (optional):

  * Called in the retry loop immediately before each backoff wait.
  * Useful for sending metrics (e.g., “this job has retried 3 times due to error X”).

* **`OnSuccess(ctx, T)`** (optional):

  * Called once, right after `Operation` returns successfully (error == `nil`).
  * If it itself returns an error, that error is treated as a failure (and will be retried).

* **`OnFailure(ctx, err)`** (optional):

  * For a `Job[T]`, invoked in two cases:

    1. In unlimited‐retry mode, when total elapsed time > `MaxElapsedTime`, or if the `Operation` returns a `backoff.Permanent` error.
    2. In limited‐retry mode, when `attempt >= maxAttempts`.
  * Always runs on a new `context.Background()` so it can complete cleanup even if parent is gone (no `ctx.Err()` to worry about).
  * If `OnFailure` returns an error, that error is logged, but not retried.

* **`OnCancelled(ctx, log)`** for a `Routine`:

  * If a routine’s parent context is cancelled or times out, `OnCancelled` runs on `context.Background()` with a 30s timeout.
  * Any panic in `OnCancelled` is caught and logged.

---

## Configuration & Default Parameters

* **Timeout defaults** for a `Routine` (if you do not explicitly set `Timeout`):

  * `5 * time.Minute` is used if `Timeout <= 0` and `NoWait == false`.
  * If you set `NoWait = true`, there is no timeout.

* **RetryParams defaults** if you pass zero-values:

  ```go
  if InitialInterval == 0 {
      InitialInterval = 10 * time.Second
  }
  if RandomizationFactor == 0 {
      RandomizationFactor = 0.1
  }
  if Multiplier == 0 {
      Multiplier = 5
  }
  if MaxInterval == 0 {
      MaxInterval = 24 * time.Hour
  }
  if MaxElapsedTime == 0 {
      MaxElapsedTime = 7 * 24 * time.Hour
  }
  ```

  * So, an empty `RetryParams{}` effectively “retries for up to one week, starting at 10s and multiplying by 5 each time (capped at 24h).”

---

## Logging Behavior

All logging is done via `logit.Logger`. Whenever you call `ExecuteRoutine` or `PushJob`, you pass in a `logit.Logger` instance. Internally:

1. A sub‐logger is created with `.Named("routine."+Name)` before calling the user‐supplied Operation.
2. On each retry, a `.Warn(…)` is logged with fields:

   * `job-name`
   * `error`
   * `delay`
   * (and for limited-retry) `attempt` & `max_attempts`
3. On final success, `.Info(ctx, "job succeeded", zap.String("job-name", …))`.
4. On final failure, `.Error(ctx, "job failed", …)`.

If a routine panics, it logs `.Error(ctx, "routine panicked", …)`. If cleanup panics, it logs `.Error(ctx, "OnCancelled panicked", …)`.

---

## Thread Safety & Concurrency Details

* The global worker pool (`globalWorkerPool`) is protected by `sync.Once`. Once initialized, multiple goroutines calling `ExecuteRoutine` will safely block on or acquire from `sem`.
* All `Job` retry counters (`attempt`) are managed via `atomic.Int32`, so they are safe if somehow the same retry callback is shared between multiple routines (though usually each `PushJobWithRetryLimit` has its own `attempt`).
* The only global mutable state is `globalWorkerPool`; after calling `InitializeGlobalWorkerPool`, no further synchronization is needed beyond channel blocking.

---

## When to Use This Package

* **You need consistent concurrency limits** across your entire service (e.g., “no more than 20 HTTP calls at once,” “no more than 5 provisioning tasks concurrently,” etc.).
* **You want built-in exponential backoff with flexible hooks** for success, retry, and failure.
* **You prefer a single, named context “routine”** that can optionally inject startup delays, track timeouts, and always run cleanup if cancelled.
* **You want a generic, type‐safe job abstraction** (`Job[T]`) instead of manually wiring together `for` loops + `time.Sleep` + `select{ctx.Done()}` + `log` + counters.

In short, if your service does background tasks, retries external calls, and needs “fire-and-forget” structure with good logging and cleanup guarantees, this package is a good fit.

---

## Summary

* **Worker Pool**: call `InitializeGlobalWorkerPool(N)` once to cap parallelism.
* **Routine**: small building block for launching a function with:

  * Name (for logs)
  * Optional jitter (`RandomDelayMax`)
  * Optional timeout (`Timeout`, unless `NoWait == true`)
  * Cleanup hook (`OnCancelled`)
* **Job\[T]**: higher‐level pattern wrapping `Operation(ctx) (T, error)` into:

  * Exponential backoff (`RetryParams`)
  * Retry hook (`OnRetry`)
  * Success hook (`OnSuccess`)
  * Failure hook (`OnFailure`)
  * Optionally limit attempts via `PushJobWithRetryLimit`

With these pieces, you get a consistent, thread-safe way to run background tasks under concurrency constraints, complete with retries, timeouts, and graceful cleanup.
