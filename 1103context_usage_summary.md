---
theme: default
themeName: "默认主题"
title: "1103context_usage_summary"
---

# 11.3 Go Context 使用 (Context Usage)

> Context 是 Go 中控制并发生命周期、传递请求级数据的核心机制。每个接收请求的函数都应该接受 `context.Context` 作为第一个参数。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | context.WithTimeout — 超时控制 | 到期自动取消，`ctx.Err()` 返回 `DeadlineExceeded` |
| 2 | context.WithCancel — 手动取消 | 调用 `cancel()` 主动取消，`ctx.Err()` 返回 `Canceled` |
| 3 | context.WithValue — 传递请求级数据 | 沿调用链向下传递值，不可修改只能覆盖 |
| 4 | select + ctx.Done() 感知取消 | 用 `select` 监听 `ctx.Done()` 通道实现取消感知 |
| 5 | Worker Pool 配合 Context | 工作池中的 worker 监听 context 实现优雅退出 |
| 6 | Context 继承与级联取消 | 父 context 取消时，所有子 context 自动取消 |

---

## 1. context.WithTimeout — 超时控制

`WithTimeout` 创建一个在指定时间后自动取消的 context。超时后 `ctx.Done()` 通道关闭，`ctx.Err()` 返回 `context.DeadlineExceeded`。

```go
func simulateWork(ctx context.Context, name string, duration time.Duration) error {
    fmt.Printf("%s: Starting work (duration: %v)\n", name, duration)

    select {
    case <-time.After(duration):
        fmt.Printf("%s: Work completed successfully\n", name)
        return nil
    case <-ctx.Done():
        fmt.Printf("%s: Work cancelled: %v\n", name, ctx.Err())
        return ctx.Err()
    }
}

func main() {
    // 创建 2 秒后自动超时的 context
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()

    operations := []struct {
        name     string
        duration time.Duration
    }{
        {"FastOp", 500 * time.Millisecond},   // 500ms，在 2s 内完成
        {"SlowOp", 3 * time.Second},          // 3s，超出 2s 超时，会被取消
        {"MediumOp", 1 * time.Second},        // 1s，在 2s 内完成
    }

    var wg sync.WaitGroup
    for _, op := range operations {
        wg.Add(1)
        go func(name string, duration time.Duration) {
            defer wg.Done()
            err := simulateWork(ctx, name, duration)
            if err != nil {
                fmt.Printf("%s failed: %v\n", name, err)
            }
        }(op.name, op.duration)
    }

    wg.Wait()
}
```

**执行结果**：

```
=== Context with Timeout ===
SlowOp: Starting work (duration: 3s)
FastOp: Starting work (duration: 500ms)
MediumOp: Starting work (duration: 1s)
FastOp: Work completed successfully
MediumOp: Work completed successfully
SlowOp: Work cancelled: context deadline exceeded
SlowOp failed: context deadline exceeded
```

**要点**：
- `context.WithTimeout(parent, duration)` 返回 `(ctx, cancel)`
- FastOp(500ms) 和 MediumOp(1s) 在 2s 超时前完成，正常返回
- SlowOp(3s) 超过 2s 超时，`ctx.Done()` 先触发，被取消
- `ctx.Err()` 返回 `context.DeadlineExceeded` 区分超时取消
- 即使超时会自动取消，也必须调用 `cancel()` 释放资源（`defer cancel()`）

---

## 2. context.WithCancel — 手动取消

`WithCancel` 创建一个可手动取消的 context。调用 `cancel()` 后，`ctx.Done()` 通道关闭，`ctx.Err()` 返回 `context.Canceled`。

```go
func processData(ctx context.Context, data []string) error {
    for i, item := range data {
        // 每次处理前检查 context 是否已取消
        select {
        case <-ctx.Done():
            fmt.Printf("Processing cancelled at item %d: %v\n", i, ctx.Err())
            return ctx.Err()
        default:
            // 继续处理
        }

        fmt.Printf("Processing item %d: %s\n", i+1, item)

        sleepDuration := time.Duration(rand.Intn(500)+200) * time.Millisecond
        select {
        case <-time.After(sleepDuration):
            // 工作完成
        case <-ctx.Done():
            fmt.Printf("Processing cancelled during item %d: %v\n", i+1, ctx.Err())
            return ctx.Err()
        }
    }

    fmt.Println("All data processed successfully")
    return nil
}

func main() {
    ctx2, cancel2 := context.WithCancel(context.Background())

    data := []string{"item1", "item2", "item3", "item4", "item5"}

    go func() {
        err := processData(ctx2, data)
        if err != nil {
            fmt.Printf("Data processing failed: %v\n", err)
        }
    }()

    // 1 秒后手动取消
    time.Sleep(1 * time.Second)
    fmt.Println("Cancelling data processing...")
    cancel2()

    time.Sleep(500 * time.Millisecond)
}
```

