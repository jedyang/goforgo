# Go 变量与类型学习笔记

## 1. var 声明变量

Go 使用 `var` 关键字声明变量，可以指定类型或让编译器推断：

```go
package main

import "fmt"

func main() {
    var message = "Hello Variables!"

    fmt.Println(message)
}
```

执行结果：

```
Hello Variables!
```

**要点**：
- `var message = "Hello Variables!"` — 省略类型时，编译器根据右值自动推断类型（此处推断为 `string`）
- `var message string = "Hello Variables!"` — 显式指定类型
- `var message string` — 只声明不赋值，变量获得零值（空字符串 `""`）
- `var` 声明可在函数内或函数外使用（包级别）

---

## 2. 短变量声明（:=）

`:=` 是 Go 最常用的变量声明方式，只能在函数内部使用：

```go
package main

import "fmt"

func main() {
    count := 42

    fmt.Printf("Count: %d\n", count)
}
```

执行结果：

```
Count: 42
```

**要点**：
- `:=` 同时完成声明和赋值，编译器自动推断类型（此处推断为 `int`）
- `:=` 只能在函数内部使用，不能用于包级别变量
- `:=` 左侧必须至少有一个新变量，否则应使用 `=` 赋值
- 对比 `var`：`var count = 42` 等价于 `count := 42`，但 `:=` 更简洁

---

## 3. 批量声明变量（var 分组）

多个变量可以用 `var()` 分组声明，更清晰：

```go
package main

import "fmt"

func main() {
    var (
        name = "Alice"
        age  = 30
        city = "Boston"
    )

    fmt.Printf("Name: %s, Age: %d, City: %s\n", name, age, city)
}
```

执行结果：

```
Name: Alice, Age: 30, City: Boston
```

**要点**：
- `var()` 分组写法适合声明多个相关变量，代码更整洁
- 每个变量仍可以单独指定类型或省略类型让编译器推断
- 包级别变量也常用分组写法：
  ```go
  var (
      globalName = "Go"
      globalAge  = 10
  )
  ```

---

## 4. 类型推断（Type Inference）

当变量声明时省略类型，Go 编译器根据右值自动推断：

```go
package main

import "fmt"

func main() {
    language := "Go"
    version := 1.21
    isActive := true

    fmt.Printf("Language: %s %.2f, Active: %t\n", language, version, isActive)
}
```

执行结果：

```
Language: Go 1.21, Active: true
```

**要点**：
- `language := "Go"` → 推断为 `string`
- `version := 1.21` → 推断为 `float64`（Go 中浮点数字面值默认是 `float64`，不是 `float32`）
- `isActive := true` → 推断为 `bool`
- 如果需要特定类型（如 `float32`），必须显式声明：`var version float32 = 1.21`

---

## 5. 零值（Zero Values）

Go 中声明变量但不赋值时，变量自动获得该类型的**零值**：

```go
package main

import "fmt"

func main() {
    var name string
    var count int
    var active bool
    var price float64

    fmt.Printf("String: '%s', Int: %d, Bool: %t, Float: %.1f\n", name, count, active, price)
}
```

执行结果：

```
String: '', Int: 0, Bool: false, Float: 0.0
```

**要点**：
- 各类型的零值：
  - `string` → `""`（空字符串）
  - `int` → `0`
  - `bool` → `false`
  - `float64` → `0.0`
  - 指针、切片、映射、通道、接口、函数 → `nil`
- Go 没有"未初始化变量"的概念，变量总是有确定的值
- 这避免了 C 语言中未初始化变量带来的安全隐患

---

## 6. 常量（Constants）

常量用 `const` 声明，值在编译时确定，运行时不可修改：

```go
package main

import "fmt"

const PI = 3.14159
const AppName = "GoForGo"

func main() {
    fmt.Printf("App: %s, PI: %.5f\n", AppName, PI)
}
```

执行结果：

```
App: GoForGo, PI: 3.14159
```

**要点**：
- `const` 声明的值不可修改，尝试修改会编译报错
- 常量不能用 `:=` 声明
- 常量的值必须在编译时就能确定（不能是函数返回值等运行时结果）
- 常量也可以分组声明：
  ```go
  const (
      PI      = 3.14159
      AppName = "GoForGo"
  )
  ```
- 特殊常量 `iota` 用于生成递增枚举值：
  ```go
  const (
      Sunday = iota    // 0
      Monday           // 1
      Tuesday          // 2
  )
  ```

---

## 7. Go 基本类型

Go 提供丰富的内置类型，变量声明时显式指定类型：

