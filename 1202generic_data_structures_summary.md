# 12.2 Go 泛型数据结构 (Generic Data Structures)

> 泛型最常见的应用场景就是实现类型安全的通用数据结构。没有泛型之前，每种类型都需要重写一套容器，或使用 `interface{}` 丢失类型安全。泛型让一套代码适用于所有类型。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | 泛型 Stack（栈） | LIFO，`[T any]`，零值 + bool 模式处理空栈 |
| 2 | 泛型 Queue（队列） | FIFO，`[T any]`，与 Stack 相同的空值处理模式 |
| 3 | 泛型 Map（字典） | `[K comparable, V any]`，K 必须可比较 |
| 4 | 泛型 Set（集合） | `[T comparable]`，用 `map[T]struct{}` 节省内存 |
| 5 | Set 集合运算 | `Union` / `Intersection`，返回新 Set |
| 6 | 泛型构造函数 | `NewStack[T any]()` 返回 `*Stack[T]` |
| 7 | `var zero T` 零值模式 | 泛型中无法返回 `nil`，用零值 + bool 标志 |

---

## 1. 泛型 Stack（栈）— LIFO

栈是最经典的泛型数据结构：后进先出（LIFO），Push 入栈、Pop 出栈。

```go
type Stack[T any] struct {
    items []T
}

func NewStack[T any]() *Stack[T] {
    return &Stack[T]{items: make([]T, 0)}
}

func (s *Stack[T]) Push(value T) {
    s.items = append(s.items, value)
}

func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }

    index := len(s.items) - 1
    value := s.items[index]
    s.items = s.items[:index]
    return value, true
}

func (s *Stack[T]) Peek() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    return s.items[len(s.items)-1], true
}

func (s *Stack[T]) IsEmpty() bool {
    return len(s.items) == 0
}

func (s *Stack[T]) Size() int {
    return len(s.items)
}
```

**执行结果**：

```
=== Generic Stack ===
Testing integer stack:
Popped: 3
Popped: 2
Popped: 1

Testing string stack:
Popped: golang
Popped: world
Popped: hello
```

**要点**：
- `Stack[int]` 和 `Stack[string]` 是完全不同的类型，编译器保证类型安全
- Pop 顺序为 3→2→1（LIFO），字符串为 golang→world→hello
- `Pop()` 和 `Peek()` 返回 `(T, bool)`：空栈时返回零值 + `false`
- `var zero T` 获取泛型类型的零值（int 为 0，string 为 ""）

---

## 2. 泛型 Queue（队列）— FIFO

队列是先进先出（FIFO）数据结构，Enqueue 入队、Dequeue 出队。

```go
type Queue[T any] struct {
    items []T
}

func NewQueue[T any]() *Queue[T] {
    return &Queue[T]{items: make([]T, 0)}
}

func (q *Queue[T]) Enqueue(value T) {
    q.items = append(q.items, value)
}

func (q *Queue[T]) Dequeue() (T, bool) {
    if len(q.items) == 0 {
        var zero T
        return zero, false
    }

    value := q.items[0]
    q.items = q.items[1:]
    return value, true
}

func (q *Queue[T]) Front() (T, bool) {
    if len(q.items) == 0 {
        var zero T
        return zero, false
    }
    return q.items[0], true
}

func (q *Queue[T]) IsEmpty() bool {
    return len(q.items) == 0
}

func (q *Queue[T]) Size() int {
    return len(q.items)
}
```

**执行结果**：

```
=== Generic Queue ===
Testing float queue:
Dequeued: 1.1
Dequeued: 2.2
Dequeued: 3.3
```

**要点**：
- 出队顺序为 1.1→2.2→3.3（FIFO），与 Stack 的 LIFO 相反
- `Dequeue()` 从头部取出：`value := q.items[0]; q.items = q.items[1:]`
- `Front()` 查看队头但不移除，类似 Stack 的 `Peek()`
- 空值处理模式与 Stack 一致：`(T, bool)`

---

## 3. 泛型 Map（字典）

自定义泛型 Map 封装了 Go 内置 map，提供更清晰的 API。

