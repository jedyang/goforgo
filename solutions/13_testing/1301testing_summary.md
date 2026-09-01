# 13. Go 测试 (Testing)

> Go 内置 `testing` 包，提供单元测试（`TestXxx`）、基准测试（`BenchmarkXxx`）、测试替身（Mock/Stub/Fake）等完整工具链。本节通过三个练习演示测试体系的核心用法。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | 单元测试函数签名 | `func TestXxx(t *testing.T)` |
| 2 | 失败报告 `t.Errorf` | 报告失败但**继续**当前函数其余断言 |
| 3 | 表驱动测试 | `[]struct{...}` 组织多组用例，`for _, tc := range` 循环 |
| 4 | 边界条件测试 | 空切片、0、负数、单元素、回文等 |
| 5 | 错误返回函数测试 | `(result, error)` 双返回值的覆盖 |
| 6 | 基准测试签名 | `func BenchmarkXxx(b *testing.B)` + `for i:=0; i<b.N; i++` |
| 7 | 计时器控制 | `b.ResetTimer()` / `b.StopTimer()` / `b.StartTimer()` |
| 8 | 内存分配报告 | `b.ReportAllocs()` 或 `-benchmem` 旗标 |
| 9 | 子基准 `b.Run` | 按输入规模分组对比性能 |
| 10 | 并行基准 `b.RunParallel` | 多 goroutine 并发压测 |
| 11 | 依赖注入 (DI) | 通过接口字段 + 构造函数注入依赖 |
| 12 | 测试替身三件套 | Mock / Stub / Fake 各司其职 |

---

## 1. 单元测试函数签名

测试函数必须以 `Test` 开头，参数为 `*testing.T`。

```go
func TestAdd(t *testing.T) {
	result := Add(2, 3)
	expected := 5
	if result != expected {
		t.Errorf("Add(2, 3) = %d; expected %d", result, expected)
	}
}
```

**执行结果**：

```
=== RUN   TestAdd
--- PASS: TestAdd (0.00s)
PASS
```

**要点**：
- 函数名必须 `Test` 开头，后跟大写字母开始的标识符（如 `TestAdd`、`TestHTTPHandler`）
- `go test` 自动扫描所有 `_test.go` 文件中的 `Test*` 函数
- `t *testing.T` 是测试上下文，提供 `Errorf`、`Fatal`、`Log`、`Skip` 等方法

---

## 2. 表驱动测试

Go 社区推荐风格：用匿名结构体切片组织多组输入/期望，循环断言。

```go
func TestMultiply(t *testing.T) {
	testCases := []struct {
		a, b     int
		expected int
	}{
		{2, 3, 6},
		{0, 5, 0},
		{-2, 3, -6},
		{4, -2, -8},
	}
	for _, tc := range testCases {
		result := Multiply(tc.a, tc.b)
		if result != tc.expected {
			t.Errorf("Multiply(%d, %d) = %d; expected %d",
				tc.a, tc.b, result, tc.expected)
		}
	}
}
```

**执行结果**：

```
=== RUN   TestMultiply
--- PASS: TestMultiply (0.00s)
```

**要点**：
- `[]struct{...}` 声明用例表，字段名即用例语义
- 失败信息中带上 `tc.a`、`tc.b`、`result`、`tc.expected` 四元组，便于定位
- 新增用例只需追加一行，无需改测试结构

---

## 3. 边界条件测试

边界值是 Bug 高发区，必须显式覆盖。

```go
func TestFactorial(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{0, 1},   // Edge case
		{1, 1},   // Edge case
		{3, 6},
		{5, 120},
	}
	for _, test := range tests {
		if result := Factorial(test.input); result != test.expected {
			t.Errorf("Factorial(%d) = %d; expected %d",
				test.input, result, test.expected)
		}
	}
}
```

**执行结果**：

```
=== RUN   TestFactorial
--- PASS: TestFactorial (0.00s)
```

**要点**：
- `Factorial(0) == 1` 是数学约定，也是函数实现里 `if n <= 0 { return 1 }` 的直接验证
- 边界典型清单：0、1、负数、空集合、单元素、最大值、回文/对称

---

## 4. 错误返回函数测试

返回 `(value, error)` 的函数要**同时**覆盖正常路径和错误路径。

