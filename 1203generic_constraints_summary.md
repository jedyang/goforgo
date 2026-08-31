---
theme: default
themeName: "默认主题"
title: "1203generic_constraints_summary"
---

# 12.3 Go 泛型约束 (Generic Constraints)

> 泛型约束决定了类型参数能做什么。Go 通过 interface 定义约束，支持联合类型（`~int | ~float64`）、方法约束（`String() string`）以及二者的组合，精确控制类型参数的能力范围。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | 联合类型约束（Union） | `~int \| ~float64 \| ~string` 限定具体类型集合 |
| 2 | `~` 近似符号 | `~int` 包含所有底层类型为 int 的自定义类型 |
| 3 | 方法约束 | `String() string` 约束类型必须实现指定方法 |
| 4 | 联合 + 方法组合约束 | 联合类型和方法同时约束 |
| 5 | 泛型数据结构 + 约束 | `NumericStack[T Numeric]` 容器类型受限 |
| 6 | 多类型参数的数据结构 | `OrderedMap[K Ordered, V any]` 键值各有约束 |
| 7 | 行为约束接口 | `Resettable` / `ReadWriter` 约束类型行为 |
| 8 | 类型推断与显式指定 | 自动推断 vs `Sum[int](...)` 手动指定 |

---

## 1. 联合类型约束（Union）

联合类型用 `|` 列出允许的具体类型，是最精确的类型约束方式。

```go
// Numeric: 只允许数值类型
type Numeric interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64 |
        ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
        ~float32 | ~float64
}

// Ordered: 允许数值 + 字符串（可排序类型）
type Ordered interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64 |
        ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
        ~float32 | ~float64 | ~string
}

func Sum[T Numeric](values []T) T {
    var sum T
    for _, v := range values {
        sum += v
    }
    return sum
}

func Min[T Ordered](a, b T) T {
    if a < b {
        return a
    }
    return b
}
```

**执行结果**：

```
=== Numeric Constraints ===
Sum of ints: 15
Sum of floats: 16.50
Sum of temperatures: 86.5°C
```

```
=== Ordered Constraints ===
Min(10, 5): 5
Min(3.14, 2.71): 2.71
Min("banana", "apple"): apple
```

**要点**：
- 联合类型精确列出允许的类型，编译器据此判断运算符是否可用
- `Numeric` 约束下可以使用 `+` `-` `*` 等算术运算符
- `Ordered` 约束下可以使用 `<` `>` `<=` `>=` 比较运算符
- 联合类型中**不能包含接口**（如 `fmt.Stringer`），只能包含具体类型

---

## 2. `~` 近似符号 — 包含自定义类型

`~T` 表示"底层类型为 T 的所有类型"，包括基于 T 定义的自定义类型。

```go
type Numeric interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64 |
        ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
        ~float32 | ~float64
}

// 自定义类型
type Temperature float64  // 底层类型是 float64

temperatures := []Temperature{20.5, 25.0, 18.3, 22.7}
fmt.Printf("Sum of temperatures: %s\n", Sum(temperatures).String())
```

**执行结果**：

```
Sum of temperatures: 86.5°C
```

**要点**：
- 如果约束写 `float64`（无 `~`），则 `Temperature`（底层是 float64）**不满足**约束
- 加 `~float64` 后，所有底层类型为 float64 的类型都满足约束
- `~` 是泛型约束中的关键符号，几乎所有自定义约束都需要使用

---

## 3. 方法约束 — 约束类型行为

方法约束要求类型参数实现指定的方法，与普通 interface 一致。

```go
type Stringer interface {
    String() string
}

func FormatSlice[T Stringer](slice []T) []string {
    result := make([]string, len(slice))
    for i, v := range slice {
        result[i] = v.String()
    }
    return result
}

// 自定义类型实现 Stringer
type Temperature float64

func (t Temperature) String() string {
    return fmt.Sprintf("%.1f°C", float64(t))
}

type Distance int

func (d Distance) String() string {
    return fmt.Sprintf("%dm", int(d))
}
```

**执行结果**：

```
=== Stringer Constraints ===
Temperature strings: [20.5°C 25.0°C 18.3°C]
Distance strings: [100m 250m 75m]
```

