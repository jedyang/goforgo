---
theme: default
themeName: "默认主题"
title: "1002_error_custom_study_notes"
---

# 10.2 Go 自定义错误类型学习笔记

## 1. 自定义错误类型 — 实现 error 接口

任何类型只要实现 `Error() string` 方法，就满足了 `error` 接口，可以作为错误返回：

```go
package main

import (
    "errors"
    "fmt"
    "time"
)

// 自定义错误类型：包含结构化的错误信息
type ValidationError struct {
    Field   string      // 出错的字段名
    Value   interface{} // 出错的值
    Message string      // 错误描述
}

// 实现 error 接口
func (e ValidationError) Error() string {
    return fmt.Sprintf("validation error: %s (value: %v) - %s", e.Field, e.Value, e.Message)
}

// 使用自定义错误类型
func validateAge(age int) error {
    if age < 0 {
        return ValidationError{
            Field:   "age",
            Value:   age,
            Message: "age cannot be negative",
        }
    }
    if age > 150 {
        return ValidationError{
            Field:   "age",
            Value:   age,
            Message: "age cannot exceed 150",
        }
    }
    return nil
}

func validateEmail(email string) error {
    if email == "" {
        return ValidationError{
            Field:   "email",
            Value:   email,
            Message: "email is required",
        }
    }
    if !contains(email, "@") {
        return ValidationError{
            Field:   "email",
            Value:   email,
            Message: "email must contain @ symbol",
        }
    }
    return nil
}

func contains(s, substr string) bool {
    for i := 0; i <= len(s)-len(substr); i++ {
        if s[i:i+len(substr)] == substr {
            return true
        }
    }
    return false
}

func main() {
    // 测试年龄验证
    testAges := []int{25, -5, 200, 0}
    for _, age := range testAges {
        err := validateAge(age)
        if err != nil {
            fmt.Printf("Age validation error: %v\n", err)
            // 类型断言获取结构化字段
            if valErr, ok := err.(ValidationError); ok {
                fmt.Printf("  Field: %s, Value: %v\n", valErr.Field, valErr.Value)
            }
        } else {
            fmt.Printf("Age %d is valid\n", age)
        }
    }

    // 测试邮箱验证
    fmt.Println("\n=== Email Validation ===")
    testEmails := []string{"user@example.com", "", "invalid-email", "test@domain.org"}
    for _, email := range testEmails {
        err := validateEmail(email)
        if err != nil {
            fmt.Printf("Email validation error: %v\n", err)
        } else {
            fmt.Printf("Email '%s' is valid\n", email)
        }
    }
}
```

执行结果：

```
Age 25 is valid
Age validation error: validation error: age (value: -5) - age cannot be negative
  Field: age, Value: -5
Age validation error: validation error: age (value: 200) - age cannot exceed 150
  Field: age, Value: 200
Age 0 is valid

Email 'user@example.com' is valid
Email validation error: validation error: email (value: ) - email is required
Email validation error: validation error: email (value: invalid-email) - email must contain @ symbol
Email 'test@domain.org' is valid
```

**要点**：
- 自定义错误类型的步骤：
  1. 定义 struct，包含需要的字段（Field、Value、Message）
  2. 实现 `Error() string` 方法 — 满足 `error` 接口
  3. 在函数中返回该类型的实例：`return ValidationError{Field: "age", ...}`
- `Error()` 方法决定了 `%v` 格式化输出什么内容
- 类型断言 `err.(ValidationError)` — 获取结构化字段信息：
  - `valErr.Field` → "age"
  - `valErr.Value` → -5
  - 这比 `errors.New("age cannot be negative")` 信息量大得多
- 对比 `errors.New`：只有消息字符串；自定义错误类型可以携带任意结构化数据

---

## 2. 带包装的自定义错误 — Unwrap 方法

自定义错误可以包装底层错误，实现 `Unwrap() error` 方法：

