# 10.3 Go 错误包装与解包 (Error Wrapping & Unwrapping)

> Go 1.13+ 引入了错误包装机制，允许在错误传递过程中层层附加上下文信息，同时保留对原始错误的追踪能力。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | 哨兵错误 (Sentinel Errors) | `errors.New()` 创建预定义错误值 |
| 2 | 错误包装 (Error Wrapping) | `fmt.Errorf("...: %w", err)` |
| 3 | 自定义错误类型与 `Unwrap` | 实现 `Error()` + `Unwrap()` 方法 |
| 4 | `errors.Is` — 沿链判断错误值 | 自动遍历 Unwrap 链比较 |
| 5 | `errors.As` — 沿链提取错误类型 | 自动遍历 Unwrap 链类型断言 |
| 6 | `errors.Unwrap` — 手动逐层解包 | 获取下一层错误 |
| 7 | 多层错误包装实战 | 底层→中层→高层层层包装 |
| 8 | 多错误合并 (Multi-Error) | `errors.Join` (Go 1.20+) / 自定义实现 |
| 9 | `%w` vs `%v` 的关键区别 | 是否保留错误链 |

---

## 1. 哨兵错误 (Sentinel Errors)

哨兵错误是预定义的、包级别的错误值，用于表示特定的、可判别的错误条件。

```go
var (
    ErrConnectionFailed = errors.New("connection failed")
    ErrTimeout          = errors.New("operation timeout")
    ErrUnauthorized     = errors.New("unauthorized access")
)
```

**要点**：用 `errors.New()` 创建，作为"哨兵"供下游用 `errors.Is()` 判断。

---

## 2. 错误包装 (Error Wrapping)

使用 `fmt.Errorf` 配合 `%w` 动词，在保留原始错误的同时添加上下文信息。

```go
func connectToDatabase() error {
    return ErrConnectionFailed
}

func executeQuery(query string) error {
    if query == "" {
        return errors.New("empty query")
    }
    if query == "SELECT * FROM timeout_table" {
        return ErrTimeout
    }

    err := connectToDatabase()
    if err != nil {
        // 用 %w 包装，保留原始错误的关联
        return fmt.Errorf("failed to execute query '%s': %w", query, err)
    }

    return nil
}
```

**执行结果**：

```
=== Basic Error Wrapping ===
Executing query: 'SELECT * FROM users'
Error: failed to execute query 'SELECT * FROM users': connection failed
Analyzing error: failed to execute query 'SELECT * FROM users': connection failed
  -> Root cause: Connection failed
  -> Error chain:
    Level 0: failed to execute query 'SELECT * FROM users': connection failed (type: *fmt.wrapError)
    Level 1: connection failed (type: *errors.errorString)

Executing query: ''
Error: empty query
Analyzing error: empty query
  -> Error chain:
    Level 0: empty query (type: *errors.errorString)

Executing query: 'SELECT * FROM timeout_table'
Error: operation timeout
Analyzing error: operation timeout
  -> Root cause: Timeout occurred
  -> Error chain:
    Level 0: operation timeout (type: *errors.errorString)
```

**要点**：
- `%w` 让 `fmt.Errorf` 返回的 `*fmt.wrapError` 自动实现 `Unwrap()` 方法
- 包装后的错误信息 = 自定义上下文 + 原始错误信息
- 被包装的原始错误可通过 `errors.Is`、`errors.As`、`errors.Unwrap` 追溯

---

## 3. 自定义错误类型与 Unwrap 接口

自定义错误类型只需实现 `Error() string` 方法即可满足 `error` 接口。若要支持错误链遍历，还需实现 `Unwrap() error` 方法。

```go
type DatabaseError struct {
    Query string
    Err   error
}

func (e DatabaseError) Error() string {
    return fmt.Sprintf("database error executing query '%s': %v", e.Query, e.Err)
}

func (e DatabaseError) Unwrap() error {
    return e.Err
}

type ServiceError struct {
    Service string
    Err     error
}

func (e ServiceError) Error() string {
    return fmt.Sprintf("service '%s' error: %v", e.Service, e.Err)
}

func (e ServiceError) Unwrap() error {
    return e.Err
}
```