**要点**：
- `Stringer` 约束要求类型必须实现 `String() string` 方法
- `Temperature` 和 `Distance` 都实现了 `String()`，满足 `Stringer` 约束
- 方法约束与联合类型约束可以组合使用

---

## 4. 联合 + 方法组合约束

约束可以同时包含联合类型和方法要求，实现更精确的控制。

```go
// 联合类型 + 方法：底层类型是 string 或 []byte，且必须实现 String()
type StringLike interface {
    ~string | ~[]byte
    String() string
}
```

**要点**：
- 联合部分限定了底层类型范围
- 方法部分要求类型必须实现指定方法
- **规则**：联合类型中只能放具体类型（`~string`），不能放接口（`fmt.Stringer`）
- 原始 solution 中 `~string | fmt.Stringer` 会导致编译错误：`cannot use fmt.Stringer in union (fmt.Stringer contains methods)`

---

## 5. 泛型数据结构 + 约束

数据结构的类型参数也可以使用自定义约束，限定容器能存储的类型。

```go
type NumericStack[T Numeric] struct {
    items []T
}

func (s *NumericStack[T]) Push(item T) {
    s.items = append(s.items, item)
}

func (s *NumericStack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    index := len(s.items) - 1
    item := s.items[index]
    s.items = s.items[:index]
    return item, true
}

func (s *NumericStack[T]) Sum() T {
    var sum T
    for _, item := range s.items {
        sum += item
    }
    return sum
}
```

**执行结果**：

```
=== Generic Data Structures ===
Pushed 10, stack sum: 10
Pushed 20, stack sum: 30
Pushed 30, stack sum: 60
Pushed 40, stack sum: 100
Popped 40, stack sum: 60
Popped 30, stack sum: 30
```

**要点**：
- `NumericStack[T Numeric]` — 只有数值类型才能创建此栈
- 因为 `Numeric` 约束保证了 `+` 运算符可用，所以 `Sum()` 方法可以求和
- 如果用 `Stack[T any]`，则无法实现 `Sum()`（`any` 不支持 `+`）

---

## 6. 多类型参数的数据结构

键值对数据结构通常需要两个类型参数，各有各的约束。

```go
type OrderedMap[K Ordered, V any] struct {
    keys   []K
    values map[K]V
}

func NewOrderedMap[K Ordered, V any]() *OrderedMap[K, V] {
    return &OrderedMap[K, V]{
        keys:   make([]K, 0),
        values: make(map[K]V),
    }
}

func (om *OrderedMap[K, V]) Set(key K, value V) {
    if _, exists := om.values[key]; !exists {
        insertIndex := sort.Search(len(om.keys), func(i int) bool {
            return om.keys[i] >= key
        })
        om.keys = append(om.keys, key)
        copy(om.keys[insertIndex+1:], om.keys[insertIndex:])
        om.keys[insertIndex] = key
    }
    om.values[key] = value
}

func (om *OrderedMap[K, V]) Get(key K) (V, bool) {
    value, exists := om.values[key]
    return value, exists
}

func (om *OrderedMap[K, V]) Keys() []K {
    result := make([]K, len(om.keys))
    copy(result, om.keys)
    return result
}

func (om *OrderedMap[K, V]) Values() []V {
    result := make([]V, len(om.keys))
    for i, key := range om.keys {
        result[i] = om.values[key]
    }
    return result
}
```

**执行结果**：

```
=== Ordered Map ===
Added date: 4
Added zebra: 26
Added apple: 1
Added banana: 2
Added cherry: 3
Ordered keys: [apple banana cherry date zebra]
Ordered values: [1 2 3 4 26]
Retrieved banana: 2
```

**要点**：
- `K Ordered` — 键必须可排序（支持 `<` `>`），用于维护有序性
- `V any` — 值可以是任意类型
- `Set` 使用 `sort.Search` 二分查找插入位置，保持 keys 有序
- `Keys()` 返回有序键列表，`Values()` 按键顺序返回值
- `map[K]V` 要求 K 是 `comparable`，`Ordered` 包含 `comparable` 的所有类型

---

