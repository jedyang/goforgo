---
theme: default
themeName: "默认主题"
title: "1001_error_basics_study_notes"
---

# 10.1 Go 错误处理基础学习笔记

## 1. error 接口与 errors.New — 创建和返回错误

Go 用 `error` 接口处理错误，不使用异常机制。error 接口只有一个方法 `Error() string`：

```go
package main

import (
    "errors"
    "fmt"
)

// 返回 (结果, 错误) — Go 的标准错误处理模式
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero") // 创建错误
    }
    return a / b, nil // nil 表示无错误
}

// 验证函数：只返回 error，不返回结果
func validateAge(age int) error {
    if age < 0 {
        return errors.New("age cannot be negative")
    }
    if age > 150 {
        return errors.New("age cannot be greater than 150")
    }
    return nil // 验证通过，返回 nil
}

func main() {
    // 正常调用：err == nil
    result, err := divide(10, 2)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    } else {
        fmt.Printf("10 / 2 = %.2f\n", result)
    }

    // 错误调用：err != nil
    result, err = divide(10, 0)
    if err != nil {
        fmt.Printf("Division by zero error: %v\n", err)
    }

    // 验证多个年龄
    ages := []int{25, -5, 200, 0, 45}
    for _, age := range ages {
        err := validateAge(age)
        if err != nil {
            fmt.Printf("Age %d is invalid: %v\n", age, err)
        } else {
            fmt.Printf("Age %d is valid\n", age)
        }
    }
}
```

执行结果：

```
10 / 2 = 5.00
Division by zero error: division by zero
Age 25 is valid
Age -5 is invalid: age cannot be negative
Age 200 is invalid: age cannot be greater than 150
Age 0 is valid
Age 45 is valid
```

**要点**：
- Go 没有 try-catch 异常机制，用 `(result, error)` 返回值组合处理错误
- `errors.New("message")` — 创建一个简单错误，消息是字符串
- `nil` — 表示"没有错误"，是 error 的零值
- 两种常见模式：
  - `(result, error)` — 函数返回结果 + 可能的错误（如 divide）
  - `error` — 只返回错误，成功时返回 nil（如 validateAge）
- 调用方必须检查 `if err != nil` — 这是 Go 的强制惯例，忽略错误是严重的代码缺陷
- `%v` 格式化动词输出 error 的 Error() 方法的返回值（错误消息字符串）

---

## 2. fmt.Errorf 与 %w — 错误包装与传播

`fmt.Errorf` 用格式化字符串创建错误，`%w` 可以包装底层错误：

```go
package main

import (
    "fmt"
    "strconv"
)

func validateAge(age int) error {
    if age < 0 { return errors.New("age cannot be negative") }
    if age > 150 { return errors.New("age cannot be greater than 150") }
    return nil
}

func parseAndValidateAge(ageStr string) (int, error) {
    // 第1步：解析字符串为整数
    age, err := strconv.Atoi(ageStr)
    if err != nil {
        // %w 包装底层错误，保留原始错误信息
        return 0, fmt.Errorf("failed to parse age: %w", err)
    }

    // 第2步：验证年龄范围
    err = validateAge(age)
    if err != nil {
        // 直接传播错误（不包装）
        return 0, err
    }

    return age, nil
}

func processUserAge(ageStr string) {
    age, err := parseAndValidateAge(ageStr)
    if err != nil {
        fmt.Printf("Error processing age: %v\n", err)
        return
    }
    fmt.Printf("Valid age: %d\n", age)
}

func main() {
    testInputs := []string{"25", "-5", "abc", "200", "30"}
    for _, input := range testInputs {
        fmt.Printf("Processing '%s': ", input)
        processUserAge(input)
    }
}
```

执行结果：

```
Processing '25': Valid age: 25
Processing '-5': Error processing age: age cannot be negative
Processing 'abc': Error processing age: failed to parse age: strconv.Atoi: parsing "abc": invalid syntax
Processing '200': Error processing age: age cannot be greater than 150
Processing '30': Valid age: 30
```

**要点**：
- `fmt.Errorf("failed to parse age: %w", err)` — `%w` 包装底层错误：
  - 输出："failed to parse age: strconv.Atoi: parsing "abc": invalid syntax"
  - 包含了上层消息（"failed to parse age") + 底层原始错误（"invalid syntax")
- `%w` vs `%v`：
  - `%v` — 只格式化错误消息，**不保留底层错误**（无法用 `errors.Unwrap` 解包）
  - `%w` — 格式化错误消息 + **保留底层错误引用**（可以用 `errors.Unwrap(err)` 获取底层错误）
- 错误传播模式：
  - 包装传播：`fmt.Errorf("context: %w", err)` — 添加上下文信息，保留原始错误
  - 直接传播：`return err` — 不添加额外信息，直接传递给上层
- `strconv.Atoi("abc")` 返回 `*strconv.NumError` 类型错误 — 包含函数名、输入字符串和具体错误
- 错误链：parseAndValidateAge 的错误可能来自 strconv（解析失败）或 validateAge（验证失败）

