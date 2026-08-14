# 3.4 Go range 循环学习笔记

## 1. range 遍历切片 — 获取索引和值

`for index, value := range slice` 同时获取索引和值：

```go
package main

import "fmt"

func main() {
    numbers := []int{10, 20, 30, 40, 50}

    // 同时获取索引和值
    fmt.Println("Numbers with index and value:")
    for index, value := range numbers {
        fmt.Printf("Index %d: %d\n", index, value)
    }
}
```

执行结果：

```
Numbers with index and value:
Index 0: 10
Index 1: 20
Index 2: 30
Index 3: 40
Index 4: 50
```

**要点**：
- `range numbers` 返回两个值：索引（从 0 开始）和该位置的元素值
- `index` 和 `value` 都是每次迭代自动赋值的局部变量
- 这是 Go 遍历集合最常用的方式，比手动 `for i := 0; i < len(slice); i++` 更简洁

---

## 2. range 只获取值 — 用 `_` 忽略索引

不需要索引时，用 `_` 忽略：

```go
package main

import "fmt"

func main() {
    fruits := []string{"apple", "banana", "cherry"}

    // 只用值，忽略索引
    fmt.Println("Fruits (values only):")
    for _, fruit := range fruits {
        fmt.Println("Fruit:", fruit)
    }
}
```

执行结果：

```
Fruits (values only):
Fruit: apple
Fruit: banana
Fruit: cherry
```

**要点**：
- `_` 是空白标识符，表示忽略该返回值
- 如果只写 `for fruit := range fruits`，`fruit` 是索引而不是值（Go 默认只返回索引）
- 必须写 `_, fruit` 才能获取值，这是常见的 Go 新手陷阱

---

## 3. range 只获取索引 — 省略第二个返回值

不需要值时，只接收索引：

```go
package main

import "fmt"

func main() {
    fruits := []string{"apple", "banana", "cherry"}

    // 只用索引
    fmt.Println("Fruits (index only):")
    for index := range fruits {
        fmt.Println("Index:", index)
    }
}
```

执行结果：

```
Fruits (index only):
Index: 0
Index: 1
Index: 2
```

**要点**：
- `for index := range fruits` — 只接收一个返回值，该值是索引
- 注意：`for value := range fruits` 中 `value` 实际上是索引，不是元素值！
- 如果需要元素值，必须用 `for _, value := range fruits`

---

## 4. range 遍历字符串 — 按 rune（Unicode 字符）遍历

`range` 遍历字符串时，返回的是 rune（Unicode 码点），不是 byte：

```go
package main

import "fmt"

func main() {
    message := "Hello"

    // 遍历字符串的每个字符
    fmt.Println("String characters:")
    for pos, char := range message {
        fmt.Printf("Position %d: %c\n", pos, char)
    }
}
```

执行结果：

```
String characters:
Position 0: H
Position 1: e
Position 2: l
Position 3: l
Position 4: O
```

**要点**：
- `range message` 返回两个值：字节位置（不是字符位置）和 rune（int32 类型的 Unicode 码点）
- `%c` 格式化动词将 rune 输出为字符
- 对于纯 ASCII 字符串，字节位置和字符位置一致
- 对于包含多字节 Unicode 字符的字符串，pos 可能跳跃（如中文每个字符占 3 字节）：
  ```go
  msg := "你好"
  // Position 0: 你  ( rune，占 3 字节)
  // Position 3: 好  ( rune，占 3 字节)
  ```
- 这是 Go 处理字符串的核心机制：字符串底层是 byte 序列，range 按 rune 解码遍历

---

## 5. range 遍历 map — 获取键和值

`for key, value := range map` 同时获取键和值：

```go
package main

import "fmt"

func main() {
    scores := map[string]int{"Alice": 95, "Bob": 87, "Charlie": 92}

    // 同时获取键和值
    fmt.Println("Scores (key and value):")
    for name, score := range scores {
        fmt.Printf("%s scored %d\n", name, score)
    }
}
```

执行结果：

```
Scores (key and value):
Alice scored 95
Bob scored 87
Charlie scored 92
```

**要点**：
- `range map` 返回键和值，顺序是**不确定的**（map 是无序数据结构）
- 每次运行 map 的 range 链路可能不同（本例恰好按 Alice/Bob/Charlie 输出，但其他运行可能不同）
- 如果需要按特定顺序遍历 map，需先排序键：
  ```go
  keys := make([]string, 0, len(scores))
  for k := range scores { keys = append(keys, k) }
  sort.Strings(keys)
  for _, k := range keys { fmt.Println(k, scores[k]) }
  ```

---

## 6. range 遍历 map — 只获取键或只获取值

```go
package main

import "fmt"

func main() {
    scores := map[string]int{"Alice": 95, "Bob": 87, "Charlie": 92}

    // 只获取键
    fmt.Println("Students (keys only):")
    for name := range scores {
        fmt.Println("Student:", name)
    }

    // 只获取值
    fmt.Println("\nScores (values only):")
    for _, score := range scores {
        fmt.Println("Score:", score)
    }
}
```

执行结果：

```
Students (keys only):
Student: Alice
Student: Bob
Student: Charlie

Scores (values only):
Score: 95
Score: 87
Score: 92
```

**要点**：
- `for name := range scores` — 只接收键（与切片类似，range 默认只返回第一个值）
- `for _, score := range scores` — 用 `_` 忽略键，只获取值
- map 遍历的顺序每次可能不同，不应依赖遍历顺序

---

## 7. range 遍历 channel — 接收所有值直到 channel 关闭

`for value := range ch` 持续从 channel 接收值，直到 channel 关闭：

```go
package main

import "fmt"

func main() {
    fmt.Println("Channel values:")
    ch := make(chan int, 3)
    ch <- 1
    ch <- 2
    ch <- 3
    close(ch)

    for value := range ch {
        fmt.Println("Received:", value)
    }
}
```

执行结果：

```
Channel values:
Received: 1
Received: 2
Received: 3
```

**要点**：
- `range ch` 持续从 channel 接收值，直到 channel 被 close
- `close(ch)` 必须调用，否则 range 会永远阻塞等待新值
- range 返回单个值（channel 只有一个返回值：接收到的值）
- channel 关闭后，range 自动结束循环，不会阻塞
- 本例使用缓冲 channel（`make(chan int, 3)`），发送 3 个值后关闭，range 依次接收

---

## 知识点总结

| 知识点 | 关键概念 |
|---|---|
| range 切片（索引+值） | `for i, v := range slice` 同时获取索引和值 |
| range 只取值 | `for _, v := range slice` 用 `_` 忽略索引 |
| range 只取索引 | `for i := range slice` 只接收索引，不是值 |
| range 字符串 | 返回字节位置和 rune，多字节字符位置会跳跃 |
| range map（键+值） | `for k, v := range map` 遍历顺序不确定 |
| range map 只取键/值 | `for k := range map` 或 `for _, v := range map` |
| range channel | 持续接收直到 close，必须关闭否则阻塞 |