```go
func TestFindMax(t *testing.T) {
	// 正常路径
	numbers := []int{3, 7, 2, 9, 1}
	max, err := FindMax(numbers)
	if err != nil {
		t.Errorf("FindMax(%v) returned unexpected error: %v", numbers, err)
	}
	if max != 9 {
		t.Errorf("FindMax(%v) = %d; expected 9", numbers, max)
	}

	// 错误路径：空切片
	emptySlice := []int{}
	_, err = FindMax(emptySlice)
	if err == nil {
		t.Error("FindMax([]) should return an error for empty slice")
	}
}
```

**执行结果**：

```
=== RUN   TestFindMax
--- PASS: TestFindMax (0.00s)
```

**要点**：
- `t.Error(args...)` 等价于 `t.Log(args...); t.Fail()`，不中断当前函数
- `t.Errorf` 同理，适合多断言场景
- 错误路径用 `err == nil` 反向断言"应该出错但没出错"

---

## 5. 基准测试签名与 b.N

基准函数以 `Benchmark` 开头，参数 `*testing.B`，循环 `b.N` 次。

```go
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(100, 200)
	}
}
```

**执行结果**（`go test -bench=BenchmarkAdd -benchmem`）：

```
BenchmarkAdd-16         1000000000               0.1583 ns/op          0 B/op          0 allocs/op
```

**要点**：
- `b.N` 由框架自动调整：先跑小 N（如 1），逐步放大直到测得稳定耗时
- 输出列含义：`<name>-<GOMAXPROCS>` `<迭代次数>` `<每次耗时 ns/op>` `<每次分配字节 B/op>` `<每次分配次数 allocs/op>`
- `-benchmem` 旗标或代码内 `b.ReportAllocs()` 启用内存统计

---

## 6. 计时器控制：ResetTimer / StopTimer / StartTimer

排除 setup 时间，或在循环中跳过 cleanup 时间。

```go
func BenchmarkWithSetup(b *testing.B) {
	// setup（不计入）
	rand.Seed(time.Now().UnixNano())
	data := make([]int, 1000)
	for i := range data {
		data[i] = rand.Intn(10000)
	}

	b.ResetTimer() // ← 重置计时器，排除上面 setup

	for i := 0; i < b.N; i++ {
		target := rand.Intn(10000)
		LinearSearch(data, target)

		b.StopTimer() // ← 暂停计时
		// cleanup（不计入）
		b.StartTimer() // ← 恢复计时
	}
}
```

**要点**：
- `b.ResetTimer()` — 一次性排除前置 setup
- `b.StopTimer()` / `b.StartTimer()` — 循环内精细控制（如每次迭代后做 cleanup）
- 不用这些 API 会让 setup 时间被算进 ns/op，结果偏大

---

## 7. 子基准 b.Run：跨规模对比

用 `b.Run(name, fn)` 对不同输入规模生成独立基准。

```go
func BenchmarkReverseString(b *testing.B) {
	testStrings := []string{
		"short",
		"medium length string",
		"this is a much longer string that will take more time to reverse",
	}
	for _, s := range testStrings {
		b.Run(fmt.Sprintf("len_%d", len(s)), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				ReverseString(s)
			}
		})
	}
}
```

**执行结果**：

```
BenchmarkReverseString/len_5-16    41112504   25.71 ns/op    0 B/op    0 allocs/op
BenchmarkReverseString/len_20-16   14725407   80.08 ns/op    0 B/op    0 allocs/op
BenchmarkReverseString/len_64-16    3034738  418.3  ns/op  336 B/op    2 allocs/op
```

**要点**：
- 子基准名格式 `<父名>/<子名>-<CPU数>`
- 对比可见：长度 ≤20 时零内存分配，长度 64 时触发堆分配（336 B / 2 allocs）
- 规模化对比能暴露复杂度增长趋势

---

## 8. 内存分配报告 b.ReportAllocs

```go
func BenchmarkSliceGrowth(b *testing.B) {
	sizes := []int{100, 1000, 10000}
	for _, size := range sizes {
		b.Run(fmt.Sprintf("Growing_%d", size), func(b *testing.B) {
			b.ReportAllocs() // ← 显式开启分配统计
			for i := 0; i < b.N; i++ {
				SliceAppendGrow(size)
			}
		})
		b.Run(fmt.Sprintf("Prealloc_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				SliceAppendPrealloc(size)
			}
		})
	}
}
```