```go
package main

import (
    "errors"
    "fmt"
    "time"
)

type NetworkError struct {
    Operation string    // 操作类型（GET/POST 等）
    URL       string    // 请求的 URL
    Timestamp time.Time // 发生时间
    Err       error     // 底层错误（被包装的错误）
}

func (e NetworkError) Error() string {
    return fmt.Sprintf("network error at %s: %s operation failed for URL '%s': %v",
        e.Timestamp.Format("15:04:05"), e.Operation, e.URL, e.Err)
}

// 实现 Unwrap 方法，让 errors.Is/As 可以遍历错误链
func (e NetworkError) Unwrap() error {
    return e.Err
}

func fetchUserData(url string) error {
    if url == "" {
        return NetworkError{
            Operation: "GET",
            URL:       url,
            Timestamp: time.Now(),
            Err:       errors.New("empty URL provided"),
        }
    }
    if url == "timeout.com" {
        return NetworkError{
            Operation: "GET",
            URL:       url,
            Timestamp: time.Now(),
            Err:       errors.New("connection timeout"),
        }
    }
    return nil
}

func main() {
    testURLs := []string{"https://api.example.com", "", "timeout.com", "https://valid.com"}
    for _, url := range testURLs {
        err := fetchUserData(url)
        if err != nil {
            fmt.Printf("Network error: %v\n", err)

            // 类型断言获取 NetworkError 的字段
            if netErr, ok := err.(NetworkError); ok {
                fmt.Printf("  Operation: %s, URL: %s, Time: %s\n",
                    netErr.Operation, netErr.URL, netErr.Timestamp.Format("15:04:05"))

                // 通过 Unwrap 获取底层错误
                if wrappedErr := netErr.Unwrap(); wrappedErr != nil {
                    fmt.Printf("  Wrapped error: %v\n", wrappedErr)
                }
            }
        } else {
            fmt.Printf("Successfully fetched data from %s\n", url)
        }
    }
}
```

执行结果：

```
Successfully fetched data from https://api.example.com
Network error: network error at 09:29:25: GET operation failed for URL '': empty URL provided
  Operation: GET, URL: , Time: 09:29:25
  Wrapped error: empty URL provided
Network error: network error at 09:29:25: GET operation failed for URL 'timeout.com': connection timeout
  Operation: GET: timeout.com, Time: 09:29:25
  Wrapped error: connection timeout
Successfully fetched data from https://valid.com
```

**要点**：
- `NetworkError` 包装了底层错误 `Err error` — 记录了操作上下文 + 原始错误
- `Error()` 方法输出完整信息：时间 + 操作 + URL + 底层错误消息
- `Unwrap() error` 方法返回被包装的底层错误：
  - 实现 Unwrap 后，`errors.Is()` 和 `errors.As()` 可以遍历错误链
  - `netErr.Unwrap()` → `errors.New("empty URL provided")` — 底层错误
- 错误链：`NetworkError` → `errors.New("empty URL provided")`
  - 上层：网络操作上下文（操作类型、URL、时间）
  - 底层：具体失败原因（空URL、连接超时）
- 对比 `fmt.Errorf("...: %w", err)`：
  - `fmt.Errorf + %w` — 轻量包装，只有消息 + 底层错误
  - 自定义错误 + Unwrap — 可以携带任意结构化字段（Operation、URL、Timestamp）

---

## 3. 哨兵错误（Sentinel Errors）— 预定义错误变量

哨兵错误是包级别的预定义错误变量，用于特定错误值的比较：

