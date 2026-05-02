# Taskflow Go

`taskflow-go` is a simple Go program that demonstrates a concurrent job processing workflow.

At runtime, the program:

- creates a buffered job queue
- starts a fixed number of worker goroutines
- pushes jobs into the queue
- retries failed jobs with exponential backoff
- waits until every job finishes with either `SUCCESS` or `FAILED`

This repository is intentionally compact. The full implementation lives in `app.go`.

## What This Program Does

The application simulates a simple task runner.

Each job has:

- an `ID`
- a `Name`
- a `RetryCount`
- a `Status`

Workers continuously read from the shared queue. When a worker receives a job, it marks the job as `RUNNING` and calls `process(job)`. If processing fails, the worker retries the same job until it either succeeds or reaches the retry limit.

The current implementation uses a simulated processor that randomly succeeds or fails with a 50/50 outcome. This makes the program useful for understanding concurrency, worker pools, retry loops, and backoff timing.

## Current Configuration

These values are hard-coded in the program:

| Setting | Value | Meaning |
| --- | ---: | --- |
| `WorkerPool` | `3` | Three worker goroutines process jobs in parallel |
| `QueueCapacity` | `10` | The buffered channel can hold ten jobs |
| `MaxRetries` | `5` | A job gets up to five total attempts |

## High-Level Architecture

```mermaid
flowchart LR
    A["main() starts"] --> B["Create sync.WaitGroup"]
    B --> C["Create buffered job queue"]
    C --> D["Start 3 worker goroutines"]
    D --> E["Create 10 jobs"]
    E --> F["Push jobs into queue"]
    F --> G["Close queue"]
    G --> H["Workers consume jobs concurrently"]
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

The sequence below matches the logic in `main()` and `worker()`. It shows startup plus a representative processing cycle for the workers. In practice, each worker keeps repeating the receive-process-complete loop until the queue is closed and empty.

```mermaid
sequenceDiagram
    participant Main as main()
    participant Queue as jobQueue
    participant W1 as Worker 1
    participant W2 as Worker 2
    participant W3 as Worker 3
    participant WG as WaitGroup

    Main->>WG: Initialize
    Main->>Queue: Create buffered channel
    Main->>W1: Start goroutine
    Main->>W2: Start goroutine
    Main->>W3: Start goroutine

    loop For each job
        Main->>WG: Add(1)
        Main->>Queue: Send *Job
    end

    Main->>Queue: Close channel

    par Concurrent workers
        W1->>Queue: Receive job
        Queue-->>W1: *Job
        W1->>W1: Process with retries
        W1->>WG: Done()
    and
        W2->>Queue: Receive job
        Queue-->>W2: *Job
        W2->>W2: Process with retries
        W2->>WG: Done()
    and
        W3->>Queue: Receive job
        Queue-->>W3: *Job
        W3->>W3: Process with retries
        W3->>WG: Done()
    end

    Main->>WG: Wait()
    WG-->>Main: All jobs finished
    Main->>Main: Log completion
```

## Worker Lifecycle

Each worker runs the same loop and listens to the same channel:

```mermaid
flowchart TD
    A["Worker starts"] --> B["Read from jobQueue"]
    B --> C{"Job received?"}
    C -- "No, queue closed and empty" --> D["Worker exits"]
    C -- "Yes" --> E["Set status = RUNNING"]
    E --> F["Set RetryCount for current attempt"]
    F --> G["Call process(job)"]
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
├── app.go
└── go.mod
```

## How To Run

### Requirements

- Go `1.24.5`

### Command

```bash
go run app.go
```

## What You Will See

The logs show the worker pool operating in parallel. A typical run includes:

- startup logs
- workers picking jobs
- retry messages for failed attempts
- success or final failure status for each job
- a final `All jobs completed` message

Example log shape:

```text
Starting taskflow...
Initialized wait group
Initialized queue (channel) for jobs
[Worker-3] picked job job-0
[Attempt-1] [Job-0] failed: Unable to process job, backing off for 1s
Job-0 finished successfully
[Worker-3] finished job job-0, Status: SUCCESS
All jobs completed
```

## Summary

This project is a focused example of a concurrent worker-queue system in Go. It shows how buffered channels, goroutines, retry loops, exponential backoff, and `sync.WaitGroup` work together to process a fixed batch of jobs and wait for the entire batch to finish.
