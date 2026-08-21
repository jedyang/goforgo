# 11.5 Go Worker Pool (工作池)

> Worker Pool 是 Go 并发编程中的经典模式：一组固定数量的 worker goroutine 从共享的 job channel 中取任务执行，将结果写入 result channel。这种方式控制了并发度，避免了无限制创建 goroutine 带来的资源耗尽问题。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | Job / Result 结构体设计 | 定义任务输入和输出，携带元数据 |
| 2 | WorkerPool 结构体封装 | 将 worker 数量、channel、context、WaitGroup 封装为一体 |
| 3 | Worker 核心循环 | `for + select` 从 jobQueue 取任务，处理，发结果 |
| 4 | Context 感知的任务处理 | `processJob` 中用 `select` 监听 `ctx.Done()` 支持取消 |
| 5 | 非阻塞任务提交 | `SubmitJob` 用 `select + default` 队列满时立即返回错误 |
| 6 | 优雅关闭 | `close(jobQueue)` → worker 退出 → `wg.Wait()` → `cancel()` → `close(resultQueue)` |
| 7 | 配合超时的 Worker Pool | 替换 context 为 `WithTimeout`，超时自动取消所有 worker |

---

## 1. Job / Result 结构体设计

定义清晰的任务输入和输出结构，是 Worker Pool 的数据基础。

```go
type Job struct {
    ID       int
    Data     string
    Priority int
}

type Result struct {
    JobID    int
    Output   string
    Duration time.Duration
    WorkerID int
    Error    error
}
```

**要点**：
- `Job` 携带任务 ID、数据和优先级等元信息
- `Result` 携带执行结果、耗时、哪个 worker 处理的、以及可能的错误
- `Error` 字段允许单个任务失败不影响整个池

---

## 2. WorkerPool 结构体封装

将 worker pool 的所有状态封装为一个结构体，提供清晰的创建和操作接口。

```go
type WorkerPool struct {
    numWorkers  int
    jobQueue    chan Job
    resultQueue chan Result
    ctx         context.Context
    cancel      context.CancelFunc
    wg          sync.WaitGroup
}

func NewWorkerPool(numWorkers, queueSize int) *WorkerPool {
    ctx, cancel := context.WithCancel(context.Background())

    return &WorkerPool{
        numWorkers:  numWorkers,
        jobQueue:    make(chan Job, queueSize),
        resultQueue: make(chan Result, queueSize),
        ctx:         ctx,
        cancel:      cancel,
    }
}
```

**要点**：
- `jobQueue` — 带缓冲的 channel，生产者提交任务，消费者（worker）取任务
- `resultQueue` — 带缓冲的 channel，worker 写入结果，调用方读取结果
- `ctx/cancel` — 控制所有 worker 的生命周期
- `wg` — 等待所有 worker 退出
- `queueSize` 控制缓冲区大小，防止任务积压过多

---

## 3. Worker 核心循环

每个 worker 运行一个 `for + select` 循环，从 jobQueue 取任务、处理、发结果。

```go
func (wp *WorkerPool) Start() {
    fmt.Printf("Starting worker pool with %d workers\n", wp.numWorkers)

    for i := 1; i <= wp.numWorkers; i++ {
        wp.wg.Add(1)
        go wp.worker(i)
    }
}

func (wp *WorkerPool) worker(id int) {
    defer wp.wg.Done()
    fmt.Printf("Worker %d started\n", id)

    for {
        select {
        case job, ok := <-wp.jobQueue:
            if !ok {
                // channel 关闭，没有更多任务了
                fmt.Printf("Worker %d: Job queue closed\n", id)
                return
            }

            result := wp.processJob(job, id)

            // 发送结果时也检查 context
            select {
            case wp.resultQueue <- result:
                // 结果发送成功
            case <-wp.ctx.Done():
                fmt.Printf("Worker %d: Context cancelled while sending result\n", id)
                return
            }

        case <-wp.ctx.Done():
            fmt.Printf("Worker %d: Context cancelled\n", id)
            return
        }
    }
}
```

**执行结果**：

```
Worker 3 started
Worker 3: Processing job 1 (data: process image, priority: 1)
Worker 2 started
Worker 2: Processing job 2 (data: send email, priority: 2)
Worker 1 started
Worker 1: Processing job 3 (data: backup data, priority: 1)
Worker 3: Processing job 4 (data: generate report, priority: 3)
Job 1 completed by worker 3: Processed 'process image' with priority 1 (took 290.3458ms)
Worker 1: Processing job 5 (data: update database, priority: 2)
```