```go
package main

import "fmt"

func main() {
    var name string = "Go"
    var version float64 = 1.21
    var isOpen bool = true
    var users int = 1000000

    fmt.Printf("Language: %s %.2f, Open: %t, Users: %d\n", name, version, isOpen, users)
}
```

执行结果：

```
Language: Go 1.21, Open: true, Users: 1000000
```

**要点**：
- Go 的基本类型：

| 类别 | 类型 |
|---|---|
| 整数 | `int`, `int8`, `int16`, `int32`, `int64`, `uint`, `uint8`...`uint64` |
| 浮点 | `float32`, `float64` |
| 布尔 | `bool` |
| 字符串 | `string` |
| 字符 | `byte`（uint8 的别名），`rune`（int32 的别名，表示 Unicode 字符） |
| 复数 | `complex64`, `complex128` |

- `int` 在 64 位系统上是 64 位，32 位系统上是 32 位
- `float64` 是默认浮点类型，精度比 `float32` 更高
- 显式指定类型时，`var name string = "Go"` 和 `var name = "Go"`（推断）效果相同

---

## 8. 类型转换（Type Conversion）

Go 不支持隐式类型转换，所有跨类型转换必须**显式**进行：

```go
package main

import (
    "fmt"
    "strconv"
)

func main() {
    // These variables have different types
    var number int = 42
    var pi float64 = 3.14159
    var message string = "123"

    floatNumber := float64(number)
    intPi := int(pi)
    convertedNumber, _ := strconv.Atoi(message)

    fmt.Printf("Float: %.2f, Int: %d, Converted: %d\n", floatNumber, intPi, convertedNumber)
}
```

执行结果：

```
Float: 42.00, Int: 3, Converted: 123
```

**要点**：
- 数值类型之间的转换：`float64(number)` 把 `int` 转 `float64`，`int(pi)` 把 `float64` 转 `int`
- `int(pi)` 截断小数部分：3.14159 → 3（不是四舍五入）
- 字符串与数值的转换需要 `strconv` 包：
  - `strconv.Atoi("123")` → 字符串转整数，返回 `(int, error)`
  - `strconv.Itoa(123)` → 整数转字符串
  - `strconv.ParseFloat("3.14", 64)` → 字符串转浮点数
  - `strconv.FormatFloat(3.14, 'f', 2, 64)` → 浮点数转字符串
- Go 不允许隐式转换：`var f float64 = 42` 编译报错，必须写 `var f float64 = float64(42)`
- `convertedNumber, _ := strconv.Atoi(message)` 中 `_` 忽略了可能的错误，实际代码中应处理 error

---

## 9. 变量作用域（Variable Scope）

变量的可见范围取决于声明位置：包级别 > 函数级别 > 块级别：

```go
package main

import "fmt"

var globalMessage = "Global"

func main() {
    localMessage := "Local"

    // This will create a new scope
    if true {
        blockMessage := "Block"
        fmt.Printf("%s %s %s\n", globalMessage, localMessage, blockMessage)
    }

    // blockMessage is not accessible here
    fmt.Printf("%s %s\n", globalMessage, localMessage)
}
```

执行结果：

```
Global Local Block
Global Local
```

**要点**：
- 三层作用域：
  - **包级别**：在所有函数外声明（`var globalMessage = "Global"`），整个包内可见
  - **函数级别**：在函数内声明（`localMessage := "Local"`），该函数内可见
  - **块级别**：在 `if`、`for`、`switch` 等代码块内声明（`blockMessage := "Block"`），只在该块内可见
- 内层作用域可以访问外层变量（块内可以访问 local 和 global）
- 外层作用域不能访问内层变量（函数外不能访问 blockMessage）
- `if true` 是一个永远为真的条件，仅用于演示块作用域

---

## 知识点总结

| 知识点 | 关键概念 |
|---|---|
| var 声明 | `var name = value` 可在函数内外使用，可指定或省略类型 |
| 短变量声明 | `name := value` 只能在函数内使用，自动推断类型 |
| 批量声明 | `var ()` 分组声明多个变量，更整洁 |
| 类型推断 | 省略类型时编译器根据右值推断，浮点默认 `float64` |
| 零值 | 未赋值的变量自动获得零值：string→"", int→0, bool→false, float→0.0 |
| 常量 | `const` 声明不可修改，编译时确定，支持 `iota` 枚举 |
| 基本类型 | int/float/bool/string/rune/byte，无隐式转换 |
| 类型转换 | 必须显式转换：`float64(i)`、`int(f)`，字符串与数值用 `strconv` 包 |
| 变量作用域 | 包级 > 函数级 > 块级，内层可见外层，外层不可见内层 |