## 7. 行为约束接口 — Resettable / ReadWriter

约束不只是限定类型集合，更重要的用途是约束类型的行为（方法集）。

### Resettable 约束

```go
type Resettable interface {
    Reset()
}

type Counter[T Numeric] struct {
    count T
    step  T
}

func (c *Counter[T]) Increment() { c.count += c.step }
func (c *Counter[T]) Value() T   { return c.count }
func (c *Counter[T]) Reset()     { var zero T; c.count = zero }

func ResetAll[T Resettable](items []T) {
    for _, item := range items {
        item.Reset()
    }
}
```

**执行结果**：

```
=== Resettable Constraint ===
Counter1 value: 3
Counter2 value: 1.5
After reset - Counter1: 0, Counter2: 0.0
```

### ReadWriter 约束

```go
type ReadWriter[T any] interface {
    Read() (T, error)
    Write(T) error
}

type Buffer[T any] struct {
    data []T
    pos  int
}

func (b *Buffer[T]) Read() (T, error) {
    if b.pos >= len(b.data) {
        var zero T
        return zero, fmt.Errorf("end of buffer")
    }
    item := b.data[b.pos]
    b.pos++
    return item, nil
}

func (b *Buffer[T]) Write(item T) error {
    b.data = append(b.data, item)
    return nil
}

func (b *Buffer[T]) Reset() {
    b.data = b.data[:0]
    b.pos = 0
}

// 泛型函数使用复杂约束
func ProcessReadWriter[T any, RW ReadWriter[T]](rw RW) []T {
    var results []T
    for {
        item, err := rw.Read()
        if err != nil {
            break
        }
        results = append(results, item)
    }
    return results
}
```

**执行结果**：

```
=== ReadWriter Interface ===
Buffer data: [hello world go generics]
Processed results: [hello world go generics]
```

**要点**：
- `Resettable` 只约束 `Reset()` 方法——任何实现了 `Reset()` 的类型都满足
- `ReadWriter[T]` 是带类型参数的约束接口，要求同时实现 `Read` 和 `Write`
- `[T any, RW ReadWriter[T]]` — 两个类型参数，RW 必须满足 ReadWriter[T] 约束
- 行为约束比联合类型更灵活——不关心具体类型，只关心能做什么

---

## 8. 类型推断与显式指定

Go 编译器通常能自动推断类型参数，但某些情况需要显式指定。

```go
// 自动推断：从参数推断 T 为 int
fmt.Printf("Inferred Min(42, 17): %d\n", Min(42, 17))
fmt.Printf("Inferred Sum: %d\n", Sum([]int{1, 2, 3}))

// 显式指定：空切片无法推断，必须手动指定
var emptyInts []int
fmt.Printf("Sum of empty slice: %d\n", Sum[int](emptyInts))
```

**执行结果**：

```
=== Type Inference ===
Inferred Min(42, 17): 17
Inferred Sum: 6
Sum of empty slice: 0
```

**要点**：
- 正常调用时编译器从参数自动推断类型参数
- 空切片 `[]int{}` 虽然有类型信息，但某些场景编译器无法推断时需手动指定
- 显式指定语法：`FuncName[Type](args)`，如 `Sum[int](emptyInts)`

---

## 关键对比：三种约束定义方式

| 方式 | 示例 | 适用场景 |
|------|------|---------|
| 联合类型 | `~int \| ~float64 \| ~string` | 限定具体类型集合，使用运算符 |
| 方法约束 | `String() string` | 约束类型行为，调用方法 |
| 组合约束 | `~string \| ~[]byte` + `String() string` | 同时限定类型和行为 |

**重要规则**：
- 联合类型中只能放具体类型（含 `~`），**不能放接口**
- `~T` 包含底层类型为 T 的所有自定义类型，不加 `~` 只匹配 T 本身
- 约束越精确，函数能做的操作越多（`Numeric` 允许算术，`Ordered` 允许比较）

---

## 完整可运行代码