**执行结果**：

```
BenchmarkSliceGrowth/Growing_100-16    1803910   777 ns/op   2040 B/op    8 allocs/op
BenchmarkSliceGrowth/Prealloc_100-16   5251150   244 ns/op    896 B/op    1 allocs/op
BenchmarkSliceGrowth/Growing_1000-16    250754  5666 ns/op  25208 B/op   12 allocs/op
BenchmarkSliceGrowth/Prealloc_1000-16   740763  2136 ns/op   8192 B/op    1 allocs/op
BenchmarkSliceGrowth/Growing_10000-16    17047 115588 ns/op 357627 B/op  19 allocs/op
BenchmarkSliceGrowth/Prealloc_10000-16   32937  45446 ns/op  81921 B/op   1 allocs/op
```

**要点**：
- 规模越大，预分配收益越显著：10000 元素时 2.5 倍速度、4.4 倍内存节省、19 倍分配次数减少
- `make([]T, 0, n)` 一开始就预留容量，零扩容
- 不预分配的 `var s []int` + `append` 会触发多次扩容（每次 ×2）

---

## 9. 并行基准 b.RunParallel

多 goroutine 并发压测，用于并发安全的代码。

```go
func BenchmarkParallelWork(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		strs := []string{"hello", "world", "parallel", "benchmark"}
		for pb.Next() {
			StringConcatBuilder(strs)
		}
	})
}
```

**执行结果**：

```
BenchmarkParallelWork-16   37452364   35.22 ns/op   56 B/op   3 allocs/op
```

**要点**：
- `b.RunParallel` 自动按 `GOMAXPROCS` 启动一组 goroutine
- 每个 goroutine 在 `pb.Next()` 循环中跑，框架汇总总迭代次数
- 适用于并发安全代码的吞吐量压测；非线程安全代码不能用

---

## 10. 依赖注入（DI）模式

通过接口字段 + 构造函数，把外部依赖注入到业务对象。

```go
// 接口定义
type Database interface {
	SaveUser(id int, name string) error
	GetUser(id int) (string, error)
	DeleteUser(id int) error
}

type EmailService interface {
	SendEmail(to, subject, body string) error
}

// 业务对象依赖接口（不依赖具体实现）
type UserService struct {
	db     Database
	email  EmailService
	logger Logger
}

// 构造函数注入
func NewUserService(db Database, email EmailService, logger Logger) *UserService {
	return &UserService{db: db, email: email, logger: logger}
}
```

**要点**：
- 业务代码 `UserService` 只依赖 `Database` / `EmailService` / `Logger` 接口
- 生产环境传 `PostgreSQLDatabase` + `SMTPEmailService` + `FileLogger`
- 测试环境传 `StubDatabase` + `MockEmailService` + `FakeLogger`，**业务代码零修改**
- 这是测试替身可行的前提：没有 DI，就无法替换依赖

---

## 11. 测试替身三件套：Mock / Stub / Fake

### 11.1 Mock — 验证行为是否发生

记录方法调用，用于事后断言"是否被调用、传了什么参数"。

```go
type MockEmailService struct {
	called      bool
	lastTo      string
	lastSubject string
	lastBody    string
	returnError error
}

func (m *MockEmailService) SendEmail(to, subject, body string) error {
	m.called = true
	m.lastTo, m.lastSubject, m.lastBody = to, subject, body
	return m.returnError
}

func (m *MockEmailService) WasCalled() bool           { return m.called }
func (m *MockEmailService) GetLastCall() (string, string, string) {
	return m.lastTo, m.lastSubject, m.lastBody
}
func (m *MockEmailService) SetReturnError(err error) { m.returnError = err }
```

**测试用法**：

```go
mockEmail := &MockEmailService{}
stubDB := &StubDatabase{}
fakeLogger := &FakeLogger{}
svc := NewUserService(stubDB, mockEmail, fakeLogger)

err := svc.RegisterUser(123, "John Doe", "john@example.com")

// 验证 mock 被调用、参数正确
if !mockEmail.WasCalled() {
	t.Error("expected email service to be called")
}
to, _, _ := mockEmail.GetLastCall()
if to != "john@example.com" {
	t.Errorf("expected email to john@example.com, got %s", to)
}
```