---

## 3. 命名返回值 — 简化错误处理代码

命名返回值让错误处理代码更简洁，可以用裸 `return`：

```go
package main

import (
    "errors"
    "fmt"
)

func safeDivide(a, b float64) (result float64, err error) {
    if b == 0 {
        err = errors.New("division by zero")
        return // 裸 return：自动返回 result=0, err="division by zero"
    }
    result = a / b
    return // 裸 return：自动返回 result=a/b, err=nil
}

func main() {
    // 正常调用
    result, err := safeDivide(15, 3)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    } else {
        fmt.Printf("15 / 3 = %.2f\n", result)
    }

    // 错误调用
    result, err = safeDivide(10, 0)
    if err != nil {
        fmt.Printf("Safe divide error: %v\n", err)
    }
}
```

执行结果：

```
15 / 3 = 5.00
Safe divide error: division by zero
```

**要点**：
- `(result float64, err error)` — 命名返回值，result 和 err 在函数内是局部变量
- 错误分支：`err = errors.New(...)` + `return` — result 自动为零值 0.0
- 正常分支：`result = a / b` + `return` — err 自动为零值 nil
- 对比非命名版本：
  ```go
  // 非命名版本需要显式写返回值
  func safeDivide(a, b float64) (float64, error) {
      if b == 0 { return 0, errors.New("division by zero") }
      return a / b, nil
  }
  ```
- 命名返回值在错误处理中的好处：只需 `err = ...; return`，不必记住每个零值
- 命名返回值还允许 defer 修改返回值（见 defer 知识点和 panic/recover 中的 `result = 0`）

---

## 4. 错误类型检查 — 类型断言获取具体错误信息

不同函数返回不同类型的 error，可以用类型断言获取更详细的错误信息：

```go
package main

import (
    "fmt"
    "strconv"
)

func handleStringConversion(s string) {
    num, err := strconv.Atoi(s)
    if err != nil {
        // 类型断言：检查是否是 *strconv.NumError
        if numErr, ok := err.(*strconv.NumError); ok {
            fmt.Printf("Number parsing error: %v\n", numErr)
            // numErr 包含更详细的信息：
            // numErr.Func — 函数名（"Atoi")
            // numErr.Num — 输入字符串（"abc")
            // numErr.Err — 底层错误（strconv.ErrSyntax）
        } else {
            fmt.Printf("Other error: %v\n", err)
        }
        return
    }
    fmt.Printf("Converted number: %d\n", num)
}

func main() {
    testStrings := []string{"123", "abc", "456", "12.34"}
    for _, s := range testStrings {
        fmt.Printf("Converting '%s': ", s)
        handleStringConversion(s)
    }
}
```

执行结果：

```
Converting '123': Converted number: 123
Converting 'abc': Number parsing error: strconv.Atoi: parsing "abc": invalid syntax
Converting '456': Converted number: 456
Converting '12.34': Number parsing error: strconv.Atoi: parsing "12.34": invalid syntax
```

**要点**：
- `err.(*strconv.NumError)` — 类型断言，检查 error 是否是 `*strconv.NumError` 类型
- `strconv.Atoi` 返回的错误类型是 `*strconv.NumError`，包含三个字段：
  - `Func` — 函数名（"Atoi")
  - `Num` — 导致错误的输入字符串（"abc"）
  - `Err` — 底层错误原因（strconv.ErrSyntax）
- `ok` 为 true：断言成功，可以访问 NumError 的字段获取详细信息
- `ok` 为 false：不是该类型错误，走 default 分支
- 何时需要类型检查：
  - 需要根据错误类型做不同处理（如网络超时重试、权限不足跳转登录）
  - 需要获取错误的结构化信息（如 NumError 的输入字符串）
- Go 1.13+ 推荐用 `errors.As` 替代类型断言（更安全，支持错误链）：
  ```go
  var numErr *strconv.NumError
  if errors.As(err, &numErr) { // 遍历错误链查找匹配类型
      fmt.Printf("Number parsing error: %v\n", numErr)
  }
  ```

---

## 知识点总结

| 知识点 | 关键概念 |
|---|---|
| error 接口 | `Error() string` 方法，Go 用返回值而非异常处理错误 |
| errors.New | 创建简单错误，消息是字符串 |
| nil 表示成功 | err == nil 无错误，err != nil 有错误，必须检查 |
| fmt.Errorf + %w | 包装底层错误，保留原始错误引用，可用 errors.Unwrap 解包 |
| fmt.Errorf + %v | 格式化错误消息但不保留底层错误引用 |
| 命名返回值 | `(result, err)` + 裸 return，简化错误处理代码 |
| 错误类型断言 | `err.(*strconv.NumError)` 获取具体错误结构信息 |
| errors.As | Go 1.13+ 推荐，替代类型断言，支持错误链遍历 |