```go
package main

import (
    "errors"
    "fmt"
)

// 哨兵错误：包级变量，用 errors.New 创建
var (
    ErrInsufficientFunds = errors.New("insufficient funds")
    ErrAccountNotFound   = errors.New("account not found")
    ErrInvalidAmount     = errors.New("invalid amount")
)

func withdraw(accountID string, amount float64) error {
    balance := 100.0 // 模拟余额

    if accountID == "" {
        return ErrAccountNotFound     // 返回哨兵错误
    }
    if amount <= 0 {
        return ErrInvalidAmount       // 返回哨兵错误
    }
    if amount > balance {
        return ErrInsufficientFunds   // 返回哨兵错误
    }
    if amount > 1000 {
        // 大额提现返回自定义错误类型
        return AccountError{
            AccountID: accountID,
            Balance:   balance,
            Operation: "withdraw",
            Code:      500,
        }
    }
    return nil
}

func main() {
    testOperations := []struct {
        accountID string
        amount    float64
    }{
        {"ACC123", 50.0},
        {"", 25.0},
        {"ACC456", -10.0},
        {"ACC789", 150.0},
        {"ACC999", 2000.0},
    }

    for _, op := range testOperations {
        err := withdraw(op.accountID, op.amount)
        if err != nil {
            fmt.Printf("Withdraw error: %v\n", err)

            // switch 精确匹配哨兵错误
            switch err {
            case ErrAccountNotFound:
                fmt.Println("  -> Please check the account ID")
            case ErrInvalidAmount:
                fmt.Println("  -> Amount must be positive")
            case ErrInsufficientFunds:
                fmt.Println("  -> Please add funds to your account")
            default:
                if accErr, ok := err.(AccountError); ok {
                    fmt.Printf("  -> User message: %s\n", accErr.UserMessage())
                    fmt.Printf("  -> Critical: %t\n", accErr.IsCritical())
                }
            }
        } else {
            fmt.Printf("Successfully withdrew %.2f from %s\n", op.amount, op.accountID)
        }
    }
}
```

执行结果：

```
Successfully withdrew 50.00 from ACC123
Withdraw error: account not found
  -> Please check the account ID
Withdraw error: invalid amount
  -> Amount must be positive
Withdraw error: insufficient funds
  -> Please add funds to your account
Withdraw error: insufficient funds
  -> Please add funds to your account
```

**要点**：
- 哨兵错误 = 包级 `var` + `errors.New()` — 预定义的特定错误值
- 命名约定：`Err` 前缀 + 驼峰命名（`ErrInsufficientFunds`、`ErrAccountNotFound`）
- `switch err` — 精确匹配哨兵错误的**指针/引用**，不是字符串比较
- 哨兵错误 vs 自定义错误类型：
  - 哨兵错误：用于**固定几种错误场景**，只需判断"是哪种错误"，不需要额外数据
  - 自定义错误类型：用于**需要携带上下文信息**的错误（如 AccountError 携带 AccountID、Balance）
- 组合使用：withdraw 函数同时返回哨兵错误和自定义错误类型，default 分支处理自定义类型
- 注意：150.0 > 100.0（余额），所以也返回 ErrInsufficientFunds，而不是成功

---

## 4. 自定义错误类型添加额外方法

自定义错误类型可以添加 `IsCritical()`、`UserMessage()` 等方法，提供更丰富的错误处理能力：

```go
package main

import "fmt"

type AccountError struct {
    AccountID string
    Balance   float64
    Operation string
    Code      int
}

func (e AccountError) Error() string {
    return fmt.Sprintf("account error [%d]: %s failed for account %s (balance: %.2f)",
        e.Code, e.Operation, e.AccountID, e.Balance)
}

// 额外方法：判断错误严重程度
func (e AccountError) IsCritical() bool {
    return e.Code >= 500 // 500+ 是严重错误
}

// 额外方法：用户友好的错误消息
func (e AccountError) UserMessage() string {
    switch e.Code {
    case 404:
        return "Account not found"
    case 400:
        return "Invalid request"
    case 500:
        return "Internal server error"
    default:
        return "An error occurred"
    }
}
```

**要点**：
- `Error()` — 必须实现，满足 error 接口
- `IsCritical()` — 额外方法，根据 Code 判断是否严重（Code >= 500）
- `UserMessage()` — 额外方法，根据 Code 返回用户友好的消息
- 类型断言后可以调用这些方法：`accErr.IsCritical()`、`accErr.UserMessage()`
- 错误码约定（类似 HTTP 状态码）：
  - 400 — 客户端错误（请求无效）
  - 404 — 资源不存在
  - 500 — 服务器内部错误（严重）
- 这是自定义错误类型相比 `errors.New` 的核心优势：携带数据 + 提供行为方法

---

## 5. Type Switch 处理多种错误类型

用 type switch 统一处理不同类型的错误：

