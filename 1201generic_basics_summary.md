---
theme: default
themeName: "默认主题"
title: "1201generic_basics_summary"
---

# 12.1 Go 泛型基础 (Generic Basics)

> Go 1.18 引入了泛型（Generics），允许编写类型参数化的函数和数据结构，在保持类型安全的同时减少重复代码。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | 泛型函数 + 类型约束 | `[T constraint]` 声明类型参数，约束限定可用类型 |
| 2 | `cmp.Ordered` 约束 — 有序类型 | 支持 `<` `>` `<=` `>=` 的类型（数字、字符串） |
| 3 | `comparable` 约束 — 可比较类型 | 仅支持 `==` `!=` 的类型 |
| 4 | `any` 约束 — 任意类型 | `any` 是 `interface{}` 的别名，无任何约束 |
| 5 | 泛型数据结构 | `type Stack[T any] struct` — 类型参数化结构体 |
| 6 | 泛型方法 | `func (s *Stack[T]) Push(item T)` — 方法签名携带类型参数 |
| 7 | 多类型参数 | `[T, U any]` — 函数同时操作两种类型 |
| 8 | 泛型高阶函数 | `MapSlice` / `Filter` — 函数式编程模式 |

---

## 1. 泛型函数 + 类型约束

泛型函数通过 `[T constraint]` 声明类型参数，调用时自动推断或显式指定具体类型。

```go
func Max[T cmp.Ordered](a, b T) T {
    if a > b {
        return a
    }
    return b
}
```

**执行结果**：

```
=== Generic Functions ===
Max(5, 10): 10
Max(3.14, 2.71): 3.14
Max("apple", "banana"): banana
```

**要点**：
- `[T cmp.Ordered]` — 声明类型参数 T，约束为 `cmp.Ordered`（支持排序的类型）
- 同一个函数 `Max` 适用于 `int`、`float64`、`string` 等多种类型
- 调用时无需显式指定类型：`Max(5, 10)` 自动推断 T 为 int
- `cmp.Ordered` 是 Go 1.21 新增的约束，取代了旧版 `golang.org/x/exp/constraints.Ordered`

---

## 2. cmp.Ordered 约束 — 有序类型

`cmp.Ordered` 约束允许使用 `<` `>` `<=` `>=` 运算符，适用于所有有序类型。

```go
import "cmp"

func Max[T cmp.Ordered](a, b T) T {
    if a > b {
        return a
    }
    return b
}
```

**`cmp.Ordered` 包含的类型**：

| 类型类别 | 具体类型 |
|---------|---------|
| 整数 | int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, uintptr |
| 浮点数 | float32, float64 |
| 字符串 | string |

**要点**：
- `comparable` 只支持 `==` 和 `!=`，**不支持** `>` `<` 等运算符
- 如果 `Max` 用 `[T comparable]`，编译会报错：`invalid operation: a > b (type parameter T cannot use operator >)`
- 需要 `>` 运算符时必须使用 `cmp.Ordered`

---

## 3. comparable 约束 — 可比较类型

`comparable` 是内置约束，只允许使用 `==` 和 `!=` 运算符。

```go
func Contains[T comparable](slice []T, item T) bool {
    for _, v := range slice {
        if v == item {
            return true
        }
    }
    return false
}
```

**执行结果**：

```
=== Generic Slice Operations ===
Contains 3: true
Contains 6: false
Contains "go": true
```

**要点**：
- `comparable` 是 Go 内置的约束接口，所有支持 `==` 的类型都满足
- 适用于查找、去重等只需要判断相等性的场景
- `int`、`float64`、`string`、`bool` 等基础类型都满足 `comparable`
- 结构体如果所有字段都是 `comparable`，则结构体本身也是 `comparable`

---

## 4. any 约束 — 任意类型

`any` 是 `interface{}` 的类型别名，不施加任何约束。

```go
type Stack[T any] struct {
    items []T
}
```

