# Context 上下文模式 — context_patterns.go

> Context 解决跨 goroutine 的取消/超时/值传递，是写出生产级 Go 代码的核心工具。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | `context.Background()` | 根 context，通常 main 顶层用 |
| 2 | `context.WithTimeout` | 派生带超时的 context |
| 3 | `context.WithCancel` | 派生可手动取消的 context |
| 4 | `context.WithDeadline` | 派生带截止时间点的 context |
| 5 | `context.WithValue` | 在 context 中携带请求级数据 |
| 6 | `ctx.Done()` | 返回关闭通道，用于 select 监听取消 |
| 7 | `ctx.Err()` | 取消后返回 `canceled` 或 `DeadlineExceeded` |
| 8 | `ctx.Deadline()` | 返回截止时间 `time.Time, ok` |
| 9 | `ctx.Value(key)` | 取出 `WithValue` 存的值 |
| 10 | 父子 context 取消传播 | 父取消 → 所有派生子自动取消 |
| 11 | `defer cancel()` | 防止资源泄漏的关键 |
| 12 | HTTP 请求级 context | 每请求一 context，超时隔离 |

---

## 1. 基础用法：`WithTimeout` + `select` 监听

```go
func doWork(ctx context.Context, taskName string, duration time.Duration) (string, error) {
    fmt.Printf("Starting %s (duration: %v)\n", taskName, duration)
    timer := time.NewTimer(duration)
    defer timer.Stop()

    select {
    case <-timer.C:
        return fmt.Sprintf("%s completed successfully", taskName), nil
    case <-ctx.Done():                          // ← 关键：监听取消/超时
        return "", fmt.Errorf("%s cancelled: %w", taskName, ctx.Err())
    }
}

// 调用方
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()                                  // ← 关键：必须调用 cancel 释放资源
result, err := doWork(ctx, "basic task", 2*time.Second)
```

**执行结果**：

```
=== Basic Context Usage ===
Starting basic task (duration: 2s)
Basic task completed: basic task completed successfully
```

**要点**：
- **任何长操作都要 `select` 监听 `ctx.Done()`**——这是 context 取消生效的唯一方式
- `defer cancel()` 是**强制要求**：即使函数提前返回或 ctx 自然超时，cancel 也要被调用
- `ctx.Err()` 返回取消原因：`context.Canceled` 或 `context.DeadlineExceeded`
- `time.NewTimer` + `defer Stop()` 避免定时器泄漏

---

## 2. Context 传递请求级数据 — `WithValue`

```go
userCtx := context.WithValue(context.Background(), "userID", "12345")
requestCtx := context.WithValue(userCtx, "requestID", "req-abc-123")

func processRequest(ctx context.Context) {
    // 类型断言取值，加 ", ok" 避免类型不匹配 panic
    userID := ctx.Value("userID").(string)
    requestID := ctx.Value("requestID").(string)
    fmt.Printf("Processing request %s for user %s\n", requestID, userID)

    authenticateUser(ctx)                       // ← context 在调用链中传递
    fetchUserData(ctx)
    logActivity(ctx, "request processed")
}
```

**执行结果**：

```
=== Context with Values ===
Processing request req-abc-123 for user 12345
  Authenticating user: 12345
  Fetching data for user 12345 (request: req-abc-123)
  LOG [req-abc-123][12345]: request processed
```

**要点**：
- `WithValue` 创建**派生 context**，原 context 不变；链式调用形成树状
- `ctx.Value(key)` 沿**祖先链**向上查找，找到第一个匹配返回
- **不要把业务数据塞 context**——只放请求级元数据（requestID、traceID、userID）
- **不要用 string 作为 key**——不同包可能撞名，建议定义**未导出的 context key 类型**：

  ```go
  type ctxKey int
  const (
      keyUserID ctxKey = iota
      keyRequestID
  )
  ```

---