### 11.2 Stub — 控制走向

返回预设响应（成功/失败），用于驱动业务代码走不同分支。

```go
type StubDatabase struct {
	saveError   error
	getResult   string
	getError    error
	deleteError error
}

func (s *StubDatabase) SaveUser(id int, name string) error { return s.saveError }
func (s *StubDatabase) GetUser(id int) (string, error)     { return s.getResult, s.getError }
func (s *StubDatabase) DeleteUser(id int) error            { return s.deleteError }
```

**测试用法**（模拟 DB 失败，验证邮件**没有**被发送）：

```go
stubDB := &StubDatabase{
	saveError: errors.New("database connection failed"),
}
svc := NewUserService(stubDB, mockEmail, fakeLogger)

err := svc.RegisterUser(123, "John Doe", "john@example.com")

if err == nil {
	t.Fatal("expected error, got nil")
}
if mockEmail.WasCalled() {
	t.Error("email should NOT be called when database fails")
}
```

### 11.3 Fake — 简化但可工作的实现

实现完整接口逻辑，但用内存存储替代真实外部系统。

```go
type FakeLogger struct {
	logs []string
}

func (f *FakeLogger) Log(level, message string) {
	f.logs = append(f.logs, fmt.Sprintf("[%s] %s", level, message))
}
func (f *FakeLogger) Error(message string) { f.Log("ERROR", message) }

// 查询内部状态
func (f *FakeLogger) GetLogs() []string              { return f.logs }
func (f *FakeLogger) ContainsLog(msg string) bool {
	for _, log := range f.logs {
		if strings.Contains(log, msg) {
			return true
		}
	}
	return false
}
```

**测试用法**：

```go
if !fakeLogger.ContainsLog("User registered successfully") {
	t.Error("expected success log message")
}
```

**执行结果**（运行 `test_doubles.go` 的 main）：

```
=== Test Doubles: Mocks, Stubs, and Fakes ===

Testing successful user registration...
✅ Successful registration test passed
Testing registration with database error...
✅ Database error test passed
Testing registration with email service error...
✅ Email error test passed

=== Test Doubles Summary ===
✅ Mock: Verifies behavior (method calls, parameters)
✅ Stub: Provides predetermined responses
✅ Fake: Simple working implementation for testing
✅ Dependency Injection: Enables easy substitution of implementations
```

---

## 关键对比：Mock vs Stub vs Fake

| 类型 | 目的 | 实现关键 | 典型场景 |
|------|------|---------|---------|
| **Mock** | 验证**行为**是否发生 | 记录调用参数、次数 | "邮件是否发送"、"发送给谁" |
| **Stub** | **控制**程序走向 | 字段预设返回值 | 模拟 DB 失败、网络超时 |
| **Fake** | **替代**真实实现 | 简化版状态存储 | 内存日志、内存数据库 |

---

## 完整可运行代码

### testing_basics.go（被测函数 + main 演示）

```go
// testing_basics.go - SOLUTION
package main

import "fmt"

func Add(a, b int) int                 { return a + b }
func Multiply(a, b int) int            { return a * b }
func IsEven(n int) bool                { return n%2 == 0 }

func Factorial(n int) int {
	if n <= 0 {
		return 1
	}
	result := 1
	for i := 1; i <= n; i++ {
		result *= i
	}
	return result
}

func ReverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func FindMax(numbers []int) (int, error) {
	if len(numbers) == 0 {
		return 0, fmt.Errorf("slice is empty")
	}
	max := numbers[0]
	for _, num := range numbers[1:] {
		if num > max {
			max = num
		}
	}
	return max, nil
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

func main() {
	fmt.Println("This file contains functions to be tested.")
	fmt.Println("Run 'go test' to execute the tests.")
	fmt.Printf("Add(5, 3) = %d\n", Add(5, 3))
	fmt.Printf("FindMax([3,7,2,9,1]) = %d\n", func() int {
		m, _ := FindMax([]int{3, 7, 2, 9, 1})
		return m
	}())
}
```

### testing_basics_test.go（单元测试 + Benchmark）

