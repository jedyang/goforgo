# Pipeline 并发模式 — pipeline_patterns.go

> Pipeline 模式解决"如何把串行处理改成流式并发"——generator、fan-out、fan-in 是 Go 并发编程的核心模式。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | Pipeline stage 签名 | `func(ctx, <-chan T) <-chan T` |
| 2 | Generator stage | 把变参列表写入 channel |
| 3 | Fan-out | 同一输入分发到 N 个 worker |
| 4 | Fan-in | `sync.WaitGroup` + N 个 goroutine 合并到一输出 |
| 5 | 双层 select | 外层取数据 + 内层发送，都监听 `ctx.Done` |
| 6 | `close(out)` 时机 | 所有数据写完再 close，消费端 `range` 自动退出 |
| 7 | `for range` over channel | 通道关闭后循环自动结束 |
| 8 | 有缓冲 vs 无缓冲 | 缓冲提升吞吐，但延迟反馈取消信号 |
| 9 | Pipeline struct 封装 | `input/output/ctx/cancel/wg` 字段化 |

---

## 1. 基本 Pipeline — generator → square

```go
// Stage 1: Generator — 把变参写入 channel
func generator(ctx context.Context, nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)                          // ← 写完关闭，下游 range 自动退出
        for _, n := range nums {
            select {
            case out <- n:
            case <-ctx.Done():
                return
            }
        }
    }()
    return out
}

// Stage 2: Square — 从 in 读，平方后写 out
func square(ctx context.Context, in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for {
            select {
            case n, ok := <-in:
                if !ok { return }                 // ← in 关闭，本 stage 也退出
                select {
                case out <- n * n:
                case <-ctx.Done():
                    return
                }
            case <-ctx.Done():
                return
            }
        }
    }()
    return out
}

// 组合 pipeline
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
numbers := generator(ctx, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
squared := square(ctx, numbers)
for result := range squared {                     // ← 消费端 range
    fmt.Printf("%d ", result)
}
```

**执行结果**：

```
=== Basic Pipeline ===
Squared numbers:
1 4 9 16 25 36 49 64 81 100
```

**要点**：
- **Stage 标准签名**：`func(ctx, <-chan T) <-chan T`——输入输出都是只读 channel
- **三件事必做**：① goroutine 跑逻辑；② `defer close(out)` 保证下游能退出；③ `select` 监听 `ctx.Done()`
- `for n := range in` 也能消费，但**不能监听取消**——长操作用 `select` 版更安全
- Stage 之间是**生产者-消费者**关系，自动背压（backpressure）

---

## 2. Fan-out — 一对多分发

```go
func fanOut(ctx context.Context, in <-chan int, workers int) []<-chan int {
    channels := make([]<-chan int, workers)

    for i := 0; i < workers; i++ {
        out := make(chan int)
        channels[i] = out

        go func(ch chan int) {
            defer close(ch)
            for {
                select {
                case n, ok := <-in:               // ← 多个 worker 抢同一输入
                    if !ok { return }
                    time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
                    select {
                    case ch <- n * n:
                    case <-ctx.Done():
                        return
                    }
                case <-ctx.Done():
                    return
                }
            }
        }(out)
    }
    return channels
}
```

**执行结果**：

```
=== Fan-Out/Fan-In Pattern ===
Fan-out/Fan-in results:
Received 12 results: [4 1 25 36 9 16 64 81 121 49 100 144]
```

**要点**：
- 多个 worker 从**同一个输入 channel** 读取——自动负载均衡，慢的少取，快的多取
- 每个 worker 写到**自己的输出 channel**——避免多 goroutine 写同一 channel 的 panic（虽然写其实是安全的，但 close 不能多次）
- `time.Sleep` 模拟处理耗时——worker 之间完成顺序**不确定**
- **适用场景**：CPU 密集任务并行化、HTTP 抓取多个 URL

---

## 3. Fan-in — 多对一合并

```go
func fanIn(ctx context.Context, channels ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup

    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for {
                select {
                case n, ok := <-c:
                    if !ok { return }
                    select {
                    case out <- n:
                    case <-ctx.Done():
                        return
                    }
                case <-ctx.Done():
                    return
                }
            }
        }(ch)
    }

    // 关键：所有输入 channel 关闭后再关闭 out
    go func() {
        wg.Wait()
        close(out)                                 // ← 否则下游 range 死锁
    }()
    return out
}
```

