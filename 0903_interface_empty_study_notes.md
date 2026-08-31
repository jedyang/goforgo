# Go 空接口与类型断言学习笔记

## 1. 空接口 interface{} — 接收任意类型

`interface{}`（Go 1.18+ 也可写为 `any`）是**没有方法要求的接口**，任何类型都自动满足它：

```go
func printAnything(value interface{}) {
    fmt.Printf("Value: %v, Type: %T\n", value, value)
}

printAnything(42)          // Value: 42, Type: int
printAnything("hello world") // Value: hello world, Type: string
printAnything(3.14159)     // Value: 3.14159, Type: float64
printAnything(true)        // Value: true, Type: bool
printAnything([]int{1, 2, 3}) // Value: [1 2 3], Type: []int
```

**要点**：
- `interface{}` 不要求任何方法，所以所有类型都满足
- `%T` 打印值的类型，`%v` 打印值本身
- Go 1.18+ 可以用 `any` 代替 `interface{}`，两者完全等价

---

## 2. 类型断言 — 从接口中提取具体类型

### 安全断言（带 ok 检查）

```go
func handleValue(value interface{}) {
    if str, ok := value.(string); ok {
        fmt.Printf("It's a string: %s (length: %d)\n", str, len(str))
        return
    }

    if num, ok := value.(int); ok {
        fmt.Printf("It's an int: %d (doubled: %d)\n", num, num*2)
        return
    }

    if b, ok := value.(bool); ok {
        fmt.Printf("It's a bool: %t (negated: %t)\n", b, !b)
        return
    }

    fmt.Printf("Unknown type: %T\n", value)
}
```

调用结果：
```
It's a string: Go programming (length: 14)
It's an int: 25 (doubled: 50)
It's a bool: false (negated: true)
Unknown type: float64   ← float64 没有匹配的 case
```

**语法**：`value.(Type)` — 断言 value 的底层类型是 Type
- 返回两个值：`str, ok` — str 是转换后的值，ok 表示断言是否成功
- 如果 `ok == false`，str 为零值，不会 panic

### 不安全断言（不带 ok）

```go
var value interface{} = "hello"

// 不安全 — 如果类型不匹配会 panic！
str := value.(string)   // ✓ 成功，str = "hello"
num := value.(int)      // ✗ panic: interface conversion: interface is string, not int
```

**要点**：始终使用带 `ok` 的安全断言，除非你100%确定类型。不安全断言类型不匹配时会直接 panic。

---

## 3. Type Switch — 更优雅的类型判断

`switch value.(type)` 是专门用于接口类型判断的 switch 语法：

```go
func processValue(value interface{}) {
    switch v := value.(type) {
    case string:
        fmt.Printf("String processing: '%s' -> '%s'\n", v, strings.ToUpper(v))
    case int:
        fmt.Printf("Int processing: %d -> %d\n", v, v*v)
    case float64:
        fmt.Printf("Float processing: %.2f -> %.2f\n", v, math.Sqrt(v))
    case []int:
        var sum int
        for _, num := range v {
            sum += num
        }
        fmt.Printf("Slice processing: %v -> sum: %d\n", v, sum)
    case bool:
        if v {
            result = "yes"
        } else {
            result = "no"
        }
        fmt.Printf("Bool processing: %t -> %s\n", v, result)
    default:
        fmt.Printf("Unknown type processing: %T = %v\n", v, v)
    }
}
```

调用结果：
```
String processing: 'hello' -> 'HELLO'
Int processing: 5 -> 25
Float processing: 16.00 -> 4.00
Slice processing: [1 2 3 4 5] -> sum: 15
Bool processing: true -> yes
Unknown type processing: struct {} = {}
```

**要点**：
- `v := value.(type)` — 在每个 case 分支中，`v` 自动变成该分支的类型（不需要再断言）
- `case string:` — 匹配 string 类型时，`v` 就是 string，可以直接调用 string 的方法
- `default:` — 兜底处理未知类型
- 比 if-else 断言链更简洁、更易读

---

## 4. []interface{} — 存储混合类型的切片

```go
var mixed []interface{}
mixed = append(mixed, 42)
mixed = append(mixed, "hello")
mixed = append(mixed, 3.14)
mixed = append(mixed, true)
mixed = append(mixed, []int{1, 2, 3})

for i, item := range mixed {
    fmt.Printf("Index %d: %v (%T)\n", i, item, item)
}
```

执行结果：
```
Index 0: 42 (int)
Index 1: hello (string)
Index 2: 3.14 (float64)
Index 3: true (bool)
Index 4: [1 2 3] ([]int)
```

**要点**：`[]interface{}` 可以存储任意类型的值，但代价是**失去了类型安全**——取出时需要类型断言才能使用。

---

## 5. map[string]interface{} — 存储混合类型的 Map

类似 JSON 数据结构，键是 string，值可以是任意类型：

```go
data := make(map[string]interface{})
data["name"] = "Alice"
data["age"] = 30
data["height"] = 5.8
data["married"] = true

// 安全提取值
if name, ok := data["name"].(string); ok {
    fmt.Printf("Name is: %s\n", name)
}
if age, ok := data["age"].(int); ok {
    fmt.Printf("Age is: %d\n", age)
}
```

执行结果：
```
name: Alice (string)
age: 30 (int)
height: 5.8 (float64)
married: true (bool)
Name is: Alice
Age is: 30
```

**要点**：
- `map[string]interface{}` 是解析 JSON 的常见模式（`json.Unmarshal` 到这种 map）
- 取值时需要类型断言：`data["name"].(string)`
- 常见于配置文件、API 响应等灵活数据结构

---

## 知识点总结

| 知识点 | 关键概念 |
|---|---|
| 空接口 `interface{}` / `any` | 无方法要求，任何类型都满足，可接收任意值 |
| 类型断言（安全） | `value.(Type)` 返回 `(值, ok)`，ok 为 false 不 panic |
| 类型断言（不安全） | `value.(Type)` 只返回值，类型不匹配会 panic |
| Type Switch | `switch v := value.(type)` 自动推断类型，比 if-else 更优雅 |
| `[]interface{}` | 存储混合类型切片，取出需类型断言 |
| `map[string]interface{}` | 类似 JSON 结构，键 string 值任意类型 |