**执行结果**：

```
=== Context with Cancellation ===
Processing item 1: item1
Processing item 2: item2
Processing item 3: item3
Processing item 4: item4
Cancelling data processing...
Processing cancelled during item 4: context canceled
Data processing failed: context canceled
```

**要点**：
- `context.WithCancel(parent)` 返回 `(ctx, cancel)`，调用 `cancel()` 立即取消
- 处理循环中有两处检查取消：处理前（`select + default`）和处理中（`select + time.After`）
- 取消后 `ctx.Err()` 返回 `context.Canceled`
- 适用于"用户中断"、"条件满足后停止"等主动取消场景

---

## 3. context.WithValue — 传递请求级数据

`WithValue` 在 context 中存储键值对，沿调用链向下传递。子 context 可以覆盖父 context 中同 key 的值。

```go
func authenticatedOperation(ctx context.Context) error {
    // 从 context 中提取值，需要类型断言
    user, ok := ctx.Value("user").(string)
    if !ok {
        return fmt.Errorf("user not found in context")
    }

    requestID, ok := ctx.Value("requestID").(string)
    if !ok {
        requestID = "unknown"
    }

    fmt.Printf("[%s] User '%s' performing authenticated operation\n", requestID, user)

    select {
    case <-time.After(100 * time.Millisecond):
        fmt.Printf("[%s] Operation completed for user '%s'\n", requestID, user)
        return nil
    case <-ctx.Done():
        fmt.Printf("[%s] Operation cancelled for user '%s': %v\n", requestID, user, ctx.Err())
        return ctx.Err()
    }
}

func main() {
    baseCtx := context.Background()
    ctxWithUser := context.WithValue(baseCtx, "user", "alice")
    ctxWithRequestID := context.WithValue(ctxWithUser, "requestID", "req-12345")

    // 可以在已有值的基础上再加超时
    ctx3, cancel3 := context.WithTimeout(ctxWithRequestID, 5*time.Second)
    defer cancel3()

    operations2 := []string{"operation1", "operation2", "operation3"}

    for _, op := range operations2 {
        // 子 context 覆盖 requestID
        opCtx := context.WithValue(ctx3, "requestID", fmt.Sprintf("req-%s", op))
        err := authenticatedOperation(opCtx)
        if err != nil {
            fmt.Printf("Operation %s failed: %v\n", op, err)
        }
        time.Sleep(50 * time.Millisecond)
    }
}
```

**执行结果**：

```
=== Context with Values ===
[req-operation1] User 'alice' performing authenticated operation
[req-operation1] Operation completed for user 'alice'
[req-operation2] User 'alice' performing authenticated operation
[req-operation2] Operation completed for user 'alice'
[req-operation3] User 'alice' performing authenticated operation
[req-operation3] Operation completed for user 'alice'
```

**要点**：
- `context.WithValue(parent, key, value)` 创建包含新键值对的子 context
- `ctx.Value(key)` 返回 `interface{}`，需要类型断言：`val, ok := ctx.Value(key).(string)`
- 子 context 中相同 key 会覆盖父 context 的值（如 `requestID` 被每个操作覆盖）
- WithValue 可以和 WithTimeout/WithCancel 组合使用，形成 context 链
- **WithValue 仅用于请求级的跨 API 元数据**（request ID、用户信息、trace ID），不要用来传业务参数

---

## 4. select + ctx.Done() 感知取消

这是 context 取消机制的核心用法模式：在 `select` 中同时监听工作完成和 `ctx.Done()`，实现可取消的操作。

```go
select {
case <-time.After(duration):  // 工作正常完成
    return nil
case <-ctx.Done():            // context 被取消
    return ctx.Err()
}
```

**三种典型模式**：

```go
// 模式 1：可取消的等待
select {
case <-time.After(duration):
    // 完成
case <-ctx.Done():
    // 被取消
}

// 模式 2：循环中处理前检查（非阻塞）
select {
case <-ctx.Done():
    return ctx.Err()
default:
    // 继续处理
}

// 模式 3：发送结果时也检查取消
select {
case results <- result:
    // 发送成功
case <-ctx.Done():
    // 被取消
}
```