**要点**：
- `Unwrap()` 返回的是内部持有的 `Err` 字段，即链中的下一层错误
- `errors.Is`、`errors.As` 内部会反复调用 `Unwrap()` 来遍历整条错误链
- 如果不实现 `Unwrap()`，自定义错误类型就无法被 `errors.Is`/`errors.As` 穿透

---

## 4. errors.Is — 沿链判断错误值

`errors.Is(err, target)` 会沿 Unwrap 链逐层比较，判断链中是否包含与 `target` 相同的错误值。

```go
func analyzeError(err error) {
    // 沿链检查是否包含特定哨兵错误
    if errors.Is(err, ErrConnectionFailed) {
        fmt.Println("  -> Root cause: Connection failed")
    }
    if errors.Is(err, ErrTimeout) {
        fmt.Println("  -> Root cause: Timeout occurred")
    }
    if errors.Is(err, ErrUnauthorized) {
        fmt.Println("  -> Root cause: Unauthorized access")
    }
    // ...
}
```

**执行结果**（节选）：

```
Analyzing error: failed to execute query 'SELECT * FROM users': connection failed
  -> Root cause: Connection failed
```

**要点**：
- `errors.Is` 使用 `==` 比较，适用于哨兵错误
- 它会自动沿 Unwrap 链逐层查找，无需手动解包
- 替代了旧式的 `err == ErrConnectionFailed` 直接比较（直接比较无法穿透包装层）

---

## 5. errors.As — 沿链提取错误类型

`errors.As(err, &target)` 会沿 Unwrap 链逐层做类型断言，将链中第一个匹配类型的错误赋值给 `target`。

```go
func analyzeError(err error) {
    var dbErr DatabaseError
    if errors.As(err, &dbErr) {
        fmt.Printf("  -> Database error found: query='%s'\n", dbErr.Query)
    }

    var serviceErr ServiceError
    if errors.As(err, &serviceErr) {
        fmt.Printf("  -> Service error found: service='%s'\n", serviceErr.Service)
    }
}
```

**执行结果**（节选）：

```
Analyzing error: service 'UserService' error: authentication failed for user 'alice': ...
  -> Root cause: Connection failed
  -> Database error found: query='SELECT * FROM users WHERE id = 'alice''
  -> Service error found: service='UserService'
```

**要点**：
- 第二个参数必须是指针（`&dbErr`），`errors.As` 会将匹配到的值写入
- 替代了旧式的类型断言 `err.(DatabaseError)`（类型断言只能检查最外层）
- 通过 `errors.As` 可以从深层包装中提取中间层错误并读取其字段

---

## 6. errors.Unwrap — 手动逐层解包

`errors.Unwrap(err)` 返回 `err` 的下一层错误（调用其 `Unwrap()` 方法）。

```go
func analyzeError(err error) {
    fmt.Println("  -> Error chain:")
    currentErr := err
    level := 0
    for currentErr != nil {
        fmt.Printf("    Level %d: %v (type: %T)\n", level, currentErr, currentErr)
        currentErr = errors.Unwrap(currentErr)
        level++
        if level > 10 { // 防止无限循环
            break
        }
    }
}
```

**执行结果**（多层包装场景）：

```
  -> Error chain:
    Level 0: service 'UserService' error: ... (type: main.ServiceError)
    Level 1: authentication failed for user 'alice': ... (type: *fmt.wrapError)
    Level 2: database error executing query '...': ... (type: main.DatabaseError)
    Level 3: failed to execute query '...': connection failed (type: *fmt.wrapError)
    Level 4: connection failed (type: *errors.errorString)
```

**要点**：
- `errors.Unwrap` 每次只解一层，需要循环才能遍历整条链
- 当 `Unwrap()` 返回 `nil` 时，链结束
- 实际开发中，优先使用 `errors.Is` / `errors.As`，手动 Unwrap 一般只用于调试/日志

