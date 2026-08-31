---
theme: default
themeName: "默认主题"
title: "1101goroutines_basics_summary"
---

# 11.1 Go Goroutine 基础 (Goroutines Basics)

> Goroutine 是 Go 语言中最轻量级的并发执行单元，由 Go 运行时管理，比操作系统线程轻量得多。使用 `go` 关键字即可启动一个 goroutine。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | goroutine 基本启动与并发执行 | `go funcName(args)` 启动 |
| 2 | 并发执行顺序的不确定性 | goroutine 调度由运行时决定 |
| 3 | sync.WaitGroup 等待多个 goroutine | `wg.Add` / `wg.Done` / `wg.Wait` |
| 4 | goroutine 配合 Channel 传递结果 | `chan<-` 发送 / `<-chan` 接收 |
| 5 | runtime 包查看运行时信息 | `runtime.NumGoroutine()` / `NumCPU()` / `GOMAXPROCS()` |
| 6 | 匿名函数 goroutine | `go func() { ... }()` |

---

## 1. goroutine 基本启动与并发执行

使用 `go` 关键字启动 goroutine，主 goroutine 不会等待子 goroutine 完成，而是立即继续执行。

```go
func sayHello(name string, delay time.Duration) {
	time.Sleep(delay)
	fmt.Printf("Hello, %s!\n", name)
}

func main() {
	fmt.Println("Starting goroutines...")
	go sayHello("Alice", 1*time.Second)
	go sayHello("Bob", 500*time.Millisecond)
	go sayHello("Charlie", 200*time.Millisecond)

	// 主 goroutine 立即继续，不等待子 goroutine
	fmt.Println("Main goroutine continues...")

	// 必须等待，否则程序退出时子 goroutine 会被直接终止
	time.Sleep(2 * time.Second)
}
```

**执行结果**：

```
=== Basic Goroutines ===
Starting goroutines...
Main goroutine continues...
Hello, Charlie!
Hello, Bob!
Hello, Alice!
```

**要点**：
- `go sayHello(...)` 立即返回，函数在另一个 goroutine 中异步执行
- 输出顺序按延迟时间排列：Charlie(200ms) → Bob(500ms) → Alice(1s)
- "Main goroutine continues..." 最先打印，说明主 goroutine 没有被阻塞
- **关键**：如果主 goroutine 退出，所有子 goroutine 都会立即终止，所以需要 `time.Sleep` 等待

---

## 2. 并发执行顺序的不确定性

多个 goroutine 并发执行时，输出交织交替，具体的调度顺序由 Go 运行时决定，具有不确定性。

```go
func printNumbers(prefix string, start, end int) {
	for i := start; i <= end; i++ {
		fmt.Printf("%s: %d\n", prefix, i)
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	go printNumbers("Odd", 1, 5)
	go printNumbers("Even", 2, 6)
	time.Sleep(1 * time.Second)
}
```

**执行结果**：

```
=== Concurrent Number Printing ===
Even: 2
Odd: 1
Odd: 2
Even: 3
Even: 4
Odd: 3
Odd: 4
Even: 5
Even: 6
Odd: 5
```

**要点**：
- "Odd" 和 "Even" 的输出交替出现，证明两个 goroutine 在并发执行
- 每次运行交替模式可能不同，goroutine 调度是不确定的
- 不要依赖 goroutine 的执行顺序，如需同步必须使用 WaitGroup 或 Channel

---

## 3. sync.WaitGroup 等待多个 goroutine

`sync.WaitGroup` 是等待一组 goroutine 完成的标准机制，比 `time.Sleep` 更可靠。

```go
func workerWithWaitGroup(id int, wg *sync.WaitGroup) {
	defer wg.Done() // 完成时通知 WaitGroup

	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Duration(id*200) * time.Millisecond)
	fmt.Printf("Worker %d finished\n", id)
}

func main() {
	var wg sync.WaitGroup
	numWorkers := 3

	wg.Add(numWorkers) // 设置等待的 goroutine 数量

	for i := 1; i <= numWorkers; i++ {
		go workerWithWaitGroup(i, &wg)
	}

	wg.Wait() // 阻塞直到所有 goroutine 都调用了 Done()
	fmt.Println("All workers completed")
}
```

**执行结果**：

```
=== Using WaitGroup ===
Worker 3 starting
Worker 2 starting
Worker 1 starting
Worker 1 finished
Worker 2 finished
Worker 3 finished
All workers completed
```

**要点**：
- `wg.Add(n)` — 增加计数器，表示要等待 n 个 goroutine
- `wg.Done()` — 计数器减 1，通常用 `defer` 确保一定会被调用
- `wg.Wait()` — 阻塞直到计数器归零
- Worker 1 先完成（200ms），Worker 2 其次（400ms），Worker 3 最后（600ms）
- WaitGroup 必须传指针 `&wg`，因为 `Done()` 需要修改计数器

---

## 4. goroutine 配合 Channel 传递结果

goroutine 本身无法直接返回值，需要通过 Channel 将结果传回主 goroutine。

```go
func calculate(n int, result chan<- int) {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	result <- sum // 将结果发送到 channel
}

func main() {
	resultChan := make(chan int, 3) // 带缓冲的 channel

	numbers := []int{10, 100, 1000}
	for _, n := range numbers {
		go calculate(n, resultChan)
	}

	// 从 channel 接收结果
	for i := 0; i < len(numbers); i++ {
		result := <-resultChan
		fmt.Printf("Sum received: %d\n", result)
	}
}
```

**执行结果**：

```
=== Goroutines with Channels ===
Sum received: 500500
Sum received: 55
Sum received: 5050
```

