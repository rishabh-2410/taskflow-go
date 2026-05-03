# Taskflow Go

`taskflow-go` is a simple Go program that demonstrates a concurrent job processing workflow.

At runtime, the program:

- creates a Redis-backed job queue connection
- starts a fixed number of worker goroutines
- pushes jobs into a Redis list
- retries failed jobs with exponential backoff
- waits until every job finishes with either `SUCCESS` or `FAILED`

This repository is still intentionally small, but it is now split into packages for config, queue, worker, processor, and models.

## What This Program Does

The application simulates a simple task runner.

Each job has:

- an `ID`
- a `Name`
- a `RetryCount`
- a `Status`

Workers continuously read from the shared queue. In the current version, that queue is backed by Redis. When a worker receives a job, it marks the job as `RUNNING` and calls the processor. If processing fails, the worker retries the same job until it either succeeds or reaches the retry limit.

The current implementation uses a simulated processor that randomly succeeds or fails with a 50/50 outcome. This makes the program useful for understanding concurrency, worker pools, retry loops, and backoff timing.

## Current Configuration

These values are hard-coded in the program:

| Setting | Value | Meaning |
| --- | ---: | --- |
| `WorkerPool` | `3` | Three worker goroutines process jobs in parallel |
| `QueueCapacity` | `10` | Ten jobs are seeded into the queue on startup |
| `MaxRetries` | `5` | A job gets up to five total attempts |
| `RedisAddr` | `localhost:6379` | Redis server address |
| `RedisQueueName` | `jobs` | Redis list used as the queue |
| `RedisPopWait` | `5s` | Blocking wait time for each pop attempt |

## High-Level Architecture

```mermaid
flowchart LR
    A["main() starts"] --> B["Create sync.WaitGroup"]
    B --> C["Load default config"]
    C --> D["Connect to Redis"]
    D --> E["Start 3 worker goroutines"]
    E --> F["Create 10 jobs"]
    F --> G["LPUSH jobs into Redis list"]
    G --> H["Workers BRPOP jobs concurrently"]
    H --> I["Each job succeeds or fails after retries"]
    I --> J["wg.Done() for every completed job"]
    J --> K["wg.Wait() unblocks"]
    K --> L["Log: All jobs completed"]
```

## Components

### `Job`

`Job` is the data model for a single unit of work.

| Field | Type | Purpose |
| --- | --- | --- |
| `ID` | `int` | Numeric identifier for the job |
| `Name` | `string` | Human-readable job name such as `job-4` |
| `RetryCount` | `int` | Tracks the current attempt number |
| `Status` | `string` | Stores the current state of the job |

### Job Status Values

The program uses four status constants:

| Status | Meaning |
| --- | --- |
| `PENDING` | The job has been created and queued |
| `RUNNING` | A worker has picked up the job |
| `SUCCESS` | The job finished successfully |
| `FAILED` | The job used all retry attempts and still failed |

## Execution Flow

The sequence below matches the logic in `cmd/taskflow/app.go` and the worker package. It shows startup plus a representative processing cycle for the workers. In practice, each worker keeps repeating the receive-process-complete loop while polling Redis for more jobs.

```mermaid
sequenceDiagram
    participant Main as main()
    participant Redis as Redis Queue
    participant W1 as Worker 1
    participant W2 as Worker 2
    participant W3 as Worker 3
    participant WG as WaitGroup

    Main->>WG: Initialize
    Main->>Redis: Connect and verify with PING
    Main->>W1: Start goroutine
    Main->>W2: Start goroutine
    Main->>W3: Start goroutine

    loop For each job
        Main->>WG: Add(1)
        Main->>Redis: LPUSH *Job
    end

    par Concurrent workers
        W1->>Redis: BRPOP job
        Redis-->>W1: *Job
        W1->>W1: Process with retries
        W1->>WG: Done()
    and
        W2->>Redis: BRPOP job
        Redis-->>W2: *Job
        W2->>W2: Process with retries
        W2->>WG: Done()
    and
        W3->>Redis: BRPOP job
        Redis-->>W3: *Job
        W3->>W3: Process with retries
        W3->>WG: Done()
    end

    Main->>WG: Wait()
    WG-->>Main: All jobs finished
    Main->>Main: Log completion
```

## Worker Lifecycle

Each worker runs the same loop and polls the same Redis-backed queue:

```mermaid
flowchart TD
    A["Worker starts"] --> B["Call jobQueue.Pop()"]
    B --> C{"Job received?"}
    C -- "No, context cancelled" --> D["Worker exits"]
    C -- "No, no job available yet" --> B
    C -- "Yes" --> E["Set status = RUNNING"]
    E --> F["Set RetryCount for current attempt"]
    F --> G["Call processor.Process(ctx, job)"]
    G --> H{"Was processing successful?"}
    H -- "Yes" --> I["Set status = SUCCESS"]
    I --> J["Log final status"]
    J --> K["wg.Done()"]
    K --> B
    H -- "No" --> L{"Last allowed attempt?"}
    L -- "No" --> M["Sleep with exponential backoff"]
    M --> F
    L -- "Yes" --> N["Set status = FAILED"]
    N --> J
```

## Job State Diagram

```mermaid
stateDiagram-v2
    [*] --> PENDING
    PENDING --> RUNNING: worker picks job
    RUNNING --> SUCCESS: process(job) returns nil
    RUNNING --> RUNNING: retry after backoff
    RUNNING --> FAILED: final attempt fails
    SUCCESS --> [*]
    FAILED --> [*]
```

## Retry and Backoff Behavior

When a job fails but still has attempts remaining, the worker waits before retrying.

The backoff duration is calculated as:

```text
1 << (attempt - 1)
```

That produces this timing pattern:

| Attempt | Backoff before next retry |
| --- | ---: |
| 1 | 1 second |
| 2 | 2 seconds |
| 3 | 4 seconds |
| 4 | 8 seconds |

If the fifth attempt still fails, the job is marked `FAILED` and the worker moves on.

## Project Structure

```text
taskflow-go/
├── cmd/
│   └── taskflow/
│       └── app.go
├── internal/
│   ├── apperrors/
│   ├── config/
│   ├── models/
│   ├── processor/
│   ├── queue/
│   └── worker/
├── go.mod
├── go.sum
└── README.md
```

## How To Run

### Requirements

- Go `1.24.5`
- Redis running on `localhost:6379`
- Redis password set to `mypassword`

### Command

```bash
go run ./cmd/taskflow
```

## What You Will See

The logs show the worker pool operating in parallel. A typical run includes:

- startup logs
- Redis connection setup
- workers picking jobs
- retry messages for failed attempts
- success or final failure status for each job
- a final `All jobs completed` message

Example log shape:

```text
Starting taskflow...
Initialized wait group
[Worker-3] picked job job-0
[Attempt-1] [Job-0] failed: Unable to process job, backing off for 1s
Job-0 finished successfully
[Worker-3] finished job job-0, Status: SUCCESS
All jobs completed
```

## Summary

This project is a focused example of a concurrent worker-queue system in Go. It shows how Redis, goroutines, retry loops, exponential backoff, and `sync.WaitGroup` work together to process a fixed batch of jobs and wait for the entire batch to finish.