## 3. 取消传播：一个 cancel，所有子 goroutine 退出

```go
parentCtx, parentCancel := context.WithCancel(context.Background())

var wg sync.WaitGroup
for i := 0; i < 3; i++ {
    wg.Add(1)
    go func(workerID int) {
        defer wg.Done()
        worker(parentCtx, workerID)
    }(i + 1)
}

time.Sleep(2 * time.Second)
parentCancel()                                  // ← 一次取消，所有 worker 收到
wg.Wait()

func worker(ctx context.Context, workerID int) {
    ticker := time.NewTicker(500 * time.Millisecond)
    defer ticker.Stop()
    for {
        select {
        case <-ticker.C:
            fmt.Printf("Worker %d is working...\n", workerID)
        case <-ctx.Done():                      // ← 监听取消
            fmt.Printf("Worker %d stopping: %v\n", workerID, ctx.Err())
            return
        }
    }
}
```

**执行结果**：

```
Worker 1 is working...
Worker 2 is working...
Worker 3 is working...
Cancelling all workers...
Worker 3 stopping: context canceled
Worker 2 stopping: context canceled
Worker 1 stopping: context canceled
All workers stopped
```

**要点**：
- 父 context 取消 → **所有派生子 context 的 `Done()` 通道同时关闭**
- 这是 Go 实现"广播取消"的标准方式，比"用共享变量 + mutex"简洁得多
- `sync.WaitGroup` 等所有 worker 退出再继续——**确保 goroutine 不泄漏**
- `ticker` 必须 `defer Stop()`，否则计时器泄漏

---

## 4. 超时测试矩阵

```go
testCases := []struct {
    name    string
    timeout time.Duration
    work    time.Duration
}{
    {"Quick task", 2 * time.Second, 1 * time.Second},   // work < timeout → 成功
    {"Slow task", 1 * time.Second, 2 * time.Second},   // work > timeout → 超时
    {"Just in time", 1 * time.Second, 1 * time.Second}, // 相等 → 看调度，通常成功
}

for _, tc := range testCases {
    ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
    _, err := doWork(ctx, tc.name, tc.work)
    cancel()                                     // ← 即使 ctx 自然超时也要调 cancel
}
```

**执行结果**：

```
Testing: Quick task (timeout: 2s, work: 1s)
  Result: Success
Testing: Slow task (timeout: 1s, work: 2s)
  Result: Slow task cancelled: context deadline exceeded
Testing: Just in time (timeout: 1s, work: 1s)
  Result: Success
```

**要点**：
- 超时点的判定：`time.Now() >= deadline`，由运行时检查
- "Just in time" 不稳定——取决于调度，临界值慎用
- 每次循环都 `cancel()`，避免 context 在循环中累积

---

## 5. Pipeline 中检查取消 — 双层 select

```go
func processingPipeline(ctx context.Context, numbers []int) <-chan int {
    output := make(chan int)
    go func() {
        defer close(output)
        for _, num := range numbers {
            // 第一层 select：循环开始检查取消
            select {
            case <-ctx.Done():
                fmt.Printf("Pipeline cancelled: %v\n", ctx.Err())
                return
            default:
            }

            time.Sleep(time.Duration(rand.Intn(200)+100) * time.Millisecond)
            processed := num * num

            // 第二层 select：发送时也检查取消
            select {
            case output <- processed:
            case <-ctx.Done():
                fmt.Printf("Pipeline cancelled during send: %v\n", ctx.Err())
                return
            }
        }
    }()
    return output
}
```

**执行结果**：

```
=== Pipeline with Context ===
Pipeline results:
  Processed: 1
  Processed: 4
  Processed: 9
  ...
  Processed: 100
```

**要点**：
- **两个 select 不能省**：循环开始时检查避免无谓计算；发送时检查避免阻塞在满 channel
- `default` 让第一个 select 不阻塞——只想"瞄一眼"是否取消
- 第二个 select 没有 `default`，因为发送必须等到消费者或取消之一发生