```go
type Map[K comparable, V any] struct {
    data map[K]V
}

func NewMap[K comparable, V any]() *Map[K, V] {
    return &Map[K, V]{data: make(map[K]V)}
}

func (m *Map[K, V]) Put(key K, value V) {
    m.data[key] = value
}

func (m *Map[K, V]) Get(key K) (V, bool) {
    value, exists := m.data[key]
    return value, exists
}

func (m *Map[K, V]) Delete(key K) bool {
    if _, exists := m.data[key]; exists {
        delete(m.data, key)
        return true
    }
    return false
}

func (m *Map[K, V]) Contains(key K) bool {
    _, exists := m.data[key]
    return exists
}

func (m *Map[K, V]) Keys() []K {
    keys := make([]K, 0, len(m.data))
    for k := range m.data {
        keys = append(keys, k)
    }
    return keys
}

func (m *Map[K, V]) Values() []V {
    values := make([]V, 0, len(m.data))
    for _, v := range m.data {
        values = append(values, v)
    }
    return values
}

func (m *Map[K, V]) Size() int {
    return len(m.data)
}
```

**执行结果**：

```
=== Generic Map ===
Testing student grades map:
Alice: 95
Bob: 87
Charlie: 92
Dave: Not found
Map size: 3
All keys: [Alice Bob Charlie]
```

**要点**：
- `K comparable` — 键必须支持 `==` 比较（Go 内置 map 的要求）
- `V any` — 值可以是任意类型
- `Get()` 返回 `(V, bool)`，与内置 map 的 `val, ok := m[key]` 模式一致
- `Delete()` 返回 `bool` 表示键是否存在（内置 `delete()` 不返回值）
- `Keys()` 和 `Values()` 遍历 map 提取键/值列表

---

## 4. 泛型 Set（集合）

Set 使用 `map[T]struct{}` 实现，`struct{}` 不占内存，是 Go 中实现集合的标准方式。

```go
type Set[T comparable] struct {
    data map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
    return &Set[T]{data: make(map[T]struct{})}
}

func (s *Set[T]) Add(value T) {
    s.data[value] = struct{}{}
}

func (s *Set[T]) Remove(value T) bool {
    if _, exists := s.data[value]; exists {
        delete(s.data, value)
        return true
    }
    return false
}

func (s *Set[T]) Contains(value T) bool {
    _, exists := s.data[value]
    return exists
}

func (s *Set[T]) ToSlice() []T {
    slice := make([]T, 0, len(s.data))
    for v := range s.data {
        slice = append(slice, v)
    }
    return slice
}

func (s *Set[T]) Size() int {
    return len(s.data)
}
```

**执行结果**：

```
=== Generic Set ===
Testing integer set:
Set contains: [1 2 3]
Set size: 3
Contains 2: true
Contains 5: false
```

**要点**：
- `T comparable` — 元素必须可比较（用于 map 键）
- `map[T]struct{}` — 值用 `struct{}` 而非 `bool`，节省内存（0 字节 vs 1 字节）
- 重复 Add 自动去重：`Add(2)` 两次，Set 中只有一个 2
- `Contains` 通过 `_, exists := s.data[value]` 判断

---

## 5. Set 集合运算 — Union / Intersection

集合的并集和交集运算是泛型 Set 的核心功能。

```go
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
    result := NewSet[T]()

    // 添加当前集合所有元素
    for v := range s.data {
        result.Add(v)
    }

    // 添加另一集合所有元素
    for v := range other.data {
        result.Add(v)
    }

    return result
}

func (s *Set[T]) Intersection(other *Set[T]) *Set[T] {
    result := NewSet[T]()

    // 只添加两个集合都存在的元素
    for v := range s.data {
        if other.Contains(v) {
            result.Add(v)
        }
    }

    return result
}
```

**执行结果**：

```
Original set: [1 2 3]
Other set: [3 4 5]
Union: [1 2 3 4 5]
Intersection: [3]
```

**要点**：
- `Union` — 合并两个集合，重复元素自动去重（`Add` 幂等）
- `Intersection` — 只保留两个集合共有的元素
- 返回新 `Set[T]`，不修改原集合
- 方法签名 `func (s *Set[T]) Union(other *Set[T])` — other 的类型参数 T 自动与接收者一致

---

## 6. 泛型构造函数

泛型类型通常提供 `New*()` 构造函数，确保内部数据正确初始化。

