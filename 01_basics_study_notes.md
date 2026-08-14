# Go 基础知识学习笔记

## 1. 包声明（Package Declaration）

每个 Go 文件必须以 `package` 声明开头，表示该文件属于哪个包。可独立执行的 Go 程序必须有一个 `package main` 声明。

```go
package main

import "fmt"

func main() {
    fmt.Println("Package declaration is working!")
}
```

执行结果：

```
Package declaration is working!
```

**要点**：
- `package main` 是可执行程序的入口包，编译后生成可执行文件
- 其他包名（如 `package math`）是库包，不能直接运行
- 同一个目录下的所有 `.go` 文件必须声明相同的包名

---

## 2. 导入包（Import）

Go 使用 `import` 关键字引入其他包的功能。单个包用单行导入：

```go
package main

import "fmt"

func main() {
    fmt.Println("Learning about imports!")
}
```

执行结果：

```
Learning about imports!
```

**要点**：
- `import "fmt"` 引入标准库的格式化输出包
- 导入但未使用的包会导致编译错误（Go 不允许无用导入）

---

## 3. 多包导入（Multiple Imports）

导入多个包时，推荐使用括号分组写法：

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    fmt.Println("Current time:")
    fmt.Println(time.Now())
}
```

执行结果：

```
Current time:
2026-07-23 17:16:53.5315386 +0800 CST m=+0.000529001
```

**要点**：
- 分组导入比逐行写多个 `import` 更清晰，是 Go 推荐风格
- `time.Now()` 返回当前时间，`fmt.Println` 会自动格式化输出
- 导入的每个包都必须被使用，否则编译报错

---

## 4. main 函数 — 程序入口

`func main()` 是可执行程序的唯一入口点，程序从这里开始执行：

```go
package main

import "fmt"

// Fixed: Created the main function and moved the print statement inside
func main() {
    fmt.Println("This is the main function!")
}
```

执行结果：

```
This is the main function!
```

**要点**：
- `func main()` 不接收参数，也不返回值
- 没有 `main` 函数的 Go 程序无法编译运行
- 所有可执行代码都必须在函数内部，不能像脚本语言那样在函数外直接写语句

---

## 5. Hello World — 第一个程序

```go
package main

import "fmt"

// Fixed: Changed the output to "Hello, GoForGo!" as requested
func main() {
    fmt.Println("Hello, GoForGo!")
}
```

执行结果：

```
Hello, GoForGo!
```

**要点**：
- 这是 Go 最简单的完整程序：包声明 → 导入 → main 函数 → 一行输出
- `fmt.Println` 输出字符串并自动换行

---

## 6. 注释（Comments）

Go 支持两种注释方式：单行注释和多行注释。

```go
package main

import "fmt"

// This is a single-line comment
/*
This program demonstrates the use of comments in Go.
It prints a message about code readability.
*/
func main() {
    fmt.Println("Comments help make code readable!")
    // This line prints a message to the console
}
```

执行结果：

```
Comments help make code readable!
```

**要点**：
- `//` 是单行注释，从 `//` 到行尾的内容被编译器忽略
- `/* ... */` 是多行注释，可以跨越多行
- 注释不影响程序执行，但能提高代码可读性
- Go 文档工具 `godoc` 会提取注释生成文档

---

## 7. 输出函数（Print Functions）

`fmt` 包提供了多种输出函数，最常用的是 `Println` 和 `Printf`：

```go
package main

import "fmt"

func main() {
    name := "Gopher"
    age := 5

    // Fixed: Using fmt.Printf with format specifiers
    fmt.Printf("Hello, my name is %s and I am %d years old.\n", name, age)
}
```

执行结果：

```
Hello, my name is Gopher and I am 5 years old.
```

**要点**：
- `fmt.Println()` — 输出值并自动换行，多个参数之间自动加空格
- `fmt.Printf()` — 格式化输出，需要手动加 `\n` 换行
- 常用格式化动词：
  - `%s` — 字符串
  - `%d` — 整数
  - `%v` — 通用格式（任何类型）
  - `%T` — 输出值的类型
  - `%f` — 浮点数
  - `\n` — 换行符

---

## 8. 程序结构（Program Structure）

一个完整的 Go 程序由三个部分组成，顺序固定：包声明 → 导入 → 函数定义：

```go
package main

import "fmt"

/*
This program demonstrates the basic structure of a Go program.
It shows the proper order: package declaration, imports, then functions.
*/
func main() {
    fmt.Println("Understanding Go program structure!")
    fmt.Println("Package -> Imports -> Functions -> Code")
}
```

执行结果：

```
Understanding Go program structure!
Package -> Imports -> Functions -> Code
```

**要点**：
- Go 程序的固定顺序：`package` → `import` → `func`
- `package` 必须是第一行（除了注释）
- `import` 必须在 `package` 之后、函数定义之前
- 函数定义必须在 `import` 之后

---

## 9. 格式化输出与多包协作（Formatting）

结合多个包进行格式化输出：

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    message := "Welcome to Go!"
    fmt.Println(message)
    fmt.Println("Current time:", time.Now())
}
```

执行结果：

```
Welcome to Go!
Current time: 2026-07-23 17:16:59.2784201 +0800 CST m=+0.000511401
```

**要点**：
- `:=` 是短变量声明，只能在函数内部使用
- `fmt.Println` 多参数输出时，参数之间自动插入空格
- 不同包的功能可以组合使用：`fmt` 负责输出，`time` 提供时间数据

---

## 10. 分号规则（Semicolons）

Go 的语法不需要手动添加分号，编译器会自动插入：

```go
package main

import "fmt"

func main() {
    // Fixed: Removed unnecessary semicolons
    fmt.Println("First line")
    fmt.Println("Second line")
    fmt.Println("Third line")
}
```

执行结果：

```
First line
Second line
Third line
```

**要点**：
- Go 不要求语句末尾加分号（和 C/Java 不同）
- 编译器的分号插入规则：如果一行末尾是标识符、数字、字符串、`)` 等特定 token，自动插入分号
- 因此 `{` 不能写在下一行（否则编译器会在上一行末尾插入分号，导致语法错误）
- 正确写法：

```go
func main() {   // { 必须和 func main 在同一行
    // ...
}
```

- 错误写法：

```go
func main()     // 编译器会在此行末尾自动插入分号，导致语法错误
{               // 这行会报 unexpected semicolon or newline before {
    // ...
}
```

---

## 知识点总结

| 知识点 | 关键概念 |
|---|---|
| 包声明 | `package main` 是可执行程序的入口包，同一目录下文件包名必须相同 |
| 单包导入 | `import "fmt"` 引入标准库包，未使用的包会导致编译错误 |
| 多包导入 | `import ("fmt" "time")` 分组写法，Go 推荐风格 |
| main 函数 | `func main()` 是程序唯一入口，无参数无返回值 |
| Hello World | 最简程序：package → import → main → Println |
| 注释 | `//` 单行注释，`/* */` 多行注释，不影响执行 |
| 输出函数 | `Println` 自动换行加空格，`Printf` 格式化输出需手动 `\n` |
| 程序结构 | 固定顺序：package → import → func |
| 格式化输出 | `:=` 短变量声明，多包功能组合使用 |
| 分号规则 | Go 不需要手动加分号，`{` 必须与函数声明在同一行 |