**要点**：
- 所有涉及阻塞的操作都应该配合 `ctx.Done()` 检查
- `default` 分支使 select 变为非阻塞检查
- 不要忽略 `ctx.Done()`，否则 goroutine 可能永远无法退出（goroutine 泄漏）

---

## 5. Worker Pool 配合 Context

Worker Pool 模式中，每个 worker 都监听 context，当 context 取消时所有 worker 优雅退出。

```go
func worker(ctx context.Context, id int, jobs <-chan string, results chan<- string) {
    for {
        select {
        case job, ok := <-jobs:
            if !ok {
                fmt.Printf("Worker %d: Job channel closed\n", id)
                return
            }

            fmt.Printf("Worker %d: Processing job '%s'\n", id, job)

            workDuration := time.Duration(rand.Intn(1000)+500) * time.Millisecond

            select {
            case <-time.After(workDuration):
                result := fmt.Sprintf("Worker %d completed '%s'", id, job)
                select {
                case results <- result:
                    fmt.Printf("Worker %d: Sent result\n", id)
                case <-ctx.Done():
                    fmt.Printf("Worker %d: Cancelled while sending result\n", id)
                    return
                }
            case <-ctx.Done():
                fmt.Printf("Worker %d: Job '%s' cancelled: %v\n", id, job, ctx.Err())
                return
            }

        case <-ctx.Done():
            fmt.Printf("Worker %d: Shutting down: %v\n", id, ctx.Err())
            return
        }
    }
}

func main() {
    ctx4, cancel4 := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel4()

    jobs := make(chan string, 10)
    results := make(chan string, 10)

    numWorkers := 3
    var workerWg sync.WaitGroup

    for i := 1; i <= numWorkers; i++ {
        workerWg.Add(1)
        go func(id int) {
            defer workerWg.Done()
            worker(ctx4, id, jobs, results)
        }(i)
    }

    jobList := []string{"job1", "job2", "job3", "job4", "job5", "job6"}
    go func() {
        for _, job := range jobList {
            select {
            case jobs <- job:
                fmt.Printf("Sent job: %s\n", job)
            case <-ctx4.Done():
                break
            }
            time.Sleep(200 * time.Millisecond)
        }
        close(jobs)
    }()

    go func() {
        for {
            select {
            case result, ok := <-results:
                if !ok {
                    return
                }
                fmt.Printf("Received result: %s\n", result)
            case <-ctx4.Done():
                return
            }
        }
    }()

    workerWg.Wait()
    close(results)
}
```

**执行结果**：

```
=== Worker Pool with Context ===
Sent job: job1
Worker 1: Processing job 'job1'
Sent job: job2
Worker 2: Processing job 'job2'
Sent job: job3
Worker 3: Processing job 'job3'
Worker 1: Sent result
Received result: Worker 1 completed 'job1'
Sent job: job4
Worker 1: Processing job 'job4'
Sent job: job5
Sent job: job6
Worker 3: Sent result
Received result: Worker 3 completed 'job3'
Worker 3: Processing job 'job5'
Worker 2: Sent result
Worker 2: Processing job 'job6'
Received result: Worker 2 completed 'job2'
Worker 2: Sent result
Worker 2: Job channel closed
Received result: Worker 2 completed 'job6'
Worker 1: Sent result
Worker 1: Job channel closed
Received result: Worker 1 completed 'job4'
Worker 3: Sent result
Worker 3: Job channel closed
```

**要点**：
- Worker 中有三层 select 监听 context：接收任务时、执行任务时、发送结果时
- context 超时或取消时，所有 worker 立即退出，不会卡在阻塞操作上
- 发送结果也需要检查 `ctx.Done()`，避免死锁
- Job channel 关闭后 worker 通过 `ok` 判断正常退出

---

## 6. Context 继承与级联取消

Context 形成树状继承关系：父 context 取消时，所有由它派生的子 context 都会自动取消。

```go
func main() {
    parentCtx, parentCancel := context.WithCancel(context.Background())

    // 子 context 继承父 context，额外加了超时
    childCtx, childCancel := context.WithTimeout(parentCtx, 2*time.Second)

    // 孙 context 继承子 context，额外加了值
    grandchildCtx := context.WithValue(childCtx, "level", "grandchild")

    go func() {
        select {
        case <-time.After(1 * time.Second):
            fmt.Println("Grandchild operation completed")
        case <-grandchildCtx.Done():
            fmt.Printf("Grandchild operation cancelled: %v\n", grandchildCtx.Err())
        }
    }()

    // 500ms 后取消父 context → 子和孙都会被取消
    time.Sleep(500 * time.Millisecond)
    fmt.Println("Cancelling parent context...")
    parentCancel()

    time.Sleep(100 * time.Millisecond)
    childCancel() // 清理
}
```