---

## 6. `WithDeadline` vs `WithTimeout`

```go
// WithDeadline：参数是绝对时间点
deadline := time.Now().Add(2 * time.Second)
deadlineCtx, _ := context.WithDeadline(context.Background(), deadline)

// WithTimeout：参数是相对时长
timeoutCtx, _ := context.WithTimeout(context.Background(), 2*time.Second)

// 两者完全等价：WithTimeout = WithDeadline(now + timeout)
```

**执行结果**：

```
=== Deadline vs Timeout ===
Using WithDeadline (deadline: 16:56:49)
Deadline task result: deadline task cancelled: context deadline exceeded
Using WithTimeout (timeout: 2s)
Timeout task result: timeout task cancelled: context deadline exceeded
```

**要点**：
- 底层实现相同：`WithTimeout` 内部就是 `WithDeadline(time.Now().Add(timeout))`
- 选哪个看语义：知道截止时间用 `WithDeadline`（如"每天 23:59"），知道时长用 `WithTimeout`（如"3 秒后超时"）
- HTTP 请求、数据库查询几乎都用 `WithTimeout`

---

## 7. Context 组合 — 父子超时取最短

```go
baseCtx, _ := context.WithTimeout(context.Background(), 5*time.Second)  // 父：5s
userCtx := context.WithValue(baseCtx, "userID", "comp-user-123")
childCtx, _ := context.WithTimeout(userCtx, 2*time.Second)             // 子：2s

// childCtx 实际超时 = min(父超时, 子超时) = 2s
```

**执行结果**：

```
=== Context Composition ===
Child context inherits from parent but has shorter timeout
Processing composite request for user: comp-user-123
  Time remaining: 2s
  Composite request cancelled: context deadline exceeded
```

**要点**：
- 子 context 的超时**不能超过父**——派生时检查 `parent.Deadline()`，截断到更短者
- 这是"请求级超时 < 服务级超时 < 全局超时"分层设计的基础
- `ctx.Deadline()` 返回 `(time.Time, bool)`——`ok=false` 表示无截止时间

---

## 8. HTTP 服务模拟 — 每请求一 context

```go
func simulateHTTPServer() {
    requests := []string{"req1", "req2", "req3"}
    var wg sync.WaitGroup
    for _, reqID := range requests {
        wg.Add(1)
        go func(requestID string) {
            defer wg.Done()
            // 每个请求独立 context + 超时
            ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
            defer cancel()
            requestCtx := context.WithValue(ctx, "requestID", requestID)
            handleHTTPRequest(requestCtx)
        }(reqID)
    }
    wg.Wait()
}

func handleHTTPRequest(ctx context.Context) {
    steps := []struct {
        name     string
        duration time.Duration
    }{
        {"Authentication", 100 * time.Millisecond},
        {"Database Query", 300 * time.Millisecond},
        {"Business Logic", 200 * time.Millisecond},
        {"Response Generation", 150 * time.Millisecond},
    }
    for _, step := range steps {
        select {
        case <-ctx.Done():                          // 任意步骤检查取消
            fmt.Printf("  Request %s cancelled during %s: %v\n",
                requestID, step.name, ctx.Err())
            return
        case <-time.After(step.duration):
            fmt.Printf("  %s: %s completed\n", requestID, step.name)
        }
    }
}
```

**执行结果**：

```
=== HTTP Server Simulation ===
Handling HTTP request: req3
Handling HTTP request: req1
Handling HTTP request: req2
  req1: Authentication completed
  req3: Authentication completed
  req2: Authentication completed
  req3: Database Query completed
  req1: Database Query completed
  req2: Database Query completed
  req1: Business Logic completed
  req3: Business Logic completed
  req2: Business Logic completed
  req2: Response Generation completed
  Request req2 completed successfully
  ...
All requests processed
```