---

## 7. 多层错误包装实战

展示了从底层到高层如何层层包装错误，形成完整的错误链：

```
connectToDatabase()          → 返回 ErrConnectionFailed
    ↓
executeQuery(query)          → fmt.Errorf("failed to execute query '%s': %w", query, err)
    ↓
getUserByID(userID)          → DatabaseError{Query: query, Err: err}
    ↓
authenticateUser(user, pass) → fmt.Errorf("authentication failed for user '%s': %w", username, err)
    ↓
loginUser(user, pass)        → ServiceError{Service: "UserService", Err: err}
```

对应代码：

```go
func connectToDatabase() error {
    return ErrConnectionFailed
}

func executeQuery(query string) error {
    if query == "" {
        return errors.New("empty query")
    }
    if query == "SELECT * FROM timeout_table" {
        return ErrTimeout
    }
    err := connectToDatabase()
    if err != nil {
        return fmt.Errorf("failed to execute query '%s': %w", query, err)
    }
    return nil
}

func getUserByID(userID string) error {
    if userID == "" {
        return errors.New("user ID cannot be empty")
    }
    query := fmt.Sprintf("SELECT * FROM users WHERE id = '%s'", userID)
    err := executeQuery(query)
    if err != nil {
        return DatabaseError{Query: query, Err: err}
    }
    return nil
}

func authenticateUser(username, password string) error {
    if username == "" || password == "" {
        return ErrUnauthorized
    }
    err := getUserByID(username)
    if err != nil {
        return fmt.Errorf("authentication failed for user '%s': %w", username, err)
    }
    return nil
}

func loginUser(username, password string) error {
    err := authenticateUser(username, password)
    if err != nil {
        return ServiceError{Service: "UserService", Err: err}
    }
    return nil
}
```

**执行结果**：

```
=== Multi-Level Error Wrapping ===
Attempting login: username='alice', password='secret123'
Analyzing error: service 'UserService' error: authentication failed for user 'alice': database error executing query 'SELECT * FROM users WHERE id = 'alice'': failed to execute query 'SELECT * FROM users WHERE id = 'alice'': connection failed
  -> Root cause: Connection failed
  -> Database error found: query='SELECT * FROM users WHERE id = 'alice''
  -> Service error found: service='UserService'
  -> Error chain:
    Level 0: service 'UserService' error: ... (type: main.ServiceError)
    Level 1: authentication failed for user 'alice': ... (type: *fmt.wrapError)
    Level 2: database error executing query '...': ... (type: main.DatabaseError)
    Level 3: failed to execute query '...': connection failed (type: *fmt.wrapError)
    Level 4: connection failed (type: *errors.errorString)

Attempting login: username='', password='password'
Analyzing error: service 'UserService' error: unauthorized access
  -> Root cause: Unauthorized access
  -> Service error found: service='UserService'
  -> Error chain:
    Level 0: service 'UserService' error: unauthorized access (type: main.ServiceError)
    Level 1: unauthorized access (type: *errors.errorString)

Attempting login: username='bob', password=''
Analyzing error: service 'UserService' error: unauthorized access
  -> Root cause: Unauthorized access
  -> Service error found: service='UserService'
  -> Error chain:
    Level 0: service 'UserService' error: unauthorized access (type: main.ServiceError)
    Level 1: unauthorized access (type: *errors.errorString)
```

**要点**：
- 每一层只添加自己这一层的上下文，不需要了解下层的细节
- 最终的错误信息包含了从高层到底层的完整因果链
- `errors.Is` 能穿透任意深度的包装找到根因
- `errors.As` 能从链中任意位置提取特定类型的错误

---

## 8. 多错误合并 (Multi-Error)

当一个操作可能产生多个独立的错误（如表单验证），需要将它们合并为一个错误返回。

### 自定义 MultiError 类型