**执行结果**：

```
=== Context Best Practices ===
Testing context hierarchy:
Cancelling parent context...
Grandchild operation cancelled: context canceled
Context examples completed
```

**要点**：
- 父 context 取消 → 所有子、孙 context 自动取消（级联传播）
- 孙 context 的 `Done()` 通道在父 context 取消时立即关闭
- 子 context 的超时（2s）还没到，但因为父被取消了，所以子也提前取消
- 取消方向：只从父到子，不会从子到父
- 实际应用：HTTP 请求的 context 被取消时，所有下游的数据库查询、RPC 调用都会自动取消

---

## 关键对比：四种 Context 创建方式

| 创建方式 | 取消触发 | ctx.Err() | 典型场景 |
|---------|---------|-----------|---------|
| `context.Background()` | 永不取消 | 永远返回 nil | 根 context，main 函数、测试 |
| `WithCancel(parent)` | 调用 `cancel()` | `context.Canceled` | 用户中断、条件停止 |
| `WithTimeout(parent, d)` | 超时自动触发 | `context.DeadlineExceeded` | API 超时、操作限时 |
| `WithValue(parent, k, v)` | 不引入取消能力 | 继承父 context | 传递 request ID、用户信息 |

**通用规则**：
- Context 作为函数第一个参数传递，不要放在结构体中
- 不要传递 nil context，用 `context.TODO()` 代替
- 即使超时会自动取消，也必须调用 `cancel()` 释放资源
- `WithValue` 只传请求级元数据，不传业务参数

---

## 完整可运行代码