**要点**：
- `any` 等价于 `interface{}`，但更简洁
- 适用于不需要对类型参数做任何运算的场景（如容器类型）
- `any` 类型的变量只能做 `interface{}` 允许的操作

---

## 5. 泛型数据结构

类型参数化结构体是泛型最常见的用途之一——实现类型安全的容器。

```go
type Stack[T any] struct {
    items []T
}

func (s *Stack[T]) Push(item T) {
    s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }

    index := len(s.items) - 1
    item := s.items[index]
    s.items = s.items[:index]
    return item, true
}

func (s *Stack[T]) Peek() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }

    return s.items[len(s.items)-1], true
}

func (s *Stack[T]) Size() int {
    return len(s.items)
}
```

**执行结果**：

```
=== Generic Stack ===
Stack size: 3
Top item: 30
Popped: 30
Popped: 20
Popped: 10

String stack contents:
Popped: third
Popped: second
Popped: first
```

**要点**：
- `type Stack[T any] struct` — 结构体名称后声明类型参数
- 方法签名必须携带类型参数：`func (s *Stack[T]) Push(item T)`
- `var zero T` — 获取 T 类型的零值（int 为 0，string 为 ""，struct 为 nil）
- `Stack[int]` 和 `Stack[string]` 是完全不同的类型，编译器保证类型安全

---

## 6. 泛型方法 — 零值处理模式

泛型方法中处理"空/不存在"时的标准模式：返回零值 + bool 标志。

```go
func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T   // 获取 T 的零值
        return zero, false
    }
    // ...
    return item, true
}
```

**要点**：
- `var zero T` 返回类型参数的零值（泛型无法用 `return nil`，因为 T 可能是值类型）
- `bool` 标志区分"零值结果"和"空/不存在"
- 这与 Go 中 map 查找的 `val, ok := m[key]` 模式一致

---

## 7. 多类型参数

泛型函数可以有多个类型参数，用逗号分隔。

```go
func MapSlice[T, U any](slice []T, fn func(T) U) []U {
    result := make([]U, len(slice))
    for i, v := range slice {
        result[i] = fn(v)
    }
    return result
}
```

**执行结果**：

```
=== Generic Higher-Order Functions ===
Squares: [1 4 9 16 25]
Number strings: [num-1 num-2 num-3 num-4 num-5]
```

**要点**：
- `[T, U any]` — 两个类型参数，T 是输入类型，U 是输出类型
- `MapSlice(numbers, func(n int) int { return n * n })` — T=int, U=int
- `MapSlice(numbers, func(n int) string { return fmt.Sprintf("num-%d", n) })` — T=int, U=string
- 类型参数从函数字面值自动推断，无需显式指定

---

## 8. 泛型高阶函数

结合泛型和函数参数，实现函数式编程的 `Map` 和 `Filter` 模式。

```go
// Map: 对每个元素应用转换函数
func MapSlice[T, U any](slice []T, fn func(T) U) []U {
    result := make([]U, len(slice))
    for i, v := range slice {
        result[i] = fn(v)
    }
    return result
}

// Filter: 保留满足谓词的元素
func Filter[T any](slice []T, predicate func(T) bool) []T {
    var result []T
    for _, v := range slice {
        if predicate(v) {
            result = append(result, v)
        }
    }
    return result
}
```

**执行结果**：

```
Squares: [1 4 9 16 25]
Number strings: [num-1 num-2 num-3 num-4 num-5]
Even numbers: [2 4 6 8 10]
Numbers > 5: [6 7 8 9 10]
Long words: [test generics programming]
```

**要点**：
- `MapSlice` — 输入 `[]T`，输出 `[]U`，类型可以不同
- `Filter` — 输入输出类型相同（`[]T`），谓词函数返回 `bool`
- 泛型让高阶函数成为可能——没有泛型则需要为每种类型写一个版本

---

## 关键对比：三种内置约束