```go
func NewStack[T any]() *Stack[T] {
    return &Stack[T]{items: make([]T, 0)}
}

func NewQueue[T any]() *Queue[T] {
    return &Queue[T]{items: make([]T, 0)}
}

func NewMap[K comparable, V any]() *Map[K, V] {
    return &Map[K, V]{data: make(map[K]V)}
}

func NewSet[T comparable]() *Set[T] {
    return &Set[T]{data: make(map[T]struct{})}
}
```

**要点**：
- 构造函数也携带类型参数 `[T any]` / `[K comparable, V any]`
- 返回指针 `*Stack[T]`，避免值拷贝
- `make([]T, 0)` / `make(map[K]V)` 确保内部容器已初始化（nil slice/map 也能用，但显式初始化更规范）
- 调用方式：`NewStack[int]()` / `NewMap[string, int]()`

---

## 7. `var zero T` 零值模式

泛型中处理"空/不存在"的标准模式：返回类型零值 + bool 标志。

```go
func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T    // T 的零值：int→0, string→"", struct→nil
        return zero, false
    }
    // ...
    return value, true
}
```

**为什么不能用 `nil`？**

| T 的类型 | 零值 | 能否赋 nil |
|---------|------|-----------|
| int | 0 | 不能 |
| float64 | 0.0 | 不能 |
| string | "" | 不能 |
| *int | nil | 能 |
| interface{} | nil | 能 |

泛型 `[T any]` 中 T 可能是值类型（int、string），**不能返回 nil**。`var zero T` 返回对应类型的零值，配合 `bool` 标志区分"真正的零值"和"不存在"。

---

## 关键对比：四种数据结构的类型参数约束

| 数据结构 | 类型参数 | 约束 | 原因 |
|---------|---------|------|------|
| Stack | `[T any]` | 无约束 | 只做存取，不需要比较 |
| Queue | `[T any]` | 无约束 | 只做存取，不需要比较 |
| Map | `[K comparable, V any]` | K 可比较 | map 键需要 `==` |
| Set | `[T comparable]` | T 可比较 | map 键需要 `==` |

**原则**：约束越宽松越好——只在确实需要运算符时才加约束。

---

## 完整可运行代码