```go
// generic_constraints.go
// Learn advanced generic constraints and custom type constraints

package main

import (
	"fmt"
	"sort"
)

// Define custom constraints using interfaces

type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64 | ~string
}

type Stringer interface {
	String() string
}

// Combined constraint: union types + method requirement
type StringLike interface {
	~string | ~[]byte
	String() string
}

func Sum[T Numeric](values []T) T {
	var sum T
	for _, v := range values {
		sum += v
	}
	return sum
}

func Min[T Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func Sort[T Ordered](slice []T) {
	n := len(slice)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if slice[j] > slice[j+1] {
				slice[j], slice[j+1] = slice[j+1], slice[j]
			}
		}
	}
}

func FormatSlice[T Stringer](slice []T) []string {
	result := make([]string, len(slice))
	for i, v := range slice {
		result[i] = v.String()
	}
	return result
}

type NumericStack[T Numeric] struct {
	items []T
}

func (s *NumericStack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *NumericStack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}

	index := len(s.items) - 1
	item := s.items[index]
	s.items = s.items[:index]
	return item, true
}

func (s *NumericStack[T]) Sum() T {
	var sum T
	for _, item := range s.items {
		sum += item
	}
	return sum
}

type OrderedMap[K Ordered, V any] struct {
	keys   []K
	values map[K]V
}

func NewOrderedMap[K Ordered, V any]() *OrderedMap[K, V] {
	return &OrderedMap[K, V]{
		keys:   make([]K, 0),
		values: make(map[K]V),
	}
}

func (om *OrderedMap[K, V]) Set(key K, value V) {
	if _, exists := om.values[key]; !exists {
		insertIndex := sort.Search(len(om.keys), func(i int) bool {
			return om.keys[i] >= key
		})

		om.keys = append(om.keys, key)
		copy(om.keys[insertIndex+1:], om.keys[insertIndex:])
		om.keys[insertIndex] = key
	}
	om.values[key] = value
}

func (om *OrderedMap[K, V]) Get(key K) (V, bool) {
	value, exists := om.values[key]
	return value, exists
}

func (om *OrderedMap[K, V]) Keys() []K {
	result := make([]K, len(om.keys))
	copy(result, om.keys)
	return result
}

func (om *OrderedMap[K, V]) Values() []V {
	result := make([]V, len(om.keys))
	for i, key := range om.keys {
		result[i] = om.values[key]
	}
	return result
}

type Resettable interface {
	Reset()
}

type Counter[T Numeric] struct {
	count T
	step  T
}

func (c *Counter[T]) Increment() { c.count += c.step }
func (c *Counter[T]) Value() T   { return c.count }
func (c *Counter[T]) Reset()     { var zero T; c.count = zero }

func ResetAll[T Resettable](items []T) {
	for _, item := range items {
		item.Reset()
	}
}

type ReadWriter[T any] interface {
	Read() (T, error)
	Write(T) error
}

type Buffer[T any] struct {
	data []T
	pos  int
}

func (b *Buffer[T]) Read() (T, error) {
	if b.pos >= len(b.data) {
		var zero T
		return zero, fmt.Errorf("end of buffer")
	}

	item := b.data[b.pos]
	b.pos++
	return item, nil
}

func (b *Buffer[T]) Write(item T) error {
	b.data = append(b.data, item)
	return nil
}

func (b *Buffer[T]) Reset() {
	b.data = b.data[:0]
	b.pos = 0
}

func ProcessReadWriter[T any, RW ReadWriter[T]](rw RW) []T {
	var results []T
	for {
		item, err := rw.Read()
		if err != nil {
			break
		}
		results = append(results, item)
	}
	return results
}

type Temperature float64

func (t Temperature) String() string {
	return fmt.Sprintf("%.1f°C", float64(t))
}

type Distance int

func (d Distance) String() string {
	return fmt.Sprintf("%dm", int(d))
}

func main() {
	fmt.Println("=== Numeric Constraints ===")

	intSlice := []int{1, 2, 3, 4, 5}
	floatSlice := []float64{1.1, 2.2, 3.3, 4.4, 5.5}

	fmt.Printf("Sum of ints: %d\n", Sum(intSlice))
	fmt.Printf("Sum of floats: %.2f\n", Sum(floatSlice))

	temperatures := []Temperature{20.5, 25.0, 18.3, 22.7}
	fmt.Printf("Sum of temperatures: %s\n", Sum(temperatures).String())

	fmt.Println("\n=== Ordered Constraints ===")

	fmt.Printf("Min(10, 5): %d\n", Min(10, 5))
	fmt.Printf("Min(3.14, 2.71): %.2f\n", Min(3.14, 2.71))
	fmt.Printf("Min(\"banana\", \"apple\"): %s\n", Min("banana", "apple"))

	numbers := []int{64, 34, 25, 12, 22, 11, 90}
	fmt.Printf("Before sort: %v\n", numbers)
	Sort(numbers)
	fmt.Printf("After sort: %v\n", numbers)

	words := []string{"zebra", "apple", "banana", "cherry"}
	fmt.Printf("Before sort: %v\n", words)
	Sort(words)
	fmt.Printf("After sort: %v\n", words)

	fmt.Println("\n=== Stringer Constraints ===")

	temps := []Temperature{20.5, 25.0, 18.3}
	distances := []Distance{100, 250, 75}

	tempStrings := FormatSlice(temps)
	distanceStrings := FormatSlice(distances)

	fmt.Printf("Temperature strings: %v\n", tempStrings)
	fmt.Printf("Distance strings: %v\n", distanceStrings)

	fmt.Println("\n=== Generic Data Structures ===")

	stack := &NumericStack[int]{}

	for _, val := range []int{10, 20, 30, 40} {
		stack.Push(val)
		fmt.Printf("Pushed %d, stack sum: %d\n", val, stack.Sum())
	}

	for i := 0; i < 2; i++ {
		if val, ok := stack.Pop(); ok {
			fmt.Printf("Popped %d, stack sum: %d\n", val, stack.Sum())
		}
	}

	fmt.Println("\n=== Ordered Map ===")

	om := NewOrderedMap[string, int]()

	items := map[string]int{
		"zebra":  26,
		"apple":  1,
		"banana": 2,
		"cherry": 3,
		"date":   4,
	}

	for key, value := range items {
		om.Set(key, value)
		fmt.Printf("Added %s: %d\n", key, value)
	}

	fmt.Printf("Ordered keys: %v\n", om.Keys())
	fmt.Printf("Ordered values: %v\n", om.Values())

	if value, ok := om.Get("banana"); ok {
		fmt.Printf("Retrieved banana: %d\n", value)
	}

	fmt.Println("\n=== Resettable Constraint ===")

	counter1 := &Counter[int]{step: 1}
	counter2 := &Counter[float64]{step: 0.5}

	for i := 0; i < 3; i++ {
		counter1.Increment()
		counter2.Increment()
	}

	fmt.Printf("Counter1 value: %d\n", counter1.Value())
	fmt.Printf("Counter2 value: %.1f\n", counter2.Value())

	counters := []Resettable{counter1, counter2}
	ResetAll(counters)

	fmt.Printf("After reset - Counter1: %d, Counter2: %.1f\n",
		counter1.Value(), counter2.Value())

	fmt.Println("\n=== ReadWriter Interface ===")

	buffer := &Buffer[string]{}

	testData := []string{"hello", "world", "go", "generics"}
	for _, data := range testData {
		buffer.Write(data)
	}

	fmt.Printf("Buffer data: %v\n", buffer.data)

	results := ProcessReadWriter(buffer)
	fmt.Printf("Processed results: %v\n", results)

	fmt.Println("\n=== Type Inference ===")

	fmt.Printf("Inferred Min(42, 17): %d\n", Min(42, 17))
	fmt.Printf("Inferred Sum: %d\n", Sum([]int{1, 2, 3}))

	var emptyInts []int
	fmt.Printf("Sum of empty slice: %d\n", Sum[int](emptyInts))

	fmt.Println("Generic constraints examples completed")
}
```

运行方式：

```bash
go run generic_constraints.go
```

> **注意**：原始 solution 文件中 `StringLike` 约束写为 `~string | fmt.Stringer`，联合类型中不能包含接口，会导致编译错误：`cannot use fmt.Stringer in union (fmt.Stringer contains methods)`。文档中的代码已修复为 `~string | ~[]byte` + `String() string` 的组合约束方式。