```go
type MultiError struct {
    Errors []error
}

func (e MultiError) Error() string {
    if len(e.Errors) == 0 {
        return "no errors"
    }
    if len(e.Errors) == 1 {
        return e.Errors[0].Error()
    }
    result := fmt.Sprintf("multiple errors (%d):", len(e.Errors))
    for i, err := range e.Errors {
        result += fmt.Sprintf("\n  %d: %v", i+1, err)
    }
    return result
}

func createMultiError(errs []error) error {
    if len(errs) == 0 {
        return nil
    }
    return MultiError{Errors: errs}
}
```

### 使用示例

```go
func validateUserInput(username, email, ageStr string) error {
    var errs []error

    if username == "" {
        errs = append(errs, errors.New("username is required"))
    }
    if len(username) < 3 {
        errs = append(errs, errors.New("username must be at least 3 characters"))
    }
    if email == "" {
        errs = append(errs, errors.New("email is required"))
    }
    if !contains(email, "@") {
        errs = append(errs, errors.New("email must contain @ symbol"))
    }
    if ageStr == "" {
        errs = append(errs, errors.New("age is required"))
    } else {
        if age, err := strconv.Atoi(ageStr); err != nil {
            errs = append(errs, fmt.Errorf("age must be a number: %w", err))
        } else if age < 0 {
            errs = append(errs, errors.New("age cannot be negative"))
        }
    }

    if len(errs) > 0 {
        // Go 1.20+ 可直接使用: return errors.Join(errs...)
        return createMultiError(errs)
    }
    return nil
}
```

**执行结果**：

```
=== Multiple Error Validation ===
Validating input 1: username='alice', email='alice@example.com', age='25'
All input is valid!

Validating input 2: username='', email='', age=''
Validation errors:
multiple errors (5):
  1: username is required
  2: username must be at least 3 characters
  3: email is required
  4: email must contain @ symbol
  5: age is required
Found 5 individual errors:
  1: username is required
  2: username must be at least 3 characters
  3: email is required
  4: email must contain @ symbol
  5: age is required

Validating input 3: username='ab', email='invalid-email', age='-5'
Validation errors:
multiple errors (3):
  1: username must be at least 3 characters
  2: email must contain @ symbol
  3: age cannot be negative
Found 3 individual errors:
  1: username must be at least 3 characters
  2: email must contain @ symbol
  3: age cannot be negative

Validating input 4: username='validuser', email='user@domain.com', age='not-a-number'
Validation errors:
age must be a number: strconv.Atoi: parsing "not-a-number": invalid syntax
Found 1 individual errors:
  1: age must be a number: strconv.Atoi: parsing "not-a-number": invalid syntax
```

**要点**：
- Go 1.20+ 提供了 `errors.Join(errs...)`，返回的错误自动实现 `Unwrap()` 返回每个子错误
- Go 1.20 之前需要自定义 `MultiError` 类型
- 验证场景中，不要遇到第一个错误就返回，而是收集所有错误后一次性返回

---

## 9. %w vs %v 的关键区别

这是错误包装中最容易忽视但最重要的区别：

```go
originalError := errors.New("file not found")

// 用 %v — 只是格式化输出，不建立错误链
withoutWrap := fmt.Errorf("failed to read config: %v", originalError)

// 用 %w — 包装原始错误，建立错误链
withWrap := fmt.Errorf("failed to read config: %w", originalError)
```

**执行结果**：

```
=== Error Comparison ===
Without wrapping:
  Error: failed to read config: file not found
  Is original error? false

With wrapping:
  Error: failed to read config: file not found
  Is original error? true
  Unwrapped: file not found
```

**要点**：
- `%v` 和 `%w` 在字符串输出上看起来完全一样
- 但 `%v` 不实现 `Unwrap()`，`errors.Is` / `errors.As` / `errors.Unwrap` 都无法穿透
- `%w` 让 `fmt.Errorf` 返回的 `*fmt.wrapError` 自动实现 `Unwrap()`，保留错误链
- **结论：当需要保留错误链时，永远用 `%w` 而非 `%v`**

---

## 完整可运行代码