**要点**：
- **核心难点**：何时关闭 out channel——必须等所有输入都关闭
- `sync.WaitGroup` 等所有 worker goroutine 退出，再单独起一个 goroutine `close(out)`
- 多 goroutine **写同一 channel 是安全的**——`chan` 内部有锁；但 `close` 只能调一次
- **变体**：`reflect.Select` 可动态监听 N 个 channel，但慢；用 `wg` + goroutine 更地道

---

## 4. 封装 Pipeline — `Pipeline` 结构体

```go
type ProcessingPipeline struct {
    input   chan int
    output  chan int
    ctx     context.Context
    cancel  context.CancelFunc
    wg      sync.WaitGroup
}

func NewProcessingPipeline() *ProcessingPipeline {
    ctx, cancel := context.WithCancel(context.Background())
    return &ProcessingPipeline{
        input:  make(chan int, 10),                 // ← 缓冲提升吞吐
        output: make(chan int, 10),
        ctx:    ctx,
        cancel: cancel,
    }
}

func (p *ProcessingPipeline) Start() {
    // Stage 1: ×2
    stage1 := make(chan int, 10)
    p.wg.Add(1)
    go func() {
        defer p.wg.Done()
        defer close(stage1)
        for {
            select {
            case n, ok := <-p.input:
                if !ok { return }
                select {
                case stage1 <- n * 2:
                case <-p.ctx.Done(): return
                }
            case <-p.ctx.Done(): return
            }
        }
    }()
    // Stage 2: +10, Stage 3: square ... 同结构
}

func (p *ProcessingPipeline) Close() {
    close(p.input)                                  // ← 通知 Start 各 stage 退出
    p.wg.Wait()                                     // ← 等所有 stage 退出
    p.cancel()                                      // ← 释放 context
}
```

**执行结果**：

```
=== Processing Pipeline ===
Processing pipeline results:
Sent: 1
Received: 144                                    // (1×2+10)² = 12² = 144
Sent: 2
Received: 196                                    // (2×2+10)² = 14² = 196
Sent: 3
Received: 256                                    // (3×2+10)² = 16² = 256
Sent: 4
Received: 324                                    // (4×2+10)² = 18² = 324
Sent: 5
Received: 400                                    // (5×2+10)² = 20² = 400
```

**要点**：
- 把 stage 链封装成对象，对外只暴露 `Send` / `Receive` / `Close`
- **Close 顺序关键**：先 `close(input)` → stage 看到 `!ok` 逐级退出 → `wg.Wait()` 全部退出 → `cancel()` 释放 context
- 缓冲 channel（`make(chan int, 10)`）解耦生产/消费速度，提升吞吐
- **`wg` 跟踪所有 stage goroutine**——避免 goroutine 泄漏

---

## Pipeline 三大模式

| 模式 | 拓扑 | 适用场景 |
|------|------|---------|
| Pipeline | 1→1→1→... | 流式处理（map、filter） |
| Fan-out | 1→N | CPU 密集任务并行 |
| Fan-in | N→1 | 合并多源结果 |

---

## 完整可运行代码