| 约束 | 允许的运算 | 包含的类型 | 典型用途 |
|------|-----------|-----------|---------|
| `any` | 无（interface{} 操作） | 所有类型 | 容器、通用数据结构 |
| `comparable` | `==` `!=` | 所有支持相等的类型 | 查找、去重、Contains |
| `cmp.Ordered` | `<` `>` `<=` `>=` `==` `!=` | 数字 + 字符串 | 排序、Max/Min、比较 |

---

## 完整可运行代码

```go
// generic_basics.go
// Learn the fundamentals of generics in Go (Go 1.18+)

package main

import (
	"cmp"
	"fmt"
)

// Generic function with type parameter
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Generic slice function
func Contains[T comparable](slice []T, item T) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

// Generic data structure
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}

	index := len(s.items) - 1
	item := s.items[index]
	s.items = s.items[:index]
	return item, true
}

func (s *Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}

	return s.items[len(s.items)-1], true
}

func (s *Stack[T]) Size() int {
	return len(s.items)
}

// Generic map function
func MapSlice[T, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// Generic filter function
func Filter[T any](slice []T, predicate func(T) bool) []T {
	var result []T
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

func main() {
	fmt.Println("=== Generic Functions ===")

	fmt.Printf("Max(5, 10): %d\n", Max(5, 10))
	fmt.Printf("Max(3.14, 2.71): %.2f\n", Max(3.14, 2.71))
	fmt.Printf("Max(\"apple\", \"banana\"): %s\n", Max("apple", "banana"))

	fmt.Println("\n=== Generic Slice Operations ===")

	numbers := []int{1, 2, 3, 4, 5}
	fmt.Printf("Contains 3: %t\n", Contains(numbers, 3))
	fmt.Printf("Contains 6: %t\n", Contains(numbers, 6))

	words := []string{"hello", "world", "go"}
	fmt.Printf("Contains \"go\": %t\n", Contains(words, "go"))

	fmt.Println("\n=== Generic Stack ===")

	intStack := &Stack[int]{}

	intStack.Push(10)
	intStack.Push(20)
	intStack.Push(30)

	fmt.Printf("Stack size: %d\n", intStack.Size())

	if top, ok := intStack.Peek(); ok {
		fmt.Printf("Top item: %d\n", top)
	}

	for intStack.Size() > 0 {
		if item, ok := intStack.Pop(); ok {
			fmt.Printf("Popped: %d\n", item)
		}
	}

	stringStack := &Stack[string]{}
	stringStack.Push("first")
	stringStack.Push("second")
	stringStack.Push("third")

	fmt.Printf("\nString stack contents:\n")
	for stringStack.Size() > 0 {
		if item, ok := stringStack.Pop(); ok {
			fmt.Printf("Popped: %s\n", item)
		}
	}

	fmt.Println("\n=== Generic Higher-Order Functions ===")

	numbers = []int{1, 2, 3, 4, 5}

	squares := MapSlice(numbers, func(n int) int { return n * n })
	fmt.Printf("Squares: %v\n", squares)

	numStrings := MapSlice(numbers, func(n int) string { return fmt.Sprintf("num-%d", n) })
	fmt.Printf("Number strings: %v\n", numStrings)

	allNumbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	evens := Filter(allNumbers, func(n int) bool { return n%2 == 0 })
	fmt.Printf("Even numbers: %v\n", evens)

	greaterThan5 := Filter(allNumbers, func(n int) bool { return n > 5 })
	fmt.Printf("Numbers > 5: %v\n", greaterThan5)

	allWords := []string{"a", "go", "test", "generics", "programming"}
	longWords := Filter(allWords, func(word string) bool { return len(word) > 3 })
	fmt.Printf("Long words: %v\n", longWords)
}
```

运行方式：

```bash
go run generic_basics.go
```

> **注意**：原始 solution 文件中 `Max` 使用了 `[T comparable]` 约束但包含 `>` 运算符，这会导致编译错误。`comparable` 只支持 `==`/`!=`，需要使用 `>` 时应改为 `[T cmp.Ordered]`（Go 1.21+）。文档中的代码已修复此问题。