```go
// error_wrapping.go
// Learn error wrapping and unwrapping patterns in Go 1.13+

package main

import (
	"errors"
	"fmt"
	"strconv"
)

// Custom error types for wrapping examples
type DatabaseError struct {
	Query string
	Err   error
}

func (e DatabaseError) Error() string {
	return fmt.Sprintf("database error executing query '%s': %v", e.Query, e.Err)
}

func (e DatabaseError) Unwrap() error {
	return e.Err
}

type ServiceError struct {
	Service string
	Err     error
}

func (e ServiceError) Error() string {
	return fmt.Sprintf("service '%s' error: %v", e.Service, e.Err)
}

func (e ServiceError) Unwrap() error {
	return e.Err
}

// Sentinel errors for demonstration
var (
	ErrConnectionFailed = errors.New("connection failed")
	ErrTimeout          = errors.New("operation timeout")
	ErrUnauthorized     = errors.New("unauthorized access")
)

// Low-level functions that return basic errors
func connectToDatabase() error {
	return ErrConnectionFailed
}

func executeQuery(query string) error {
	if query == "" {
		return errors.New("empty query")
	}
	if query == "SELECT * FROM timeout_table" {
		return ErrTimeout
	}

	err := connectToDatabase()
	if err != nil {
		return fmt.Errorf("failed to execute query '%s': %w", query, err)
	}

	return nil
}

// Mid-level functions that add more context
func getUserByID(userID string) error {
	if userID == "" {
		return errors.New("user ID cannot be empty")
	}

	query := fmt.Sprintf("SELECT * FROM users WHERE id = '%s'", userID)
	err := executeQuery(query)
	if err != nil {
		return DatabaseError{
			Query: query,
			Err:   err,
		}
	}

	return nil
}

func authenticateUser(username, password string) error {
	if username == "" || password == "" {
		return ErrUnauthorized
	}

	err := getUserByID(username)
	if err != nil {
		return fmt.Errorf("authentication failed for user '%s': %w", username, err)
	}

	return nil
}

// High-level service functions
func loginUser(username, password string) error {
	err := authenticateUser(username, password)
	if err != nil {
		return ServiceError{
			Service: "UserService",
			Err:     err,
		}
	}

	return nil
}

// Functions to demonstrate error unwrapping
func analyzeError(err error) {
	fmt.Printf("Analyzing error: %v\n", err)

	if errors.Is(err, ErrConnectionFailed) {
		fmt.Println("  -> Root cause: Connection failed")
	}
	if errors.Is(err, ErrTimeout) {
		fmt.Println("  -> Root cause: Timeout occurred")
	}
	if errors.Is(err, ErrUnauthorized) {
		fmt.Println("  -> Root cause: Unauthorized access")
	}

	var dbErr DatabaseError
	if errors.As(err, &dbErr) {
		fmt.Printf("  -> Database error found: query='%s'\n", dbErr.Query)
	}

	var serviceErr ServiceError
	if errors.As(err, &serviceErr) {
		fmt.Printf("  -> Service error found: service='%s'\n", serviceErr.Service)
	}

	fmt.Println("  -> Error chain:")
	currentErr := err
	level := 0
	for currentErr != nil {
		fmt.Printf("    Level %d: %v (type: %T)\n", level, currentErr, currentErr)
		currentErr = errors.Unwrap(currentErr)
		level++
		if level > 10 {
			break
		}
	}
}

// Function that demonstrates error joining (Go 1.20+)
func validateUserInput(username, email, ageStr string) error {
	var errs []error

	if username == "" {
		errs = append(errs, errors.New("username is required"))
	}
	if len(username) < 3 {
		errs = append(errs, errors.New("username must be at least 3 characters"))
	}

	if email == "" {
		errs = append(errs, errors.New("email is required"))
	}
	if !contains(email, "@") {
		errs = append(errs, errors.New("email must contain @ symbol"))
	}

	if ageStr == "" {
		errs = append(errs, errors.New("age is required"))
	} else {
		if age, err := strconv.Atoi(ageStr); err != nil {
			errs = append(errs, fmt.Errorf("age must be a number: %w", err))
		} else if age < 0 {
			errs = append(errs, errors.New("age cannot be negative"))
		}
	}

	if len(errs) > 0 {
		return createMultiError(errs)
	}

	return nil
}

// Custom multi-error type for pre-Go 1.20
type MultiError struct {
	Errors []error
}

func (e MultiError) Error() string {
	if len(e.Errors) == 0 {
		return "no errors"
	}
	if len(e.Errors) == 1 {
		return e.Errors[0].Error()
	}

	result := fmt.Sprintf("multiple errors (%d):", len(e.Errors))
	for i, err := range e.Errors {
		result += fmt.Sprintf("\n  %d: %v", i+1, err)
	}
	return result
}

func createMultiError(errs []error) error {
	if len(errs) == 0 {
		return nil
	}
	return MultiError{Errors: errs}
}

// Helper function
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println("=== Basic Error Wrapping ===")

	queries := []string{"SELECT * FROM users", "", "SELECT * FROM timeout_table"}

	for _, query := range queries {
		fmt.Printf("Executing query: '%s'\n", query)
		err := executeQuery(query)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			analyzeError(err)
		} else {
			fmt.Println("Query executed successfully")
		}
		fmt.Println()
	}

	fmt.Println("=== Multi-Level Error Wrapping ===")

	testUsers := []struct {
		username, password string
	}{
		{"alice", "secret123"},
		{"", "password"},
		{"bob", ""},
		{"timeout_user", "pass"},
	}

	for _, user := range testUsers {
		fmt.Printf("Attempting login: username='%s', password='%s'\n", user.username, user.password)
		err := loginUser(user.username, user.password)
		if err != nil {
			analyzeError(err)
		} else {
			fmt.Println("Login successful!")
		}
		fmt.Println()
	}

	fmt.Println("=== Error Chain Analysis ===")

	originalErr := errors.New("original failure")
	level1 := fmt.Errorf("level 1 wrapper: %w", originalErr)
	level2 := fmt.Errorf("level 2 wrapper: %w", level1)
	level3 := fmt.Errorf("level 3 wrapper: %w", level2)

	fmt.Println("Deep error chain analysis:")
	analyzeError(level3)

	fmt.Println("\n=== Multiple Error Validation ===")

	testInputs := []struct {
		username, email, age string
	}{
		{"alice", "alice@example.com", "25"},
		{"", "", ""},
		{"ab", "invalid-email", "-5"},
		{"validuser", "user@domain.com", "not-a-number"},
	}

	for i, input := range testInputs {
		fmt.Printf("Validating input %d: username='%s', email='%s', age='%s'\n",
			i+1, input.username, input.email, input.age)

		err := validateUserInput(input.username, input.email, input.age)
		if err != nil {
			fmt.Printf("Validation errors:\n%v\n", err)

			if multiErr, ok := err.(MultiError); ok {
				fmt.Printf("Found %d individual errors:\n", len(multiErr.Errors))
				for j, individualErr := range multiErr.Errors {
					fmt.Printf("  %d: %v\n", j+1, individualErr)
				}
			}
		} else {
			fmt.Println("All input is valid!")
		}
		fmt.Println()
	}

	fmt.Println("=== Error Comparison ===")

	originalError := errors.New("file not found")

	withoutWrap := fmt.Errorf("failed to read config: %v", originalError)
	withWrap := fmt.Errorf("failed to read config: %w", originalError)

	fmt.Println("Without wrapping:")
	fmt.Printf("  Error: %v\n", withoutWrap)
	fmt.Printf("  Is original error? %t\n", errors.Is(withoutWrap, originalError))

	fmt.Println("\nWith wrapping:")
	fmt.Printf("  Error: %v\n", withWrap)
	fmt.Printf("  Is original error? %t\n", errors.Is(withWrap, originalError))
	fmt.Printf("  Unwrapped: %v\n", errors.Unwrap(withWrap))
}
```

运行方式：

```bash
go run error_wrapping.go
```