**要点**：
- `for + select` 是 worker 的标准循环模式
- `job, ok := <-wp.jobQueue` — `ok` 为 `false` 表示 channel 已关闭，worker 应退出
- 发送结果时也监听 `ctx.Done()`，避免死锁
- Worker 3 先完成 job 1 后立即取 job 4，体现 worker 的复用

---

## 4. Context 感知的任务处理

`processJob` 内部用 `select` 同时监听工作完成和 context 取消，使长时间运行的任务可被中断。

```go
func (wp *WorkerPool) processJob(job Job, workerID int) Result {
    start := time.Now()

    fmt.Printf("Worker %d: Processing job %d (data: %s, priority: %d)\n",
        workerID, job.ID, job.Data, job.Priority)

    workDuration := time.Duration(rand.Intn(1000)+200) * time.Millisecond

    select {
    case <-time.After(workDuration):
        output := fmt.Sprintf("Processed '%s' with priority %d", job.Data, job.Priority)
        return Result{
            JobID:    job.ID,
            Output:   output,
            Duration: time.Since(start),
            WorkerID: workerID,
            Error:    nil,
        }
    case <-wp.ctx.Done():
        return Result{
            JobID:    job.ID,
            Output:   "",
            Duration: time.Since(start),
            WorkerID: workerID,
            Error:    wp.ctx.Err(),
        }
    }
}
```

**要点**：
- `time.After(workDuration)` 模拟实际工作耗时（200ms~1200ms 随机）
- `ctx.Done()` 先触发时返回带 Error 的 Result，而不是直接 panic
- Error 中记录 `ctx.Err()`，调用方可区分超时取消和手动取消

---

## 5. 非阻塞任务提交

`SubmitJob` 用 `select + default` 实现非阻塞提交：队列满时立即返回错误，而不是阻塞等待。

```go
func (wp *WorkerPool) SubmitJob(job Job) error {
    select {
    case wp.jobQueue <- job:
        return nil
    case <-wp.ctx.Done():
        return wp.ctx.Err()
    default:
        return fmt.Errorf("job queue is full")
    }
}
```

**要点**：
- `default` 分支：当 jobQueue 缓冲区已满且没有 worker 在等待时，立即返回 `"job queue is full"` 错误
- `ctx.Done()` 分支：pool 已关闭，拒绝新任务
- 对比：如果直接 `wp.jobQueue <- job`，队列满时会阻塞调用方

---

## 6. 优雅关闭

关闭顺序至关重要：先关 jobQueue 信号通知 → 等 worker 完成 → 再关 context 和 resultQueue。

```go
func (wp *WorkerPool) Stop() {
    fmt.Println("Stopping worker pool...")

    // 1. 关闭 job queue，通知 worker 没有新任务了
    close(wp.jobQueue)

    // 2. 等待所有 worker 处理完当前任务并退出
    wp.wg.Wait()

    // 3. 取消 context，清理资源
    wp.cancel()

    // 4. 关闭 result queue
    close(wp.resultQueue)

    fmt.Println("Worker pool stopped")
}
```

**执行结果**：

```
Stopping worker pool...
Worker 1: Job queue closed
Worker 2: Job queue closed
Worker 3: Job queue closed
Worker pool stopped
```

**要点**：
- **必须先 `close(jobQueue)`**：worker 通过 `ok` 判断 channel 关闭，处理完剩余任务后正常退出
- **必须 `wg.Wait()`**：确保所有 worker 退出后再关闭 resultQueue，否则 worker 向已关闭的 channel 发送数据会 panic
- **最后 `close(resultQueue)`**：通知结果消费方没有更多结果了
- 关闭顺序错误会导致 panic 或 goroutine 泄漏

---

## 7. 配合超时的 Worker Pool

通过替换 context 为 `WithTimeout`，可以让整个 worker pool 在指定时间后自动停止。