```go
// testing_basics_test.go - SOLUTION
package main

import (
	"fmt"
	"testing"
)

func TestAdd(t *testing.T) {
	if result := Add(2, 3); result != 5 {
		t.Errorf("Add(2, 3) = %d; expected 5", result)
	}
}

func TestMultiply(t *testing.T) {
	cases := []struct{ a, b, expected int }{
		{2, 3, 6}, {0, 5, 0}, {-2, 3, -6}, {4, -2, -8},
	}
	for _, tc := range cases {
		if r := Multiply(tc.a, tc.b); r != tc.expected {
			t.Errorf("Multiply(%d, %d) = %d; expected %d", tc.a, tc.b, r, tc.expected)
		}
	}
}

func TestFindMax(t *testing.T) {
	// 正常路径
	max, err := FindMax([]int{3, 7, 2, 9, 1})
	if err != nil || max != 9 {
		t.Errorf("FindMax normal case failed: max=%d err=%v", max, err)
	}
	// 错误路径
	if _, err := FindMax([]int{}); err == nil {
		t.Error("FindMax([]) should return error")
	}
}

func TestDivide(t *testing.T) {
	// 正常路径
	if r, err := Divide(10, 2); err != nil || r != 5.0 {
		t.Errorf("Divide(10, 2) = %.2f, err=%v", r, err)
	}
	// 错误路径
	if _, err := Divide(5, 0); err == nil {
		t.Error("Divide(5, 0) should return error")
	}
}

// 基准测试
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(100, 200)
	}
}

func BenchmarkReverseString(b *testing.B) {
	strs := []string{"short", "medium length string", "this is a much longer string that will take more time to reverse"}
	for _, s := range strs {
		b.Run(fmt.Sprintf("len_%d", len(s)), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				ReverseString(s)
			}
		})
	}
}
```

### benchmarks.go（性能对比函数）

```go
// benchmarks.go - SOLUTION
package main

import (
	"fmt"
	"strings"
)

// 字符串拼接三件套
func StringConcatPlus(strs []string) string {
	var result string
	for _, s := range strs {
		result += s // O(n²) 每次拷贝整个 result
	}
	return result
}
func StringConcatBuilder(strs []string) string {
	var b strings.Builder
	for _, s := range strs {
		b.WriteString(s)
	}
	return b.String()
}
func StringConcatJoin(strs []string) string { return strings.Join(strs, "") }

// 斐波那契三件套
func FibonacciRecursive(n int) int {
	if n <= 1 {
		return n
	}
	return FibonacciRecursive(n-1) + FibonacciRecursive(n-2)
}
func FibonacciIterative(n int) int {
	if n <= 1 {
		return n
	}
	prev, curr := 0, 1
	for i := 2; i <= n; i++ {
		prev, curr = curr, prev+curr
	}
	return curr
}
var fibCache = make(map[int]int)
func FibonacciMemoized(n int) int {
	if n <= 1 {
		return n
	}
	if v, ok := fibCache[n]; ok {
		return v
	}
	v := FibonacciMemoized(n-1) + FibonacciMemoized(n-2)
	fibCache[n] = v
	return v
}

// 切片预分配 vs 扩容
func SliceAppendPrealloc(n int) []int {
	s := make([]int, 0, n)
	for i := 0; i < n; i++ {
		s = append(s, i)
	}
	return s
}
func SliceAppendGrow(n int) []int {
	var s []int
	for i := 0; i < n; i++ {
		s = append(s, i)
	}
	return s
}

// 查找
func LinearSearch(s []int, target int) int {
	for i, v := range s {
		if v == target {
			return i
		}
	}
	return -1
}
func BinarySearch(s []int, target int) int {
	left, right := 0, len(s)-1
	for left <= right {
		mid := left + (right-left)/2
		if s[mid] == target {
			return mid
		} else if s[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return -1
}

func main() {
	strs := []string{"hello", "world", "go", "benchmarks"}
	fmt.Printf("StringConcatJoin: %s\n", StringConcatJoin(strs))
	fmt.Printf("FibonacciIterative(10): %d\n", FibonacciIterative(10))
	fmt.Printf("BinarySearch([1,3,5,7], 5): %d\n", BinarySearch([]int{1,3,5,7}, 5))
}
```

### test_doubles.go（DI + Mock/Stub/Fake）

