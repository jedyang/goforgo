---
theme: default
themeName: "默认主题"
title: "1102channels_basics_summary"
---

# 11.2 Go Channel 基础 (Channels Basics)

> Channel 是 Go 语言中 goroutine 之间通信的核心机制，遵循 "Do not communicate by sharing memory; instead, share memory by communicating" 的设计哲学。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | 无缓冲 Channel (Unbuffered) | 发送和接收必须同时就绪，同步通信 |
| 2 | 有缓冲 Channel (Buffered) | 缓冲区未满时发送不阻塞，异步通信 |
| 3 | Channel 方向 (Direction) | `chan<-` 只写 / `<-chan` 只读，编译期约束 |
| 4 | select 多路复用 | 同时监听多个 channel，哪个先就绪就处理哪个 |
| 5 | time.After 超时控制 | select 中配合超时，防止永久阻塞 |
| 6 | close + range 遍历 | 关闭 channel 后用 `for range` 接收所有值 |

---

## 1. 无缓冲 Channel (Unbuffered Channel)

无缓冲 channel 没有容量，发送操作会阻塞直到另一个 goroutine 执行接收，反之亦然。这是一种**同步通信**机制。

```go
ch := make(chan int)

go func() {
    ch <- 1
    ch <- 2
    ch <- 3
    close(ch) // 发送完毕后关闭 channel
}()

// range 会持续接收直到 channel 被关闭
for value := range ch {
    fmt.Printf("Received: %d\n", value)
}
```

**执行结果**：

```
=== Unbuffered Channels ===
Received: 1
Received: 2
Received: 3
```

**要点**：
- `make(chan int)` 创建无缓冲 channel，容量为 0
- 发送方 `ch <- 1` 阻塞，直到接收方 `<-ch` 就绪；反之亦然
- 必须在不同 goroutine 中发送和接收，否则会死锁
- `close(ch)` 关闭后不能再发送，但可以继续接收剩余值
- `for value := range ch` 自动接收直到 channel 关闭

---

## 2. 有缓冲 Channel (Buffered Channel)

有缓冲 channel 拥有固定容量的缓冲区。缓冲区未满时发送不阻塞，缓冲区非空时接收不阻塞。这是一种**异步通信**机制。

```go
buffered := make(chan int, 3) // 缓冲区容量为 3

// 发送 3 个值不会阻塞（缓冲区刚好满）
buffered <- 10
buffered <- 20
buffered <- 30

// 接收 3 个值
fmt.Printf("Received: %d\n", <-buffered)
fmt.Printf("Received: %d\n", <-buffered)
fmt.Printf("Received: %d\n", <-buffered)
```

**执行结果**：

```
=== Buffered Channels ===
Received: 10
Received: 20
Received: 30
```

**要点**：
- `make(chan int, 3)` 创建容量为 3 的缓冲 channel
- 缓冲区未满时，发送方无需接收方就绪即可发送，不阻塞
- 缓冲区已满时，发送方阻塞；缓冲区为空时，接收方阻塞
- 此例中发送和接收都在同一个 goroutine，因为有缓冲区所以不会死锁
- 接收顺序为 FIFO（先进先出）：10 → 20 → 30

---

## 3. Channel 方向 (Direction)

Channel 方向用于在类型层面限制 channel 只能发送或只能接收，由编译器强制检查。

```go
// 只写 channel：chan<- string
sender := func(ch chan<- string) {
    ch <- "Hello"
    ch <- "World"
    close(ch)
}

// 只读 channel：<-chan string
receiver := func(ch <-chan string) {
    for msg := range ch {
        fmt.Printf("Received: %s\n", msg)
    }
}

msgCh := make(chan string)
go sender(msgCh)     // 双向 channel 自动转为 chan<- string
receiver(msgCh)      // 双向 channel 自动转为 <-chan string
```

**执行结果**：

```
=== Channel Directions ===
Received: Hello
Received: World
```

**要点**：
- `chan<- string` — 只写 channel，只能发送，不能接收
- `<-chan string` — 只读 channel，只能接收，不能发送
- 双向 channel 可以隐式转换为单向 channel，反之不行
- 方向约束在函数签名中声明，由编译器强制执行
- 好处：防止误用，提高代码可读性和安全性

---

## 4. select 多路复用

`select` 语句同时监听多个 channel 的操作，哪个 case 先就绪就执行哪个。