```go
// 创建 worker pool
timeoutPool := NewWorkerPool(2, 5)

// 替换 context 为带超时的版本
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
timeoutPool.ctx = ctx
timeoutPool.cancel = cancel

timeoutPool.Start()

// 提交任务
timeoutJobs := []Job{
    {ID: 21, Data: "quick task", Priority: 1},
    {ID: 22, Data: "slow task", Priority: 1},
    {ID: 23, Data: "medium task", Priority: 1},
}

for _, job := range timeoutJobs {
    err := timeoutPool.SubmitJob(job)
    if err != nil {
        fmt.Printf("Failed to submit timeout job %d: %v\n", job.ID, err)
    } else {
        fmt.Printf("Submitted timeout job %d\n", job.ID)
    }
}

// 收集结果
resultCount := 0
for {
    result, ok := timeoutPool.GetResult()
    if !ok {
        fmt.Println("Result collection stopped (timeout or pool closed)")
        break
    }

    resultCount++
    if result.Error != nil {
        fmt.Printf("Timeout job %d failed: %v\n", result.JobID, result.Error)
    } else {
        fmt.Printf("Timeout job %d completed: %s\n", result.JobID, result.Output)
    }

    if resultCount >= len(timeoutJobs) {
        break
    }
}

timeoutPool.Stop()
```

**执行结果**：

```
=== Worker Pool with Timeout ===
Starting worker pool with 2 workers
Submitting jobs with timeout...
Submitted timeout job 21
Submitted timeout job 22
Submitted timeout job 23

Collecting results with timeout...
Worker 2 started
Worker 2: Processing job 21 (data: quick task, priority: 1)
Worker 1 started
Worker 1: Processing job 22 (data: slow task, priority: 1)
Worker 2: Processing job 23 (data: medium task, priority: 1)
Timeout job 21 completed: Processed 'quick task' with priority 1
Timeout job 22 completed: Processed 'slow task' with priority 1
Timeout job 23 completed: Processed 'medium task' with priority 1
Stopping worker pool...
Worker 1: Job queue closed
Worker 2: Job queue closed
Worker pool stopped
```

**要点**：
- 此例中所有任务在 2s 超时前完成，所以全部正常返回
- 如果某个任务耗时超过 2s，`ctx.Done()` 会先触发，任务返回带 `DeadlineExceeded` 错误的 Result
- Worker 在执行任务和等待任务时都会检查 context

---

## Worker Pool 架构图

```
                  SubmitJob()
                      │
                      ▼
               ┌──────────────┐
  Producer ──► │  jobQueue    │ ◄── 带缓冲 channel
               └──────┬───────┘
                      │
           ┌──────────┼──────────┐
           ▼          ▼          ▼
       Worker 1   Worker 2   Worker 3    ← 固定数量的 goroutine
           │          │          │
           ▼          ▼          ▼
       processJob  processJob  processJob  ← 可被 context 取消
           │          │          │
           └──────────┼──────────┘
                      │
                      ▼
               ┌──────────────┐
               │ resultQueue  │ ──► Consumer (GetResult)
               └──────────────┘
```

---

## 完整可运行代码