**要点**：
- **每请求独立 context** 是 Go HTTP 服务器的标准做法（`net/http` 自动把 `r.Context()` 传给 handler）
- 不同请求的取消**互不影响**——这是 context 隔离的核心价值
- `time.After` 在循环中会创建多个 timer，**生产环境用 `time.NewTimer` + `Reset`** 避免垃圾

---

## Context API 速查

| API | 作用 | 返回 | 何时用 |
|-----|------|------|--------|
| `context.Background()` | 根 context | `Context` | main、初始化、测试 |
| `context.TODO()` | 占位 context | `Context` | 暂不确定用啥 |
| `WithCancel(parent)` | 手动取消 | `(ctx, cancel)` | 主动停止子任务 |
| `WithTimeout(parent, d)` | 相对超时 | `(ctx, cancel)` | HTTP/DB 超时 |
| `WithDeadline(parent, t)` | 绝对截止 | `(ctx, cancel)` | 定时任务 |
| `WithValue(parent, k, v)` | 携带数据 | `ctx` | 请求级 traceID/userID |

### Context 派生关系

```
Background()
    │
    ├── WithTimeout(5s)            [服务级超时]
    │       │
    │       ├── WithValue(userID)  [请求级数据]
    │       │       │
    │       │       └── WithTimeout(2s) [操作级超时, 实际=min(5s,2s)=2s]
    │       │
    │       └── WithCancel         [可主动取消]
    │
    └── WithCancel                [另一条独立链]
```

### Context 易错点

| 错误 | 后果 | 防御 |
|------|------|------|
| 忘记 `defer cancel()` | context 内部 timer 泄漏 | 每次派生都立即写 `defer cancel()` |
| 把 context 存进 struct | 测试难、生命周期混乱 | 总是作函数第一参数传 |
| `ctx.Value` 业务数据 | 隐式依赖、难追踪 | 只放 traceID/requestID |
| 不检查 `ctx.Done()` | 取消信号无效，goroutine 泄漏 | 长操作必 select |
| 用 `string` 作 key | 不同包撞名 | 用未导出类型作 key |

---

## 完整可运行代码