```go
// test_doubles.go - SOLUTION
package main

import (
	"errors"
	"fmt"
	"strings"
)

// === 接口 ===
type Database interface {
	SaveUser(id int, name string) error
	GetUser(id int) (string, error)
	DeleteUser(id int) error
}
type EmailService interface {
	SendEmail(to, subject, body string) error
}
type Logger interface {
	Log(level, message string)
	Error(message string)
}

// === 业务对象 ===
type UserService struct {
	db     Database
	email  EmailService
	logger Logger
}

func NewUserService(db Database, email EmailService, logger Logger) *UserService {
	return &UserService{db: db, email: email, logger: logger}
}

func (us *UserService) RegisterUser(id int, name, email string) error {
	if name == "" {
		us.logger.Error("Name cannot be empty")
		return errors.New("name cannot be empty")
	}
	if err := us.db.SaveUser(id, name); err != nil {
		us.logger.Error("Failed to save user: " + err.Error())
		return err // 致命错误：中断
	}
	if err := us.email.SendEmail(email, "Welcome!", "Welcome to our service!"); err != nil {
		us.logger.Error("Failed to send welcome email: " + err.Error())
		// 非致命：继续
	}
	us.logger.Log("INFO", "User registered successfully: "+name)
	return nil
}

// === Mock ===
type MockEmailService struct {
	called      bool
	lastTo      string
	lastSubject string
	lastBody    string
	returnError error
}

func (m *MockEmailService) SendEmail(to, subject, body string) error {
	m.called = true
	m.lastTo, m.lastSubject, m.lastBody = to, subject, body
	return m.returnError
}
func (m *MockEmailService) WasCalled() bool                    { return m.called }
func (m *MockEmailService) GetLastCall() (string, string, string) {
	return m.lastTo, m.lastSubject, m.lastBody
}
func (m *MockEmailService) SetReturnError(err error) { m.returnError = err }

// === Stub ===
type StubDatabase struct {
	saveError   error
	getResult   string
	getError    error
	deleteError error
}

func (s *StubDatabase) SaveUser(id int, name string) error { return s.saveError }
func (s *StubDatabase) GetUser(id int) (string, error)     { return s.getResult, s.getError }
func (s *StubDatabase) DeleteUser(id int) error            { return s.deleteError }

// === Fake ===
type FakeLogger struct{ logs []string }

func (f *FakeLogger) Log(level, message string) {
	f.logs = append(f.logs, fmt.Sprintf("[%s] %s", level, message))
}
func (f *FakeLogger) Error(message string) { f.Log("ERROR", message) }
func (f *FakeLogger) ContainsLog(msg string) bool {
	for _, l := range f.logs {
		if strings.Contains(l, msg) {
			return true
		}
	}
	return false
}

// === 测试场景 ===
func testSuccessfulRegistration() {
	mockEmail := &MockEmailService{}
	stubDB := &StubDatabase{}
	fakeLogger := &FakeLogger{}
	svc := NewUserService(stubDB, mockEmail, fakeLogger)

	err := svc.RegisterUser(123, "John Doe", "john@example.com")
	if err != nil {
		fmt.Printf("❌ Expected no error, got: %v\n", err)
		return
	}
	if !mockEmail.WasCalled() {
		fmt.Println("❌ Expected email service to be called")
		return
	}
	to, _, _ := mockEmail.GetLastCall()
	if to != "john@example.com" {
		fmt.Printf("❌ Expected email to john@example.com, got %s\n", to)
		return
	}
	if !fakeLogger.ContainsLog("User registered successfully") {
		fmt.Println("❌ Expected success log")
		return
	}
	fmt.Println("✅ Successful registration test passed")
}

func testRegistrationWithDatabaseError() {
	mockEmail := &MockEmailService{}
	stubDB := &StubDatabase{saveError: errors.New("database connection failed")}
	fakeLogger := &FakeLogger{}
	svc := NewUserService(stubDB, mockEmail, fakeLogger)

	err := svc.RegisterUser(123, "John Doe", "john@example.com")
	if err == nil {
		fmt.Println("❌ Expected error")
		return
	}
	if mockEmail.WasCalled() {
		fmt.Println("❌ Email should NOT be called on DB failure")
		return
	}
	if !fakeLogger.ContainsLog("Failed to save user") {
		fmt.Println("❌ Expected error log")
		return
	}
	fmt.Println("✅ Database error test passed")
}

func testRegistrationWithEmailError() {
	mockEmail := &MockEmailService{}
	mockEmail.SetReturnError(errors.New("SMTP unavailable"))
	stubDB := &StubDatabase{}
	fakeLogger := &FakeLogger{}
	svc := NewUserService(stubDB, mockEmail, fakeLogger)

	err := svc.RegisterUser(123, "John Doe", "john@example.com")
	if err != nil {
		fmt.Printf("❌ Registration should succeed despite email failure, got: %v\n", err)
		return
	}
	if !fakeLogger.ContainsLog("Failed to send welcome email") {
		fmt.Println("❌ Expected email failure log")
		return
	}
	fmt.Println("✅ Email error test passed")
}

func main() {
	fmt.Println("=== Test Doubles: Mocks, Stubs, and Fakes ===")
	testSuccessfulRegistration()
	testRegistrationWithDatabaseError()
	testRegistrationWithEmailError()
	fmt.Println("\n=== Test Doubles Summary ===")
	fmt.Println("✅ Mock: Verifies behavior (method calls, parameters)")
	fmt.Println("✅ Stub: Provides predetermined responses")
	fmt.Println("✅ Fake: Simple working implementation for testing")
	fmt.Println("✅ Dependency Injection: Enables easy substitution of implementations")
}
```