**要点**：
- `chan<- int` — 只写 channel（发送端），限制函数只能写入
- `make(chan int, 3)` — 创建带 3 个缓冲区的 channel，发送方不阻塞直到缓冲区满
- `<-resultChan` — 从 channel 接收值，阻塞直到有数据可读
- 接收顺序取决于哪个 goroutine 先完成，而非启动顺序（500500 对应 n=1000 先完成）
- 用 Channel 比用全局变量更安全，天然避免数据竞争

---

## 5. runtime 包查看运行时信息

`runtime` 包提供了查询 goroutine 和 CPU 相关信息的函数。

```go
func main() {
	fmt.Printf("Number of goroutines: %d\n", runtime.NumGoroutine())
	fmt.Printf("Number of CPUs: %d\n", runtime.NumCPU())
	fmt.Printf("GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
}
```

**执行结果**：

```
=== Runtime Information ===
Number of goroutines: 2
Number of CPUs: 16
GOMAXPROCS: 16
```

**要点**：
- `runtime.NumGoroutine()` — 返回当前存在的 goroutine 数量（包括主 goroutine）
- `runtime.NumCPU()` — 返回逻辑 CPU 核心数
- `runtime.GOMAXPROCS(0)` — 查询当前可同时执行的最大 CPU 数（传 0 表示只查询不修改）
- NumGoroutine 为 2，说明除了主 goroutine 还有一个未退出的 goroutine（之前 channel 示例中可能有残留）

---

## 6. 匿名函数 goroutine

可以用 `go func() { ... }()` 启动匿名函数作为 goroutine，通常配合 channel 做完成通知。

```go
func main() {
	done := make(chan bool)

	go func() {
		fmt.Println("Anonymous goroutine working...")
		time.Sleep(500 * time.Millisecond)
		fmt.Println("Anonymous goroutine done")
		done <- true // 通过 channel 通知完成
	}()

	<-done // 阻塞等待通知

	fmt.Println("Program completed")
}
```

**执行结果**：

```
=== Anonymous Goroutine ===
Anonymous goroutine working...
Anonymous goroutine done
Program completed
```

**要点**：
- `go func() { ... }()` — 定义并立即启动匿名函数 goroutine
- 用 `done chan bool` 通道替代 `time.Sleep`，更精确地等待 goroutine 完成
- `<-done` 阻塞直到收到信号，比 Sleep 更可靠（不依赖时间估计）
- 这是 Go 中"信号量模式"的常见用法

---

## 关键对比：等待 goroutine 完成的方式

| 方式 | 代码 | 优缺点 |
|------|------|--------|
| `time.Sleep` | `time.Sleep(2 * time.Second)` | 简单但不精确，可能等太久或不够 |
| `sync.WaitGroup` | `wg.Add(1); go fn(&wg); wg.Wait()` | 精确等待一组 goroutine，推荐 |
| Channel 信号 | `done <- true; <-done` | 适合一对一等待或传递结果 |
| Channel 结果 | `result <- value; val = <-result` | 既等待又获取返回值 |

---

## 完整可运行代码

```go
// goroutines_basics.go
// Learn the fundamentals of goroutines - Go's lightweight threads

package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Simple function to run as goroutine
func sayHello(name string, delay time.Duration) {
	time.Sleep(delay)
	fmt.Printf("Hello, %s!\n", name)
}

// Function that demonstrates goroutine execution order
func printNumbers(prefix string, start, end int) {
	for i := start; i <= end; i++ {
		fmt.Printf("%s: %d\n", prefix, i)
		time.Sleep(100 * time.Millisecond)
	}
}

// Function that shows goroutine with WaitGroup
func workerWithWaitGroup(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Duration(id*200) * time.Millisecond)
	fmt.Printf("Worker %d finished\n", id)
}

// Function that returns a value through channel
func calculate(n int, result chan<- int) {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	result <- sum
}

func main() {
	fmt.Println("=== Basic Goroutines ===")

	fmt.Println("Starting goroutines...")
	go sayHello("Alice", 1*time.Second)
	go sayHello("Bob", 500*time.Millisecond)
	go sayHello("Charlie", 200*time.Millisecond)

	fmt.Println("Main goroutine continues...")
	time.Sleep(2 * time.Second)

	fmt.Println("\n=== Concurrent Number Printing ===")

	go printNumbers("Odd", 1, 5)
	go printNumbers("Even", 2, 6)
	time.Sleep(1 * time.Second)

	fmt.Println("\n=== Using WaitGroup ===")

	var wg sync.WaitGroup
	numWorkers := 3
	wg.Add(numWorkers)

	for i := 1; i <= numWorkers; i++ {
		go workerWithWaitGroup(i, &wg)
	}

	wg.Wait()
	fmt.Println("All workers completed")

	fmt.Println("\n=== Goroutines with Channels ===")

	resultChan := make(chan int, 3)

	numbers := []int{10, 100, 1000}
	for _, n := range numbers {
		go calculate(n, resultChan)
	}

	for i := 0; i < len(numbers); i++ {
		result := <-resultChan
		fmt.Printf("Sum received: %d\n", result)
	}

	fmt.Println("\n=== Runtime Information ===")

	fmt.Printf("Number of goroutines: %d\n", runtime.NumGoroutine())
	fmt.Printf("Number of CPUs: %d\n", runtime.NumCPU())
	fmt.Printf("GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))

	fmt.Println("\n=== Anonymous Goroutine ===")

	done := make(chan bool)

	go func() {
		fmt.Println("Anonymous goroutine working...")
		time.Sleep(500 * time.Millisecond)
		fmt.Println("Anonymous goroutine done")
		done <- true
	}()

	<-done

	fmt.Println("Program completed")
}
```

运行方式：

```bash
go run goroutines_basics.go
```
