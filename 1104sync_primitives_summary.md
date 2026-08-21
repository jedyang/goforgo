# 11.4 Go 同步原语 (Sync Primitives)

> 当多个 goroutine 访问共享数据时，必须使用同步原语来避免数据竞争（data race）。Go 的 `sync` 包提供了 Mutex、RWMutex、Once 等核心同步工具。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | sync.Mutex — 互斥锁 | `Lock()` / `Unlock()` 保护共享资源，同一时刻只有一个 goroutine 访问 |
| 2 | sync.RWMutex — 读写锁 | 读操作用 `RLock()` 可并发，写操作用 `Lock()` 独占 |
| 3 | sync.Once — 单次执行 | `once.Do(fn)` 确保函数只执行一次，常用于单例/初始化 |
| 4 | Mutex 配合 WaitGroup 的标准模式 | WaitGroup 等待完成 + Mutex 保护共享状态 |

---

## 1. sync.Mutex — 互斥锁

`sync.Mutex` 提供最基础的互斥访问：同一时刻只有一个 goroutine 可以持有锁。用于保护共享数据的读写。

```go
type SafeCounter struct {
    mu    sync.Mutex
    value int
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()
    c.value++
    c.mu.Unlock()
}

func (c *SafeCounter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.value
}
```

测试代码 — 10 个 goroutine 各自对计数器 +1 共 100 次：

```go
counter := &SafeCounter{}
var wg sync.WaitGroup

numGoroutines := 10
incrementsPerGoroutine := 100

wg.Add(numGoroutines)
for i := 0; i < numGoroutines; i++ {
    go func() {
        defer wg.Done()
        for j := 0; j < incrementsPerGoroutine; j++ {
            counter.Increment()
        }
    }()
}

wg.Wait()
expected := numGoroutines * incrementsPerGoroutine
actual := counter.Value()
fmt.Printf("Expected: %d, Actual: %d\n", expected, actual)
```

**执行结果**：

```
=== Mutex Example ===
Expected: 1000, Actual: 1000
```

**要点**：
- 没有 Mutex 保护时，10 个 goroutine 并发执行 `value++` 会产生数据竞争，结果远小于 1000
- `Lock()` 获取锁，`Unlock()` 释放锁，必须成对出现
- 推荐用 `defer c.mu.Unlock()` 确保函数退出时一定释放锁
- `value++` 不是原子操作（读取→加1→写回），并发时可能互相覆盖

---

## 2. sync.RWMutex — 读写锁

`sync.RWMutex` 在 Mutex 基础上区分读锁和写锁：多个读者可以并发持有读锁，但写锁是独占的。适用于**读多写少**的场景。

```go
type Cache struct {
    mu   sync.RWMutex
    data map[string]string
}

func NewCache() *Cache {
    return &Cache{data: make(map[string]string)}
}

func (c *Cache) Get(key string) (string, bool) {
    c.mu.RLock()         // 读锁：允许多个 goroutine 并发读
    defer c.mu.RUnlock()
    value, ok := c.data[key]
    return value, ok
}

func (c *Cache) Set(key, value string) {
    c.mu.Lock()          // 写锁：独占，阻止所有读写
    defer c.mu.Unlock()
    c.data[key] = value
}
```

测试代码 — 5 个读者 + 2 个写者并发访问缓存：

```go
cache := NewCache()

numReaders := 5
numWriters := 2

wg.Add(numReaders + numWriters)

for i := 0; i < numWriters; i++ {
    go func(id int) {
        defer wg.Done()
        for j := 0; j < 3; j++ {
            key := fmt.Sprintf("key%d_%d", id, j)
            value := fmt.Sprintf("value%d_%d", id, j)
            cache.Set(key, value)
            fmt.Printf("Writer %d: Set %s = %s\n", id, key, value)
            time.Sleep(50 * time.Millisecond)
        }
    }(i)
}

for i := 0; i < numReaders; i++ {
    go func(id int) {
        defer wg.Done()
        for j := 0; j < 5; j++ {
            key := fmt.Sprintf("key%d_0", id%numWriters)
            if value, ok := cache.Get(key); ok {
                fmt.Printf("Reader %d: Got %s = %s\n", id, key, value)
            } else {
                fmt.Printf("Reader %d: Key %s not found\n", id, key)
            }
            time.Sleep(20 * time.Millisecond)
        }
    }(i)
}

wg.Wait()
```

**执行结果**：

```
=== RWMutex Example ===
Reader 4: Key key0_0 not found
Reader 1: Key key1_0 not found
Reader 2: Key key0_0 not found
Reader 3: Key key1_0 not found
Writer 0: Set key0_0 = value0_0
Writer 1: Set key1_0 = value1_0
Reader 0: Got key0_0 = value0_0
Reader 0: Got key0_0 = value0_0
Reader 4: Got key0_0 = value0_0
Reader 2: Got key0_0 = value0_0
Reader 1: Got key1_0 = value1_0
Reader 3: Got key1_0 = value1_0
...
Writer 0: Set key0_1 = value0_1
Writer 1: Set key1_1 = value1_1
...
Writer 1: Set key1_2 = value1_2
Writer 0: Set key0_2 = value0_2
```