```go
// context_usage.go
// Learn how to use context for cancellation, timeouts, and passing values

package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func simulateWork(ctx context.Context, name string, duration time.Duration) error {
	fmt.Printf("%s: Starting work (duration: %v)\n", name, duration)

	select {
	case <-time.After(duration):
		fmt.Printf("%s: Work completed successfully\n", name)
		return nil
	case <-ctx.Done():
		fmt.Printf("%s: Work cancelled: %v\n", name, ctx.Err())
		return ctx.Err()
	}
}

func processData(ctx context.Context, data []string) error {
	for i, item := range data {
		select {
		case <-ctx.Done():
			fmt.Printf("Processing cancelled at item %d: %v\n", i, ctx.Err())
			return ctx.Err()
		default:
		}

		fmt.Printf("Processing item %d: %s\n", i+1, item)

		sleepDuration := time.Duration(rand.Intn(500)+200) * time.Millisecond
		select {
		case <-time.After(sleepDuration):
		case <-ctx.Done():
			fmt.Printf("Processing cancelled during item %d: %v\n", i+1, ctx.Err())
			return ctx.Err()
		}
	}

	fmt.Println("All data processed successfully")
	return nil
}

func authenticatedOperation(ctx context.Context) error {
	user, ok := ctx.Value("user").(string)
	if !ok {
		return fmt.Errorf("user not found in context")
	}

	requestID, ok := ctx.Value("requestID").(string)
	if !ok {
		requestID = "unknown"
	}

	fmt.Printf("[%s] User '%s' performing authenticated operation\n", requestID, user)

	select {
	case <-time.After(100 * time.Millisecond):
		fmt.Printf("[%s] Operation completed for user '%s'\n", requestID, user)
		return nil
	case <-ctx.Done():
		fmt.Printf("[%s] Operation cancelled for user '%s': %v\n", requestID, user, ctx.Err())
		return ctx.Err()
	}
}

func worker(ctx context.Context, id int, jobs <-chan string, results chan<- string) {
	for {
		select {
		case job, ok := <-jobs:
			if !ok {
				fmt.Printf("Worker %d: Job channel closed\n", id)
				return
			}

			fmt.Printf("Worker %d: Processing job '%s'\n", id, job)

			workDuration := time.Duration(rand.Intn(1000)+500) * time.Millisecond

			select {
			case <-time.After(workDuration):
				result := fmt.Sprintf("Worker %d completed '%s'", id, job)
				select {
				case results <- result:
					fmt.Printf("Worker %d: Sent result\n", id)
				case <-ctx.Done():
					fmt.Printf("Worker %d: Cancelled while sending result\n", id)
					return
				}
			case <-ctx.Done():
				fmt.Printf("Worker %d: Job '%s' cancelled: %v\n", id, job, ctx.Err())
				return
			}

		case <-ctx.Done():
			fmt.Printf("Worker %d: Shutting down: %v\n", id, ctx.Err())
			return
		}
	}
}

func main() {
	fmt.Println("=== Context with Timeout ===")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	operations := []struct {
		name     string
		duration time.Duration
	}{
		{"FastOp", 500 * time.Millisecond},
		{"SlowOp", 3 * time.Second},
		{"MediumOp", 1 * time.Second},
	}

	var wg sync.WaitGroup
	for _, op := range operations {
		wg.Add(1)
		go func(name string, duration time.Duration) {
			defer wg.Done()
			err := simulateWork(ctx, name, duration)
			if err != nil {
				fmt.Printf("%s failed: %v\n", name, err)
			}
		}(op.name, op.duration)
	}

	wg.Wait()
	fmt.Println()

	fmt.Println("=== Context with Cancellation ===")

	ctx2, cancel2 := context.WithCancel(context.Background())

	data := []string{"item1", "item2", "item3", "item4", "item5"}

	go func() {
		err := processData(ctx2, data)
		if err != nil {
			fmt.Printf("Data processing failed: %v\n", err)
		}
	}()

	time.Sleep(1 * time.Second)
	fmt.Println("Cancelling data processing...")
	cancel2()

	time.Sleep(500 * time.Millisecond)
	fmt.Println()

	fmt.Println("=== Context with Values ===")

	baseCtx := context.Background()
	ctxWithUser := context.WithValue(baseCtx, "user", "alice")
	ctxWithRequestID := context.WithValue(ctxWithUser, "requestID", "req-12345")

	ctx3, cancel3 := context.WithTimeout(ctxWithRequestID, 5*time.Second)
	defer cancel3()

	operations2 := []string{"operation1", "operation2", "operation3"}

	for _, op := range operations2 {
		opCtx := context.WithValue(ctx3, "requestID", fmt.Sprintf("req-%s", op))

		err := authenticatedOperation(opCtx)
		if err != nil {
			fmt.Printf("Operation %s failed: %v\n", op, err)
		}

		time.Sleep(50 * time.Millisecond)
	}

	fmt.Println("\n=== Worker Pool with Context ===")

	ctx4, cancel4 := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel4()

	jobs := make(chan string, 10)
	results := make(chan string, 10)

	numWorkers := 3
	var workerWg sync.WaitGroup

	for i := 1; i <= numWorkers; i++ {
		workerWg.Add(1)
		go func(id int) {
			defer workerWg.Done()
			worker(ctx4, id, jobs, results)
		}(i)
	}

	jobList := []string{"job1", "job2", "job3", "job4", "job5", "job6"}
	go func() {
		for _, job := range jobList {
			select {
			case jobs <- job:
				fmt.Printf("Sent job: %s\n", job)
			case <-ctx4.Done():
				fmt.Printf("Job sending cancelled: %v\n", ctx4.Err())
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		close(jobs)
	}()

	go func() {
		for {
			select {
			case result, ok := <-results:
				if !ok {
					fmt.Println("Results channel closed")
					return
				}
				fmt.Printf("Received result: %s\n", result)
			case <-ctx4.Done():
				fmt.Printf("Result collection cancelled: %v\n", ctx4.Err())
				return
			}
		}
	}()

	workerWg.Wait()
	close(results)

	fmt.Println("\n=== Context Best Practices ===")

	parentCtx, parentCancel := context.WithCancel(context.Background())

	childCtx, childCancel := context.WithTimeout(parentCtx, 2*time.Second)

	grandchildCtx := context.WithValue(childCtx, "level", "grandchild")

	fmt.Println("Testing context hierarchy:")

	go func() {
		select {
		case <-time.After(1 * time.Second):
			fmt.Println("Grandchild operation completed")
		case <-grandchildCtx.Done():
			fmt.Printf("Grandchild operation cancelled: %v\n", grandchildCtx.Err())
		}
	}()

	time.Sleep(500 * time.Millisecond)
	fmt.Println("Cancelling parent context...")
	parentCancel()

	time.Sleep(100 * time.Millisecond)

	childCancel()

	fmt.Println("Context examples completed")
}
```

运行方式：

```bash
go run context_usage.go
```