```go
// worker_pools.go
// Learn how to implement worker pools for concurrent task processing

package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Job struct {
	ID       int
	Data     string
	Priority int
}

type Result struct {
	JobID    int
	Output   string
	Duration time.Duration
	WorkerID int
	Error    error
}

type WorkerPool struct {
	numWorkers  int
	jobQueue    chan Job
	resultQueue chan Result
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

func NewWorkerPool(numWorkers, queueSize int) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &WorkerPool{
		numWorkers:  numWorkers,
		jobQueue:    make(chan Job, queueSize),
		resultQueue: make(chan Result, queueSize),
		ctx:         ctx,
		cancel:      cancel,
	}
}

func (wp *WorkerPool) Start() {
	fmt.Printf("Starting worker pool with %d workers\n", wp.numWorkers)

	for i := 1; i <= wp.numWorkers; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}
}

func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()
	fmt.Printf("Worker %d started\n", id)

	for {
		select {
		case job, ok := <-wp.jobQueue:
			if !ok {
				fmt.Printf("Worker %d: Job queue closed\n", id)
				return
			}

			result := wp.processJob(job, id)

			select {
			case wp.resultQueue <- result:
			case <-wp.ctx.Done():
				fmt.Printf("Worker %d: Context cancelled while sending result\n", id)
				return
			}

		case <-wp.ctx.Done():
			fmt.Printf("Worker %d: Context cancelled\n", id)
			return
		}
	}
}

func (wp *WorkerPool) processJob(job Job, workerID int) Result {
	start := time.Now()

	fmt.Printf("Worker %d: Processing job %d (data: %s, priority: %d)\n",
		workerID, job.ID, job.Data, job.Priority)

	workDuration := time.Duration(rand.Intn(1000)+200) * time.Millisecond

	select {
	case <-time.After(workDuration):
		output := fmt.Sprintf("Processed '%s' with priority %d", job.Data, job.Priority)
		return Result{
			JobID:    job.ID,
			Output:   output,
			Duration: time.Since(start),
			WorkerID: workerID,
			Error:    nil,
		}
	case <-wp.ctx.Done():
		return Result{
			JobID:    job.ID,
			Output:   "",
			Duration: time.Since(start),
			WorkerID: workerID,
			Error:    wp.ctx.Err(),
		}
	}
}

func (wp *WorkerPool) SubmitJob(job Job) error {
	select {
	case wp.jobQueue <- job:
		return nil
	case <-wp.ctx.Done():
		return wp.ctx.Err()
	default:
		return fmt.Errorf("job queue is full")
	}
}

func (wp *WorkerPool) GetResult() (Result, bool) {
	select {
	case result := <-wp.resultQueue:
		return result, true
	case <-wp.ctx.Done():
		return Result{}, false
	}
}

func (wp *WorkerPool) Stop() {
	fmt.Println("Stopping worker pool...")

	close(wp.jobQueue)
	wp.wg.Wait()
	wp.cancel()
	close(wp.resultQueue)

	fmt.Println("Worker pool stopped")
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("=== Basic Worker Pool ===")

	pool := NewWorkerPool(3, 10)
	pool.Start()

	jobs := []Job{
		{ID: 1, Data: "process image", Priority: 1},
		{ID: 2, Data: "send email", Priority: 2},
		{ID: 3, Data: "backup data", Priority: 1},
		{ID: 4, Data: "generate report", Priority: 3},
		{ID: 5, Data: "update database", Priority: 2},
	}

	fmt.Println("Submitting jobs...")
	for _, job := range jobs {
		err := pool.SubmitJob(job)
		if err != nil {
			fmt.Printf("Failed to submit job %d: %v\n", job.ID, err)
		} else {
			fmt.Printf("Submitted job %d\n", job.ID)
		}
	}

	fmt.Println("\nCollecting results...")
	for i := 0; i < len(jobs); i++ {
		result, ok := pool.GetResult()
		if !ok {
			fmt.Println("No more results available")
			break
		}

		if result.Error != nil {
			fmt.Printf("Job %d failed: %v (took %v)\n",
				result.JobID, result.Error, result.Duration)
		} else {
			fmt.Printf("Job %d completed by worker %d: %s (took %v)\n",
				result.JobID, result.WorkerID, result.Output, result.Duration)
		}
	}

	pool.Stop()

	fmt.Println("\n=== Worker Pool with Timeout ===")

	timeoutPool := NewWorkerPool(2, 5)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	timeoutPool.ctx = ctx
	timeoutPool.cancel = cancel

	timeoutPool.Start()

	timeoutJobs := []Job{
		{ID: 21, Data: "quick task", Priority: 1},
		{ID: 22, Data: "slow task", Priority: 1},
		{ID: 23, Data: "medium task", Priority: 1},
	}

	fmt.Println("Submitting jobs with timeout...")
	for _, job := range timeoutJobs {
		err := timeoutPool.SubmitJob(job)
		if err != nil {
			fmt.Printf("Failed to submit timeout job %d: %v\n", job.ID, err)
		} else {
			fmt.Printf("Submitted timeout job %d\n", job.ID)
		}
	}

	fmt.Println("\nCollecting results with timeout...")
	resultCount := 0
	for {
		result, ok := timeoutPool.GetResult()
		if !ok {
			fmt.Println("Result collection stopped (timeout or pool closed)")
			break
		}

		resultCount++
		if result.Error != nil {
			fmt.Printf("Timeout job %d failed: %v\n", result.JobID, result.Error)
		} else {
			fmt.Printf("Timeout job %d completed: %s\n", result.JobID, result.Output)
		}

		if resultCount >= len(timeoutJobs) {
			break
		}
	}

	timeoutPool.Stop()

	fmt.Println("\nWorker pool examples completed")
}
```

运行方式：

```bash
go run worker_pools.go
```