**要点**：
- `RLock()` / `RUnlock()` — 读锁，多个读者可同时持有
- `Lock()` / `Unlock()` — 写锁，独占，等待所有读者释放读锁后才能获取
- 写锁持有期间，所有新的读锁和写锁都会阻塞
- 适用于读多写少场景（如缓存），比 Mutex 性能更好

---

## 3. sync.Once — 单次执行

`sync.Once` 保证某个函数只执行一次，无论有多少 goroutine 同时调用 `once.Do(fn)`。这是实现**单例模式**和**延迟初始化**的标准方式。

```go
var (
    instance *ExpensiveResource
    once     sync.Once
)

type ExpensiveResource struct {
    data string
}

func GetInstance() *ExpensiveResource {
    once.Do(createInstance) // 无论多少 goroutine 调用，createInstance 只执行一次
    return instance
}

func createInstance() {
    fmt.Println("Creating expensive resource...")
    time.Sleep(100 * time.Millisecond)
    instance = &ExpensiveResource{data: "initialized"}
}
```

测试代码 — 5 个 goroutine 同时获取实例：

```go
numGetters := 5
wg.Add(numGetters)

for i := 0; i < numGetters; i++ {
    go func(id int) {
        defer wg.Done()
        instance := GetInstance()
        fmt.Printf("Goroutine %d got instance: %s\n", id, instance.data)
    }(i)
}

wg.Wait()
```

**执行结果**：

```
=== sync.Once Example ===
Creating expensive resource...
Goroutine 1 got instance: initialized
Goroutine 4 got instance: initialized
Goroutine 2 got instance: initialized
Goroutine 3 got instance: initialized
Goroutine 0 got instance: initialized
```

**要点**：
- "Creating expensive resource..." 只打印了一次，证明 `createInstance` 只执行了一次
- 5 个 goroutine 都拿到了同一个实例（`data: "initialized"`）
- `once.Do(fn)` 是并发安全的，第一个调用的 goroutine 执行 fn，其余等待
- 后续调用 `once.Do(fn)` 立即返回，即使传入不同的函数也不会再执行
- 常见用途：数据库连接池初始化、配置文件加载、单例模式

---

## 关键对比：Mutex vs RWMutex

| 特性 | sync.Mutex | sync.RWMutex |
|------|-----------|-------------|
| 锁类型 | 单一互斥锁 | 读写分离锁 |
| 读操作 | 与写操作一样独占 | 多个读者可并发 |
| 写操作 | 独占 | 独占 |
| 适用场景 | 读写频率相近 | 读多写少 |
| 性能 | 读写都串行 | 读操作可并行，吞吐更高 |
| 开销 | 较小 | 略大（需维护读者计数） |

---

## 完整可运行代码

```go
// sync_primitives.go
// Learn synchronization primitives: Mutex, RWMutex, Once, Cond

package main

import (
	"fmt"
	"sync"
	"time"
)

// Shared counter with mutex protection
type SafeCounter struct {
	mu    sync.Mutex
	value int
}

func (c *SafeCounter) Increment() {
	c.mu.Lock()
	c.value++
	c.mu.Unlock()
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// Cache with RWMutex
type Cache struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewCache() *Cache {
	return &Cache{data: make(map[string]string)}
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.data[key]
	return value, ok
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

// Expensive initialization with sync.Once
var (
	instance *ExpensiveResource
	once     sync.Once
)

type ExpensiveResource struct {
	data string
}

func GetInstance() *ExpensiveResource {
	once.Do(createInstance)
	return instance
}

func createInstance() {
	fmt.Println("Creating expensive resource...")
	time.Sleep(100 * time.Millisecond)
	instance = &ExpensiveResource{data: "initialized"}
}

func main() {
	fmt.Println("=== Mutex Example ===")

	counter := &SafeCounter{}
	var wg sync.WaitGroup

	numGoroutines := 10
	incrementsPerGoroutine := 100

	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < incrementsPerGoroutine; j++ {
				counter.Increment()
			}
		}()
	}

	wg.Wait()
	expected := numGoroutines * incrementsPerGoroutine
	actual := counter.Value()
	fmt.Printf("Expected: %d, Actual: %d\n", expected, actual)

	fmt.Println("\n=== RWMutex Example ===")

	cache := NewCache()

	numReaders := 5
	numWriters := 2

	wg.Add(numReaders + numWriters)

	for i := 0; i < numWriters; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				key := fmt.Sprintf("key%d_%d", id, j)
				value := fmt.Sprintf("value%d_%d", id, j)
				cache.Set(key, value)
				fmt.Printf("Writer %d: Set %s = %s\n", id, key, value)
				time.Sleep(50 * time.Millisecond)
			}
		}(i)
	}

	for i := 0; i < numReaders; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				key := fmt.Sprintf("key%d_0", id%numWriters)
				if value, ok := cache.Get(key); ok {
					fmt.Printf("Reader %d: Got %s = %s\n", id, key, value)
				} else {
					fmt.Printf("Reader %d: Key %s not found\n", id, key)
				}
				time.Sleep(20 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()

	fmt.Println("\n=== sync.Once Example ===")

	numGetters := 5
	wg.Add(numGetters)

	for i := 0; i < numGetters; i++ {
		go func(id int) {
			defer wg.Done()
			instance := GetInstance()
			fmt.Printf("Goroutine %d got instance: %s\n", id, instance.data)
		}(i)
	}

	wg.Wait()
}
```

运行方式：

```bash
go run sync_primitives.go
```