---

## 运行方式

三个文件都声明 `package main` 且各自有 `main()`，需放在独立目录运行：

```bash
# 1. 测试基础
mkdir testing_basics && cd testing_basics
go mod init 13_testing_basics
# 复制 testing_basics.go + testing_basics_test.go
go test -v                              # 跑 7 个单元测试
go test -bench=. -benchmem              # 跑所有 benchmark

# 2. 基准测试
cd ../benchmarks && go mod init 13_testing_benchmarks
# 复制 benchmarks.go + benchmarks_test.go
go test -bench=. -benchmem              # 跑所有 benchmark
go test -bench=StringConcat -benchmem   # 只跑字符串拼接对比

# 3. 测试替身
cd ../test_doubles && go mod init 13_testing_test_doubles
# 复制 test_doubles.go
go run test_doubles.go                  # 直接跑 main 中的三个测试场景
```

### 常用命令速查

| 命令 | 作用 |
|------|------|
| `go test` | 仅运行测试，输出 PASS/FAIL |
| `go test -v` | 详细输出每个测试函数的结果 |
| `go test -run TestAdd` | 只运行名字匹配 `TestAdd` 的测试 |
| `go test -bench=.` | 运行所有 benchmark |
| `go test -bench=Name -benchmem` | 运行指定 benchmark 并报告内存 |
| `go test -bench=. -count=5` | 跑 5 次取稳定结果 |
| `go test -bench=. -benchtime=5s` | 每个 benchmark 至少跑 5 秒 |
| `go test -cover` | 输出测试覆盖率 |
| `go test -race` | 启用竞态检测器 |

---

## 核心要点回顾

1. **测试函数签名**：`func TestXxx(t *testing.T)`，`Xxx` 首字母大写。
2. **表驱动测试**是 Go 推荐风格：`[]struct{...}` 组织用例，简洁可扩展。
3. **Benchmark 签名**：`func BenchmarkXxx(b *testing.B)`，循环 `for i := 0; i < b.N; i++`。
4. **`b.ResetTimer()` / `b.StopTimer()` / `b.StartTimer()`** 用于排除 setup/cleanup 时间。
5. **`b.ReportAllocs()`** 和 **`-benchmem`** 旗标揭示内存分配热点。
6. **`b.Run(name, fn)`** 子基准用于跨规模对比；**`b.RunParallel`** 用于并发压测。
7. **依赖注入**通过接口实现，构造函数注入是最常见形式。
8. **Mock / Stub / Fake** 各司其职：Mock 验证行为、Stub 控制走向、Fake 替代实现。
9. **业务代码不感知测试**：依赖接口而非具体类型。
10. **性能优化的两大杠杆**：预分配切片（`make([]T, 0, n)`）、用 `strings.Builder`/`Join` 替代 `+` 拼接。