```go
// context_patterns.go
// Learn advanced context patterns and cancellation in Go

package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== Advanced Context Patterns ===")

	fmt.Println("\n=== Basic Context Usage ===")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	result, err := doWork(ctx, "basic task", 2*time.Second)
	if err != nil {
		fmt.Printf("Basic task failed: %v\n", err)
	} else {
		fmt.Printf("Basic task completed: %s\n", result)
	}

	fmt.Println("\n=== Context with Values ===")
	userCtx := context.WithValue(context.Background(), "userID", "12345")
	requestCtx := context.WithValue(userCtx, "requestID", "req-abc-123")
	processRequest(requestCtx)

	fmt.Println("\n=== Cancellation Propagation ===")
	parentCtx, parentCancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			worker(parentCtx, workerID)
		}(i + 1)
	}
	time.Sleep(2 * time.Second)
	fmt.Println("Cancelling all workers...")
	parentCancel()
	wg.Wait()
	fmt.Println("All workers stopped")

	fmt.Println("\n=== Timeout Patterns ===")
	testTimeouts()

	fmt.Println("\n=== Pipeline with Context ===")
	pipelineCtx, pipelineCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer pipelineCancel()
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	results := processingPipeline(pipelineCtx, numbers)
	fmt.Println("Pipeline results:")
	for result := range results {
		fmt.Printf("  Processed: %d\n", result)
	}

	fmt.Println("\n=== Context Best Practices ===")
	demonstrateBestPractices()
	simulateHTTPServer()
}

func doWork(ctx context.Context, taskName string, duration time.Duration) (string, error) {
	fmt.Printf("Starting %s (duration: %v)\n", taskName, duration)
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-timer.C:
		return fmt.Sprintf("%s completed successfully", taskName), nil
	case <-ctx.Done():
		return "", fmt.Errorf("%s cancelled: %w", taskName, ctx.Err())
	}
}

func processRequest(ctx context.Context) {
	userID := ctx.Value("userID").(string)
	requestID := ctx.Value("requestID").(string)
	fmt.Printf("Processing request %s for user %s\n", requestID, userID)
	authenticateUser(ctx)
	fetchUserData(ctx)
	logActivity(ctx, "request processed")
}

func authenticateUser(ctx context.Context) {
	userID, _ := ctx.Value("userID").(string)
	if userID == "" { userID = "unknown" }
	fmt.Printf("  Authenticating user: %s\n", userID)
	time.Sleep(100 * time.Millisecond)
}

func fetchUserData(ctx context.Context) {
	userID, _ := ctx.Value("userID").(string)
	if userID == "" { userID = "unknown" }
	requestID, _ := ctx.Value("requestID").(string)
	if requestID == "" { requestID = "unknown" }
	fmt.Printf("  Fetching data for user %s (request: %s)\n", userID, requestID)
	time.Sleep(200 * time.Millisecond)
}

func logActivity(ctx context.Context, activity string) {
	userID, _ := ctx.Value("userID").(string)
	if userID == "" { userID = "unknown" }
	requestID, _ := ctx.Value("requestID").(string)
	if requestID == "" { requestID = "unknown" }
	fmt.Printf("  LOG [%s][%s]: %s\n", requestID, userID, activity)
}

func worker(ctx context.Context, workerID int) {
	fmt.Printf("Worker %d starting\n", workerID)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			fmt.Printf("Worker %d is working...\n", workerID)
		case <-ctx.Done():
			fmt.Printf("Worker %d stopping: %v\n", workerID, ctx.Err())
			return
		}
	}
}

func testTimeouts() {
	testCases := []struct {
		name    string
		timeout time.Duration
		work    time.Duration
	}{
		{"Quick task", 2 * time.Second, 1 * time.Second},
		{"Slow task", 1 * time.Second, 2 * time.Second},
		{"Just in time", 1 * time.Second, 1 * time.Second},
	}
	for _, tc := range testCases {
		fmt.Printf("Testing: %s (timeout: %v, work: %v)\n", tc.name, tc.timeout, tc.work)
		ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
		_, err := doWork(ctx, tc.name, tc.work)
		if err != nil {
			fmt.Printf("  Result: %v\n", err)
		} else {
			fmt.Printf("  Result: Success\n")
		}
		cancel()
		fmt.Println()
	}
}

func processingPipeline(ctx context.Context, numbers []int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for _, num := range numbers {
			select {
			case <-ctx.Done():
				fmt.Printf("Pipeline cancelled: %v\n", ctx.Err())
				return
			default:
			}
			time.Sleep(time.Duration(rand.Intn(200)+100) * time.Millisecond)
			processed := num * num
			select {
			case output <- processed:
			case <-ctx.Done():
				fmt.Printf("Pipeline cancelled during send: %v\n", ctx.Err())
				return
			}
		}
	}()
	return output
}

func demonstrateBestPractices() {
	fmt.Println("Context Best Practices:")
	fmt.Println("1. Always pass context as first parameter")
	fmt.Println("2. Don't store contexts in structs")
	fmt.Println("3. Always call cancel() to avoid resource leaks")
	fmt.Println("4. Use context.WithValue() sparingly")
	fmt.Println("5. Check context.Done() in long-running operations")

	fmt.Println("\n=== Deadline vs Timeout ===")
	deadline := time.Now().Add(2 * time.Second)
	deadlineCtx, deadlineCancel := context.WithDeadline(context.Background(), deadline)
	defer deadlineCancel()
	fmt.Printf("Using WithDeadline (deadline: %v)\n", deadline.Format("15:04:05"))
	_, err := doWork(deadlineCtx, "deadline task", 3*time.Second)
	if err != nil { fmt.Printf("Deadline task result: %v\n", err) }

	timeoutCtx, timeoutCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer timeoutCancel()
	fmt.Printf("Using WithTimeout (timeout: 2s)\n")
	_, err = doWork(timeoutCtx, "timeout task", 3*time.Second)
	if err != nil { fmt.Printf("Timeout task result: %v\n", err) }

	fmt.Println("\n=== Context Composition ===")
	baseCtx, baseCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer baseCancel()
	userCtx := context.WithValue(baseCtx, "userID", "comp-user-123")
	childCtx, childCancel := context.WithTimeout(userCtx, 2*time.Second)
	defer childCancel()
	fmt.Println("Child context inherits from parent but has shorter timeout")
	processCompositeRequest(childCtx)
}

func processCompositeRequest(ctx context.Context) {
	userID, _ := ctx.Value("userID").(string)
	if userID == "" { userID = "unknown" }
	fmt.Printf("Processing composite request for user: %s\n", userID)
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		fmt.Printf("  Time remaining: %v\n", remaining)
	}
	select {
	case <-time.After(3 * time.Second):
		fmt.Println("  Composite request completed")
	case <-ctx.Done():
		fmt.Printf("  Composite request cancelled: %v\n", ctx.Err())
	}
}

func simulateHTTPServer() {
	fmt.Println("\n=== HTTP Server Simulation ===")
	requests := []string{"req1", "req2", "req3"}
	var wg sync.WaitGroup
	for _, reqID := range requests {
		wg.Add(1)
		go func(requestID string) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			requestCtx := context.WithValue(ctx, "requestID", requestID)
			handleHTTPRequest(requestCtx)
		}(reqID)
	}
	wg.Wait()
	fmt.Println("All requests processed")
}

func handleHTTPRequest(ctx context.Context) {
	requestID, _ := ctx.Value("requestID").(string)
	if requestID == "" { requestID = "unknown" }
	fmt.Printf("Handling HTTP request: %s\n", requestID)
	steps := []struct {
		name     string
		duration time.Duration
	}{
		{"Authentication", 100 * time.Millisecond},
		{"Database Query", 300 * time.Millisecond},
		{"Business Logic", 200 * time.Millisecond},
		{"Response Generation", 150 * time.Millisecond},
	}
	for _, step := range steps {
		select {
		case <-ctx.Done():
			fmt.Printf("  Request %s cancelled during %s: %v\n",
				requestID, step.name, ctx.Err())
			return
		case <-time.After(step.duration):
			fmt.Printf("  %s: %s completed\n", requestID, step.name)
		}
	}
	fmt.Printf("  Request %s completed successfully\n", requestID)
}
```

---

## 运行方式

```bash
cd solutions/20_advanced
go run context_patterns.go
```

> **注意**：`context_patterns.go` 已删除未使用的 `"errors"` 导入。

---

## 核心要点回顾

1. **`Background()` 是根**，`TODO()` 是占位——main 顶层、初始化、测试用 `Background`
2. **`WithTimeout` / `WithCancel` / `WithDeadline` 派生新 context**——必须 `defer cancel()` 释放
3. **取消靠 `select case <-ctx.Done()`**——长操作必须监听，否则取消信号无效
4. **取消传播**：父 context 取消，所有派生子 context 的 `Done()` 通道立即关闭——天然广播
5. **子超时 ≤ 父超时**：派生时取 `min`，保证层级不超时
6. **`WithValue` 只放请求级元数据**——别塞业务参数
7. **不要把 context 存进 struct**——总是作函数第一参数传
8. **`ctx.Err()`** 返回取消原因：`context.Canceled` / `context.DeadlineExceeded`
9. **HTTP 请求每请求一 context**——`net/http` 自动给 `r.Context()`
10. **`time.After` 在循环中会产生垃圾**——生产环境用 `time.NewTimer` + `Reset`