```go
ch1 := make(chan string)
ch2 := make(chan string)

go func() {
    time.Sleep(1 * time.Second)
    ch1 <- "from ch1"
}()

go func() {
    time.Sleep(2 * time.Second)
    ch2 <- "from ch2"
}()

// 第一个 select：ch1 先就绪（1s vs 2s）
select {
case msg1 := <-ch1:
    fmt.Printf("Received: %s\n", msg1)
case msg2 := <-ch2:
    fmt.Printf("Received: %s\n", msg2)
case <-time.After(3 * time.Second):
    fmt.Println("Timeout - no message received")
}

// 第二个 select：接收 ch2 的消息
select {
case msg2 := <-ch2:
    fmt.Printf("Received: %s\n", msg2)
case <-time.After(2 * time.Second):
    fmt.Println("Timeout waiting for second message")
}
```

**执行结果**：

```
=== Channel Select ===
Received: from ch1
Received: from ch2
```

**要点**：
- `select` 类似 `switch`，但专用于 channel 操作
- 多个 case 同时就绪时，随机选择一个执行（避免饥饿）
- `time.After(duration)` 返回一个 channel，在指定时间后发送当前时间
- 配合 `select` 实现超时控制：如果所有数据 channel 都未就绪，超时 case 触发
- 每个 `select` 只处理一个 case，要处理多个消息需循环

---

## 5. time.After 超时控制

`time.After` 是 `select` 中实现超时的标准模式，防止 channel 永久阻塞。

```go
select {
case msg := <-ch:
    fmt.Printf("Received: %s\n", msg)
case <-time.After(3 * time.Second):
    fmt.Println("Timeout - no message received")
}
```

**要点**：
- `time.After(d)` 返回 `<-chan time.Time`，在 d 后写入一个时间值
- 在 `select` 中作为超时分支：如果 d 内没有其他 case 就绪，超时分支触发
- 每次调用 `time.After` 都会创建新的 timer，不要在循环中重复使用（会造成内存泄漏）
- 循环中超时应使用 `time.NewTimer` + `Reset`

---

## 6. close + range 遍历 Channel

关闭 channel 后，接收方可以用 `for range` 自动遍历所有值直到 channel 关闭。

```go
go func() {
    ch <- 1
    ch <- 2
    ch <- 3
    close(ch) // 关闭后不能再发送
}()

for value := range ch { // 自动接收，channel 关闭后退出循环
    fmt.Printf("Received: %d\n", value)
}
```

**要点**：
- `close(ch)` 后：发送会 panic，接收返回零值
- `for range ch` 在 channel 关闭后自动退出循环
- 关闭 channel 是发送方的责任，不是接收方的
- 判断 channel 是否关闭：`val, ok := <-ch`，`ok` 为 `false` 表示已关闭

---

## 关键对比：无缓冲 vs 有缓冲 Channel

| 特性 | 无缓冲 `make(chan int)` | 有缓冲 `make(chan int, N)` |
|------|------------------------|--------------------------|
| 容量 | 0 | N |
| 发送阻塞条件 | 无接收方就绪 | 缓冲区满 |
| 接收阻塞条件 | 无发送方就绪 | 缓冲区空 |
| 通信模式 | 同步（握手式） | 异步（队列式） |
| 同一 goroutine 收发 | 会死锁 | 缓冲区内可行 |
| 适用场景 | 需要严格同步 | 需要解耦生产消费速率 |

---

## 完整可运行代码

```go
// channels_basics.go
// Learn the fundamentals of channels - Go's way of goroutine communication

package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Unbuffered Channels ===")

	ch := make(chan int)

	go func() {
		ch <- 1
		ch <- 2
		ch <- 3
		close(ch)
	}()

	for value := range ch {
		fmt.Printf("Received: %d\n", value)
	}

	fmt.Println("\n=== Buffered Channels ===")

	buffered := make(chan int, 3)

	buffered <- 10
	buffered <- 20
	buffered <- 30

	fmt.Printf("Received: %d\n", <-buffered)
	fmt.Printf("Received: %d\n", <-buffered)
	fmt.Printf("Received: %d\n", <-buffered)

	fmt.Println("\n=== Channel Directions ===")

	sender := func(ch chan<- string) {
		ch <- "Hello"
		ch <- "World"
		close(ch)
	}

	receiver := func(ch <-chan string) {
		for msg := range ch {
			fmt.Printf("Received: %s\n", msg)
		}
	}

	msgCh := make(chan string)
	go sender(msgCh)
	receiver(msgCh)

	fmt.Println("\n=== Channel Select ===")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "from ch1"
	}()

	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "from ch2"
	}()

	select {
	case msg1 := <-ch1:
		fmt.Printf("Received: %s\n", msg1)
	case msg2 := <-ch2:
		fmt.Printf("Received: %s\n", msg2)
	case <-time.After(3 * time.Second):
		fmt.Println("Timeout - no message received")
	}

	select {
	case msg2 := <-ch2:
		fmt.Printf("Received: %s\n", msg2)
	case <-time.After(2 * time.Second):
		fmt.Println("Timeout waiting for second message")
	}
}
```

运行方式：

```bash
go run channels_basics.go
```