```go
// generic_data_structures.go
// Learn to implement data structures using Go generics

package main

import (
	"fmt"
)

// Generic Stack implementation
type Stack[T any] struct {
	items []T
}

func NewStack[T any]() *Stack[T] {
	return &Stack[T]{items: make([]T, 0)}
}

func (s *Stack[T]) Push(value T) {
	s.items = append(s.items, value)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}

	index := len(s.items) - 1
	value := s.items[index]
	s.items = s.items[:index]

	return value, true
}

func (s *Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}

	return s.items[len(s.items)-1], true
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Stack[T]) Size() int {
	return len(s.items)
}

// Generic Queue implementation
type Queue[T any] struct {
	items []T
}

func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{items: make([]T, 0)}
}

func (q *Queue[T]) Enqueue(value T) {
	q.items = append(q.items, value)
}

func (q *Queue[T]) Dequeue() (T, bool) {
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}

	value := q.items[0]
	q.items = q.items[1:]

	return value, true
}

func (q *Queue[T]) Front() (T, bool) {
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}

	return q.items[0], true
}

func (q *Queue[T]) IsEmpty() bool {
	return len(q.items) == 0
}

func (q *Queue[T]) Size() int {
	return len(q.items)
}

// Generic Map implementation with custom key constraints
type Map[K comparable, V any] struct {
	data map[K]V
}

func NewMap[K comparable, V any]() *Map[K, V] {
	return &Map[K, V]{data: make(map[K]V)}
}

func (m *Map[K, V]) Put(key K, value V) {
	m.data[key] = value
}

func (m *Map[K, V]) Get(key K) (V, bool) {
	value, exists := m.data[key]
	return value, exists
}

func (m *Map[K, V]) Delete(key K) bool {
	if _, exists := m.data[key]; exists {
		delete(m.data, key)
		return true
	}
	return false
}

func (m *Map[K, V]) Contains(key K) bool {
	_, exists := m.data[key]
	return exists
}

func (m *Map[K, V]) Keys() []K {
	keys := make([]K, 0, len(m.data))
	for k := range m.data {
		keys = append(keys, k)
	}
	return keys
}

func (m *Map[K, V]) Values() []V {
	values := make([]V, 0, len(m.data))
	for _, v := range m.data {
		values = append(values, v)
	}
	return values
}

func (m *Map[K, V]) Size() int {
	return len(m.data)
}

// Generic Set implementation
type Set[T comparable] struct {
	data map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
	return &Set[T]{data: make(map[T]struct{})}
}

func (s *Set[T]) Add(value T) {
	s.data[value] = struct{}{}
}

func (s *Set[T]) Remove(value T) bool {
	if _, exists := s.data[value]; exists {
		delete(s.data, value)
		return true
	}
	return false
}

func (s *Set[T]) Contains(value T) bool {
	_, exists := s.data[value]
	return exists
}

func (s *Set[T]) ToSlice() []T {
	slice := make([]T, 0, len(s.data))
	for v := range s.data {
		slice = append(slice, v)
	}
	return slice
}

func (s *Set[T]) Size() int {
	return len(s.data)
}

func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	result := NewSet[T]()

	for v := range s.data {
		result.Add(v)
	}

	for v := range other.data {
		result.Add(v)
	}

	return result
}

func (s *Set[T]) Intersection(other *Set[T]) *Set[T] {
	result := NewSet[T]()

	for v := range s.data {
		if other.Contains(v) {
			result.Add(v)
		}
	}

	return result
}

func main() {
	fmt.Println("=== Generic Data Structures ===")

	fmt.Println("\n=== Generic Stack ===")

	intStack := NewStack[int]()

	fmt.Println("Testing integer stack:")
	intStack.Push(1)
	intStack.Push(2)
	intStack.Push(3)

	for !intStack.IsEmpty() {
		if value, ok := intStack.Pop(); ok {
			fmt.Printf("Popped: %d\n", value)
		}
	}

	strStack := NewStack[string]()

	fmt.Println("\nTesting string stack:")
	strStack.Push("hello")
	strStack.Push("world")
	strStack.Push("golang")

	for !strStack.IsEmpty() {
		if value, ok := strStack.Pop(); ok {
			fmt.Printf("Popped: %s\n", value)
		}
	}

	fmt.Println("\n=== Generic Queue ===")

	floatQueue := NewQueue[float64]()

	fmt.Println("Testing float queue:")
	floatQueue.Enqueue(1.1)
	floatQueue.Enqueue(2.2)
	floatQueue.Enqueue(3.3)

	for !floatQueue.IsEmpty() {
		if value, ok := floatQueue.Dequeue(); ok {
			fmt.Printf("Dequeued: %.1f\n", value)
		}
	}

	fmt.Println("\n=== Generic Map ===")

	studentGrades := NewMap[string, int]()

	fmt.Println("Testing student grades map:")
	studentGrades.Put("Alice", 95)
	studentGrades.Put("Bob", 87)
	studentGrades.Put("Charlie", 92)

	students := []string{"Alice", "Bob", "Charlie", "Dave"}
	for _, student := range students {
		if grade, found := studentGrades.Get(student); found {
			fmt.Printf("%s: %d\n", student, grade)
		} else {
			fmt.Printf("%s: Not found\n", student)
		}
	}

	fmt.Printf("Map size: %d\n", studentGrades.Size())
	fmt.Printf("All keys: %v\n", studentGrades.Keys())

	fmt.Println("\n=== Generic Set ===")

	intSet := NewSet[int]()

	fmt.Println("Testing integer set:")
	intSet.Add(1)
	intSet.Add(2)
	intSet.Add(3)
	intSet.Add(2)
	intSet.Add(1)

	fmt.Printf("Set contains: %v\n", intSet.ToSlice())
	fmt.Printf("Set size: %d\n", intSet.Size())
	fmt.Printf("Contains 2: %t\n", intSet.Contains(2))
	fmt.Printf("Contains 5: %t\n", intSet.Contains(5))

	otherSet := NewSet[int]()
	otherSet.Add(3)
	otherSet.Add(4)
	otherSet.Add(5)

	union := intSet.Union(otherSet)
	intersection := intSet.Intersection(otherSet)

	fmt.Printf("Original set: %v\n", intSet.ToSlice())
	fmt.Printf("Other set: %v\n", otherSet.ToSlice())
	fmt.Printf("Union: %v\n", union.ToSlice())
	fmt.Printf("Intersection: %v\n", intersection.ToSlice())
}
```

运行方式：

```bash
go run generic_data_structures.go
```