```go
package main

import (
    "errors"
    "fmt"
    "time"
)

type ValidationError struct {
    Field   string
    Value   interface{}
    Message string
}

func (e ValidationError) Error() string {
    return fmt.Sprintf("validation error: %s (value: %v) - %s", e.Field, e.Value, e.Message)
}

type NetworkError struct {
    Operation string
    URL       string
    Timestamp time.Time
    Err       error
}

func (e NetworkError) Error() string {
    return fmt.Sprintf("network error at %s: %s operation failed for URL '%s': %v",
        e.Timestamp.Format("15:04:05"), e.Operation, e.URL, e.Err)
}

func (e NetworkError) Unwrap() error { return e.Err }

type AccountError struct {
    AccountID string
    Balance   float64
    Operation string
    Code      int
}

func (e AccountError) Error() string {
    return fmt.Sprintf("account error [%d]: %s failed for account %s (balance: %.2f)",
        e.Code, e.Operation, e.AccountID, e.Balance)
}

func (e AccountError) IsCritical() bool { return e.Code >= 500 }

func (e AccountError) UserMessage() string {
    switch e.Code {
    case 404: return "Account not found"
    case 400: return "Invalid request"
    case 500: return "Internal server error"
    default:  return "An error occurred"
    }
}

var ErrInsufficientFunds = errors.New("insufficient funds")

func main() {
    // 创建不同类型的错误
    errors := []error{
        ValidationError{Field: "name", Value: "", Message: "name is required"},
        NetworkError{Operation: "GET", URL: "api.test.com", Timestamp: time.Now()},
        ErrInsufficientFunds,
        AccountError{AccountID: "TEST", Balance: 50.0, Operation: "transfer", Code: 400},
        fmt.Errorf("generic error"),
    }

    for i, err := range errors {
        fmt.Printf("Error %d: %v\n", i+1, err)

        // type switch 处理不同错误类型
        switch e := err.(type) {
        case ValidationError:
            fmt.Printf("  -> Validation error on field: %s\n", e.Field)
        case NetworkError:
            fmt.Printf("  -> Network error during: %s\n", e.Operation)
        case AccountError:
            fmt.Printf("  -> Account error (code %d): %s\n", e.Code, e.UserMessage())
        default:
            fmt.Printf("  -> Generic error type: %T\n", e)
        }
        fmt.Println()
    }
}
```

执行结果：

```
Error 1: validation error: name (value: ) - name is required
  -> Validation error on field: name

Error 2: network error at 09:29:25: GET operation failed for URL 'api.test.com': <nil>
  -> Network error during: GET

Error 3: insufficient funds
  -> Generic error type: *errors.errorString

Error 4: account error [400]: transfer failed for account TEST (balance: 50.00)
  -> Account error (code 400): Invalid request

Error 5: generic error
  -> Generic error type: *errors.errorString
```

**要点**：
- `switch e := err.(type)` — type switch 自动推断每个 case 中 e 的类型
- `case ValidationError:` — e 自动为 ValidationError 类型，可直接访问 `e.Field`
- `case AccountError:` — e 自动为 AccountError 类型，可调用 `e.UserMessage()`
- `default:` — 不匹配任何自定义类型，用 `%T` 输出实际类型名
- `ErrInsufficientFunds` 的实际类型是 `*errors.errorString` — `errors.New()` 的内部类型
- `fmt.Errorf("generic error")` 也是 `*errors.errorString` — 同样走 default 分支
- 顺序很重要：如果 `NetworkError.Err` 为 nil（Error 2），输出中会显示 `<nil>`

---

## 知识点总结

| 知识点 | 关键概念 |
|---|---|
| 自定义错误类型 | struct + `Error() string` 方法，携带结构化错误信息 |
| 类型断言 | `err.(ValidationError)` 获取自定义字段 |
| 错误包装 + Unwrap | `Err error` 字段 + `Unwrap() error` 方法，支持 errors.Is/As 遍历错误链 |
| 哨兵错误 | 包级 `var ErrXxx = errors.New(...)`，用于精确匹配特定错误 |
| 额外方法 | `IsCritical()`、`UserMessage()` 等自定义方法，错误类型不仅是数据还是行为 |
| Type Switch | `switch e := err.(type)` 统一处理多种错误类型 |
| errors.New 的内部类型 | `*errors.errorString`，不匹配自定义类型时走 default |