```go
// pipeline_patterns.go - SOLUTION
// Learn advanced concurrency patterns: pipelines, fan-in, fan-out

package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// === Basic pipeline stages ===

func generator(ctx context.Context, nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			select {
			case out <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func square(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case n, ok := <-in:
				if !ok { return }
				select {
				case out <- n * n:
				case <-ctx.Done(): return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// === Fan-out: distribute work to multiple workers ===
func fanOut(ctx context.Context, in <-chan int, workers int) []<-chan int {
	channels := make([]<-chan int, workers)
	for i := 0; i < workers; i++ {
		out := make(chan int)
		channels[i] = out
		go func(ch chan int) {
			defer close(ch)
			for {
				select {
				case n, ok := <-in:
					if !ok { return }
					time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
					select {
					case ch <- n * n:
					case <-ctx.Done(): return
					}
				case <-ctx.Done():
					return
				}
			}
		}(out)
	}
	return channels
}

// === Fan-in: combine multiple channels into one ===
func fanIn(ctx context.Context, channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for {
				select {
				case n, ok := <-c:
					if !ok { return }
					select {
					case out <- n:
					case <-ctx.Done(): return
					}
				case <-ctx.Done():
					return
				}
			}
		}(ch)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// === Encapsulated pipeline ===
type ProcessingPipeline struct {
	input  chan int
	output chan int
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func NewProcessingPipeline() *ProcessingPipeline {
	ctx, cancel := context.WithCancel(context.Background())
	return &ProcessingPipeline{
		input:  make(chan int, 10),
		output: make(chan int, 10),
		ctx:    ctx,
		cancel: cancel,
	}
}

func (p *ProcessingPipeline) Start() {
	stage1 := make(chan int, 10)
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		defer close(stage1)
		for {
			select {
			case n, ok := <-p.input:
				if !ok { return }
				select {
				case stage1 <- n * 2:
				case <-p.ctx.Done(): return
				}
			case <-p.ctx.Done():
				return
			}
		}
	}()

	stage2 := make(chan int, 10)
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		defer close(stage2)
		for {
			select {
			case n, ok := <-stage1:
				if !ok { return }
				select {
				case stage2 <- n + 10:
				case <-p.ctx.Done(): return
				}
			case <-p.ctx.Done():
				return
			}
		}
	}()

	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		defer close(p.output)
		for {
			select {
			case n, ok := <-stage2:
				if !ok { return }
				select {
				case p.output <- n * n:
				case <-p.ctx.Done(): return
				}
			case <-p.ctx.Done():
				return
			}
		}
	}()
}

func (p *ProcessingPipeline) Send(value int) error {
	select {
	case p.input <- value:
		return nil
	case <-p.ctx.Done():
		return p.ctx.Err()
	}
}

func (p *ProcessingPipeline) Receive() (int, bool) {
	select {
	case value, ok := <-p.output:
		return value, ok
	case <-p.ctx.Done():
		return 0, false
	}
}

func (p *ProcessingPipeline) Close() {
	close(p.input)
	p.wg.Wait()
	p.cancel()
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("=== Basic Pipeline ===")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	numbers := generator(ctx, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	squared := square(ctx, numbers)
	fmt.Println("Squared numbers:")
	for result := range squared {
		fmt.Printf("%d ", result)
	}
	fmt.Println()

	fmt.Println("\n=== Fan-Out/Fan-In Pattern ===")
	ctx2, cancel2 := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel2()
	input := generator(ctx2, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12)
	workers := fanOut(ctx2, input, 3)
	results := fanIn(ctx2, workers...)
	fmt.Println("Fan-out/Fan-in results:")
	var allResults []int
	for result := range results {
		allResults = append(allResults, result)
	}
	fmt.Printf("Received %d results: %v\n", len(allResults), allResults)

	fmt.Println("\n=== Processing Pipeline ===")
	pipeline := NewProcessingPipeline()
	pipeline.Start()
	go func() {
		for i := 1; i <= 5; i++ {
			err := pipeline.Send(i)
			if err != nil {
				fmt.Printf("Failed to send %d: %v\n", i, err)
				break
			}
			fmt.Printf("Sent: %d\n", i)
			time.Sleep(100 * time.Millisecond)
		}
		pipeline.Close()
	}()
	fmt.Println("Processing pipeline results:")
	for {
		result, ok := pipeline.Receive()
		if !ok { break }
		fmt.Printf("Received: %d\n", result)
	}
	fmt.Println("\nPipeline patterns completed")
}
```

---

## 运行方式

```bash
cd solutions/20_advanced
go run pipeline_patterns.go
```

> **注意**：`pipeline_patterns.go` 中 `rand.Seed(time.Now().UnixNano())` 在 Go 1.24+ 已弃用，编译器会警告但不影响运行。可改为 `rand.New(rand.NewSource(time.Now().UnixNano()))`。

---

## 核心要点回顾

1. **Stage 标准签名** `func(ctx, <-chan T) <-chan T`——输入输出都是只读 channel
2. **每个 stage 必做三件事**：起 goroutine、`defer close(out)`、`select` 监听 `ctx.Done()`
3. **Fan-out = 多 worker 抢同一输入**——自动负载均衡，慢的少取
4. **Fan-in 用 `sync.WaitGroup` 合并**——所有输入关闭后再 `close(out)`，避免下游死锁
5. **多 goroutine 写同一 channel 安全**——channel 内部有锁；但 `close` 只能调一次
6. **双层 select**：循环开头检查取消避免无谓计算，发送时检查取消避免阻塞在满 channel
7. **`for n := range ch`** 在 channel 关闭后自动退出——比 `for { select }` 简洁但不能监听取消
8. **有缓冲 channel 提升吞吐**——解耦生产/消费速度，但延迟反馈取消信号
9. **封装 Pipeline 用 struct**：`input/output/ctx/cancel/wg` 字段化，对外 `Send/Receive/Close`
10. **Close 顺序**：先 `close(input)` → stage 逐级退出 → `wg.Wait()` → `cancel()`——避免 goroutine 泄漏
11. **`sync.WaitGroup` 是 goroutine 退出同步的标准工具**——配合 `close(ch)` 通知 + `wg.Wait()` 等待
