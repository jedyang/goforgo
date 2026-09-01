# 14. Go 标准库 (Standard Library)

> Go 标准库提供了大量开箱即用的工具包。本节聚焦三个高频使用的包：`strings`（字符串操作）、`time`（时间日期）、`regexp`（正则表达式）。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | `strings` 包 — 字符串检查 | `Contains` / `HasPrefix` / `HasSuffix` / `Index` / `Count` |
| 2 | `strings` 包 — 字符串修改 | `ToUpper` / `ToLower` / `Replace` / `ReplaceAll` |
| 3 | `strings` 包 — 分割与连接 | `Split` / `Join` / `Fields` |
| 4 | `strings` 包 — 修剪 | `TrimSpace` / `Trim` / `TrimPrefix` / `TrimSuffix` |
| 5 | `strings.Builder` — 高效拼接 | `WriteString` / `WriteByte` / `WriteRune` |
| 6 | `strings` 包 — 比较 | `==` / `Compare` / `EqualFold`（忽略大小写） |
| 7 | `time` 包 — 当前时间 | `time.Now()` / `Unix()` / `Format` |
| 8 | `time` 包 — 创建与解析 | `time.Date(...)` / `time.Parse(layout, str)` |
| 9 | `time` 包 — 格式化 | `time.RFC3339` / `time.Kitchen` / 自定义 layout |
| 10 | `time` 包 — 算术与比较 | `Add` / `Sub` / `Before` / `After` / `Equal` |
| 11 | `time.Duration` — 时长运算 | `time.Hour` / `time.Minute` / `.Seconds()` / `.Hours()` |
| 12 | Timer 与 Ticker | `time.NewTimer` / `time.NewTicker` + 通道信号 |
| 13 | 时区处理 | `time.UTC` / `time.LoadLocation` / `.In(loc)` |
| 14 | `regexp` 包 — 命名捕获组 | `(?P<name>...)` + `FindStringSubmatch` + `SubexpNames` |
| 15 | `regexp` 包 — 替换 | `ReplaceAllString`（用 `$1`） / `ReplaceAllStringFunc`（回调） |
| 16 | `regexp` 包 — 查找所有匹配 | `FindAllString` / `FindAllStringSubmatch` |
| 17 | `regexp` 包 — 数据校验 | `MatchString` 用于信用卡/IP/密码等 |
| 18 | RE2 语法限制 | Go 正则不支持 `(?=` lookahead，需拆分多次匹配 |

---

## 一、strings 包 — 字符串操作

### 1. 字符串检查与搜索

```go
text := "Hello, Go Programming World!"

// 检查
strings.Contains(text, "Go")           // true
strings.HasPrefix(text, "Hello")       // true
strings.HasSuffix(text, "World!")       // true

// 搜索
strings.Index(text, "Go")               // 7（首次出现的索引，未找到返回 -1）
strings.LastIndex(text, "o")           // 23（最后一次出现的索引）
strings.Count(text, "o")               // 4（子串出现次数）
```

**执行结果**：

```
=== String Inspection ===
Length: 28
Contains 'Go': true
Contains 'Python': false
Starts with 'Hello': true
Ends with 'World!': true

=== String Searching ===
Index of 'Go': 7
Index of 'Python': -1
Last index of 'o': 23
Count of 'o': 4
```

**要点**：
- `Contains` / `HasPrefix` / `HasSuffix` 返回 `bool`，是最常用的检查函数
- `Index` 返回字节索引（不是字符索引），未找到返回 `-1`
- `Count` 统计非重叠子串出现次数

---

### 2. 字符串修改：大小写与替换

```go
strings.ToUpper(text)                          // HELLO, GO PROGRAMMING WORLD!
strings.ToLower(text)                          // hello, go programming world!
strings.Title(text)                            // Hello, Go Programming World!
strings.Replace(text, "Go", "Golang", 1)       // 替换前 1 次
strings.ReplaceAll(text, "o", "0")              // 替换全部
```

**执行结果**：

```
Upper case: HELLO, GO PROGRAMMING WORLD!
Lower case: hello, go programming world!
Title case: Hello, Go Programming World!
Replaced: Hello, Golang Programming World!
Replaced all 'o' with '0': Hell0, G0 Pr0gramming W0rld!
```

**要点**：
- `strings.Replace(s, old, new, n)` — `n` 是替换次数，`-1` 表示全部
- `strings.ReplaceAll(s, old, new)` 等价于 `Replace(s, old, new, -1)`
- `strings.Title` 已被废弃（Go 1.18+），推荐用 `cases` 包，但本例展示其行为

---

### 3. 字符串分割与连接

```go
// 分割
words := strings.Split(text, " ")              // ["Hello,", "Go", "Programming", "World!"]
fruits := strings.Split("apple,banana,cherry", ",")

// 连接
joined := strings.Join(fruits, " | ")          // apple | banana | cherry

// Fields：按任意空白分割（自动去重空白）
fields := strings.Fields("  apple   banana    cherry  ") // ["apple", "banana", "cherry"]
```

**执行结果**：

```
=== String Splitting and Joining ===
Words: [Hello, Go Programming World!]
Number of words: 4
Fruits: [apple banana cherry date]
Joined fruits: apple | banana | cherry | date

=== String Fields and Cleaning ===
Fields: [apple banana cherry date]
Number of fields: 4
Clean fields: [Apple Banana Cherry Date]
```

**要点**：
- `Split` 按分隔符精确分割，连续分隔符会产生空字符串
- `Fields` 按任意空白分割，**自动去除多余空白**，是清理脏数据的首选

---

### 4. 字符串修剪

```go
messyText := "   \n\t  Hello World!  \t\n   "

strings.TrimSpace(messyText)                   // "Hello World!" — 去首尾空白
strings.Trim("Hello World!", "!")              // "Hello World" — 去首尾指定字符集
strings.TrimPrefix("Hello World!", "Hello")    // " World!" — 去前缀
strings.TrimSuffix("Hello World!", "!")        // "Hello World" — 去后缀
```

**执行结果**：

```
=== String Trimming ===
Original: '...'
TrimSpace: 'Hello World!'
Trim '!': 'Hello World'
TrimPrefix 'Hello': ' World!'
TrimSuffix '!': 'Hello World'
```

**要点**：
- `TrimSpace` 处理 `\t` `\n` `空格` 等所有 Unicode 空白
- `Trim(s, cutset)` 的 `cutset` 是**字符集**不是前缀/后缀，会同时从两端删
- `TrimPrefix` / `TrimSuffix` 只删一次，更精确

---

### 5. strings.Builder — 高效拼接

```go
var builder strings.Builder
builder.WriteString("Hello")
builder.WriteString(" ")
builder.WriteString("World")
builder.WriteByte('!')
builder.WriteRune('🌍')                        // 支持任意 Unicode 字符
result := builder.String()
```

**执行结果**：

```
=== String Building ===
Built string: Hello World!🌍
Builder length: 16
Loop result: Step 1 Step 2 Step 3 Step 4 Step 5
```

**要点**：
- `strings.Builder` 内部用可变缓冲区，避免 `+=` 每次都拷贝整个字符串
- `WriteString` / `WriteByte` / `WriteRune` 三种写入方式
- 适合循环拼接场景；单次拼接直接 `+` 即可

---

### 6. 字符串比较

```go
"Hello" == "hello"                  // false — 字节级精确比较
strings.Compare("Hello", "hello")   // -1 — 返回 -1/0/1（字典序）
strings.EqualFold("Hello", "hello") // true — 忽略大小写比较
```

**执行结果**：

```
=== String Comparison ===
'Hello' == 'hello': false
'Hello' == 'Hello': true
Compare 'Hello' and 'hello': -1
EqualFold 'Hello' and 'hello': true
```

**要点**：
- `==` 是字节级精确比较，大小写敏感
- `EqualFold` 忽略大小写，等价于 `strings.ToLower(a) == strings.ToLower(b)` 但更高效
- `Compare` 返回 int，主要用于排序场景

---

## 二、time 包 — 时间操作

### 7. 获取当前时间

```go
now := time.Now()
now.Unix()                          // Unix 时间戳（秒）
now.Format(time.RFC3339)            // "2026-09-01T11:10:04+08:00"
```

**执行结果**：

```
=== Current Time ===
Current time: 2026-09-01 11:10:04.7429775 +0800 CST m=+0.001000401
Unix timestamp: 1788232204
Formatted: 2026-09-01T11:10:04+08:00
```

---

### 8. 创建与解析时间

```go
// 创建指定时间
birthday := time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)

// 从字符串解析
layout := "2006-01-02 15:04:05"     // ← Go 的参考时间
parsed, err := time.Parse(layout, "2023-12-25 15:30:45")
```

**执行结果**：

```
=== Time Creation ===
Birthday: 2000-01-01 12:00:00 +0000 UTC
Parsed: 2023-12-25 15:30:45 +0000 UTC
```

**要点**：
- `time.Date(year, month, day, hour, min, sec, nsec, loc)` 创建时间
- **Go 的 layout 用参考时间 `2006-01-02 15:04:05`**，不是 `YYYY-MM-DD` 这种格式
- 解析失败返回 error，必须处理

---

### 9. 时间格式化

```go
now.Format(time.RFC3339)                    // "2026-09-01T11:10:04+08:00"
now.Format(time.Kitchen)                    // "11:10AM"
now.Format("Jan 2, 2006 at 3:04pm")         // "Sep 1, 2026 at 11:10am"
now.Format("2006-01-02")                    // "2026-09-01" (仅日期)
now.Format("15:04:05")                      // "11:10:04" (仅时间)
```

**执行结果**：

```
=== Time Formatting ===
RFC3339: 2026-09-01T11:10:04+08:00
Kitchen: 11:10AM
Custom: Sep 1, 2026 at 11:10am
Date only: 2026-09-01
Time only: 11:10:04
```

**要点**：
- Go 预置 `RFC3339` / `Kitchen` / `RFC822` 等常量
- 自定义格式用参考时间字面量：`2006`（年）`01`（月）`02`（日）`15`（时）`04`（分）`05`（秒）
- `3:04pm` 表示 12 小时制；`15:04` 表示 24 小时制

---

### 10. 时间算术与比较

```go
future := now.Add(2 * time.Hour)            // 加 2 小时
past := now.Add(-30 * time.Minute)          // 减 30 分钟
diff := future.Sub(now)                      // 返回 Duration

time1.Before(time2)                          // true — time1 早于 time2
time1.After(time2)                           // false
time1.Equal(time2)                           // false
```

**执行结果**：

```
=== Time Arithmetic ===
Now: 11:10AM
Future (+2h): 1:10PM
Past (-30m): 10:40AM
Duration: 2h0m0s
Minutes: 120.0
Hours: 2.0

=== Time Comparison ===
time1.Before(time2): true
time1.After(time2): false
time1.Equal(time2): false
```

**要点**：
- `Add(d Duration)` 正数加、负数减
- `Sub(t Time)` 返回 `Duration`，表示两个时间差
- `Before` / `After` / `Equal` 用于比较，**不要用 `==`** 比较时间（时区可能不同但时刻相同）

---

### 11. time.Duration — 时长运算

```go
d1 := 2*time.Hour + 30*time.Minute         // 2h30m0s
d2 := 45 * time.Minute                      // 45m0s

d1 + d2                                      // 3h15m0s
d1 - d2                                      // 1h45m0s
d1.Seconds()                                 // 9000
d1.Minutes()                                 // 150.0
d1.Hours()                                   // 2.5
```

**执行结果**：

```
=== Duration Operations ===
d1: 2h30m0s
d2: 45m0s
d1 + d2: 3h15m0s
d1 - d2: 1h45m0s
d1 in seconds: 9000
d1 in minutes: 150.0
d1 in hours: 2.5
```

**要点**：
- `time.Duration` 是 `int64` 纳秒，支持 `+` `-` `*` `/` 运算
- 预置常量：`time.Nanosecond` / `time.Microsecond` / `time.Millisecond` / `time.Second` / `time.Minute` / `time.Hour`
- `.Seconds()` / `.Minutes()` / `.Hours()` 返回 `float64`

---

### 12. Timer 与 Ticker

```go
// Timer：一次性延时
timer := time.NewTimer(2 * time.Second)
<-timer.C                                    // 阻塞直到触发
fmt.Println("Timer fired!")

// Ticker：周期性触发
ticker := time.NewTicker(500 * time.Millisecond)
for i := 0; i < 3; i++ {
    <-ticker.C                               // 每次阻塞到下一次 tick
    fmt.Printf("Tick %d\n", i+1)
}
ticker.Stop()                                // 停止 ticker，释放资源
```

**执行结果**：

```
=== Timers and Tickers ===
Starting 2-second timer...
Timer fired!
Starting ticker (every 500ms, 3 times)...
Tick 1 at 11:10:07.260
Tick 2 at 11:10:07.759
Tick 3 at 11:10:08.258
Ticker stopped
```

**要点**：
- `Timer.C` 是只发一次的通道，`<-timer.C` 阻塞等待
- `Ticker.C` 按固定间隔反复发，必须用 `Stop()` 释放
- 两者底层都是 channel，可与 `select` 配合实现超时控制

---

### 13. 时区处理

```go
utc := time.Now().UTC()                      // 转 UTC

est, _ := time.LoadLocation("America/New_York")
estTime := utc.In(est)                       // 转换到 EST 时区

pst, _ := time.LoadLocation("America/Los_Angeles")
pstTime := utc.In(pst)
```

**执行结果**：

```
=== Time Zones ===
UTC: 03:10:08 UTC
EST: 23:10:08 EDT
PST: 20:10:08 PDT
```

**要点**：
- `time.LoadLocation(name)` 从 IANA 时区数据库加载（如 `"Asia/Shanghai"`）
- `t.In(loc)` 转换时区，**不改变时刻**，只改变显示
- 注意：EST 实际显示 EDT（夏令时），Go 自动处理

---

## 三、regexp 包 — 正则表达式

### 14. 命名捕获组 — 结构化解析

```go
// 用 (?P<name>...) 声明命名组
datePattern := regexp.MustCompile(`^(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})$`)

if matches := datePattern.FindStringSubmatch("2023-12-25"); matches != nil {
    names := datePattern.SubexpNames()      // ["", "year", "month", "day"]
    for i, match := range matches[1:] {     // 跳过整体匹配 matches[0]
        fmt.Printf("%s: %s\n", names[i+1], match)
    }
}
```

**执行结果**：

```
=== Named Capture Groups ===
Parsing dates with named groups:
  2023-12-25: year = 2023
  2023-12-25: month = 12
  2023-12-25: day = 25
  2024-01-01: year = 2024
  2024-01-01: month = 01
  2024-01-01: day = 01
  invalid-date: Invalid date format
```

**要点**：
- `(?P<name>...)` 是命名捕获组语法（Python 兼容）
- `FindStringSubmatch` 返回 `[]string`，`[0]` 是整体匹配，`[1:]` 是各捕获组
- `SubexpNames()` 返回组名切片，`[0]` 为空字符串

---

### 15. 高级替换 — 美化与回调

#### 15.1 `ReplaceAllString` — 用 `$1` 引用捕获组

```go
// 统一电话号码格式
phonePattern := regexp.MustCompile(`\(?(\d{3})\)?[-.\s]*(\d{3})[-.\s]*(\d{4})`)
formatted := phonePattern.ReplaceAllString("123-456-7890", "($1) $2-$3")
// → "(123) 456-7890"
```

**执行结果**：

```
=== Advanced Replacements ===
Formatting phone numbers:
  1234567890 → (123) 456-7890
  123-456-7890 → (123) 456-7890
  (123) 456-7890 → (123) 456-7890
  123.456.7890 → (123) 456-7890
  +1 (123) 456-7890 → +1 (123) 456-7890
```

#### 15.2 `ReplaceAllStringFunc` — 用回调做条件替换

```go
text := "The fox jumps. Both foxes ran."
animalPattern := regexp.MustCompile(`(?i)\b(fox|dog)(es)?\b`)

processed := animalPattern.ReplaceAllStringFunc(text, func(match string) string {
    lower := strings.ToLower(match)
    if strings.Contains(lower, "fox") {
        if strings.HasSuffix(lower, "es") {
            return "FOXES"
        }
        return "FOX"
    }
    return strings.ToUpper(match)
})
```

**执行结果**：

```
=== Text Processing with Replacements ===
Original text:
The quick brown fox jumps over the lazy dog.
The dog was very lazy, but the fox was quick and brown.
Another fox appeared, and both foxes ran quickly.

Processed text:
The quick brown FOX jumps over the lazy DOG.
The DOG was very lazy, but the FOX was quick and brown.
Another FOX appeared, and both FOXES ran quickly.
```

**要点**：
- `ReplaceAllString(s, template)` — 模板里用 `$1` `$2` 引用捕获组
- `ReplaceAllStringFunc(s, func)` — 回调收到**整体匹配**字符串，返回替换文本；在回调里可做复杂逻辑
- 回调里要用捕获组需要再次 `FindStringSubmatch`

---

### 16. 查找所有匹配

```go
htmlContent := `<a href="https://golang.org">Learn Go</a>`

// 所有标签
tags := tagPattern.FindAllString(htmlContent, -1)              // []string

// 所有链接 + 文本（捕获组）
links := linkPattern.FindAllStringSubmatch(htmlContent, -1)    // [][]string
// links[0] = ["<a href=...>Learn Go</a>", "https://golang.org", "Learn Go"]
```

**执行结果**：

```
=== HTML Tag Extraction ===
All tags found: 11
  <div class="container">
  <h1 id="title">
  ...

Links found:
  URL: https://golang.org, Text: Learn Go

Images found:
  Src: logo.png
```

**要点**：
- `FindAllString(s, n)` — 返回所有整体匹配，`n=-1` 表示全部
- `FindAllStringSubmatch(s, n)` — 返回 `[][]string`，每个元素是 `FindStringSubmatch` 的结果

---

### 17. 数据校验 — 信用卡/IP/密码

```go
// 信用卡（16 位数字，可选连字符）
creditCardPattern := regexp.MustCompile(`^\d{4}-?\d{4}-?\d{4}-?\d{4}$`)

// IPv4（每段 0-255）
ipPattern := regexp.MustCompile(`^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$`)

// 密码强度：≥8 字符 + 含大小写 + 数字 + 特殊字符
// ⚠️ Go RE2 不支持 (?= lookahead，需拆分多次检查
passwordLower := regexp.MustCompile(`[a-z]`)
passwordUpper := regexp.MustCompile(`[A-Z]`)
passwordDigit := regexp.MustCompile(`\d`)
passwordSpecial := regexp.MustCompile(`[@$!%*?&]`)
passwordLen := regexp.MustCompile(`^.{8,}$`)

isStrong := passwordLen.MatchString(pw) &&
    passwordLower.MatchString(pw) &&
    passwordUpper.MatchString(pw) &&
    passwordDigit.MatchString(pw) &&
    passwordSpecial.MatchString(pw)
```

**执行结果**：

```
=== Data Validation ===
Credit Card validation:
  4532-1234-5678-9012: ✅ Valid
  5555-5555-5555-4444: ✅ Valid
  invalid-card-number: ❌ Invalid
  4111111111111111: ✅ Valid

IP Address validation:
  192.168.1.1: ✅ Valid
  10.0.0.255: ✅ Valid
  256.1.1.1: ❌ Invalid
  192.168.1: ❌ Invalid
  127.0.0.1: ✅ Valid

Password strength validation:
  StrongPass123!: ✅ Strong
  weakpass: ❌ Weak
  NoNumbers!: ❌ Weak
  nonumbers123: ❌ Weak
  ValidPass1@: ✅ Strong
```

---

### 18. RE2 语法限制 — 不支持 lookahead

Go 的 `regexp` 包基于 [RE2](https://github.com/google/re2) 引擎，**不支持**：
- `(?=...)` 正向先行断言（lookahead）
- `(?!...)` 负向先行断言
- `(?<=...)` 后行断言
- 回溯引用 `\1`

**为什么**：RE2 保证线性时间复杂度，避免 ReDoS（正则拒绝服务攻击）。

**替代方案**：用多个简单正则分别检查。

```go
// ❌ 会 panic 的写法
// passwordPattern := regexp.MustCompile(`^(?=.*[a-z])(?=.*[A-Z])(?=.*\d).*`)

// ✅ 正确写法：拆分多次 MatchString
hasLower := regexp.MustCompile(`[a-z]`).MatchString(pw)
hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(pw)
hasDigit := regexp.MustCompile(`\d`).MatchString(pw)
```

---

## 关键对比

### strings 包核心 API 速查

| 类别 | 函数 | 用途 |
|------|------|------|
| 检查 | `Contains` / `HasPrefix` / `HasSuffix` | 包含判断 |
| 搜索 | `Index` / `LastIndex` / `Count` | 位置与次数 |
| 修改 | `ToUpper` / `ToLower` / `Title` / `Replace` / `ReplaceAll` | 大小写与替换 |
| 分割 | `Split` / `Fields` | 切分为切片 |
| 连接 | `Join` | 拼接切片为字符串 |
| 修剪 | `TrimSpace` / `Trim` / `TrimPrefix` / `TrimSuffix` | 去首尾字符 |
| 比较 | `Compare` / `EqualFold` | 字典序/忽略大小写 |
| 拼接 | `strings.Builder` | 循环拼接高效版 |

### time 包核心 API 速查

| 类别 | 函数/类型 | 用途 |
|------|----------|------|
| 获取 | `time.Now()` / `.Unix()` | 当前时间与时间戳 |
| 创建 | `time.Date(...)` / `time.Parse(layout, s)` | 构造与解析 |
| 格式化 | `.Format(layout)` | layout 参考时间 `2006-01-02 15:04:05` |
| 算术 | `.Add(d)` / `.Sub(t)` | 加减时长 |
| 比较 | `.Before(t)` / `.After(t)` / `.Equal(t)` | 时序比较 |
| 时长 | `time.Hour` / `time.Minute` / `.Seconds()` | Duration 运算 |
| 定时 | `time.NewTimer(d)` / `time.NewTicker(d)` | 一次性/周期性 |
| 时区 | `time.UTC` / `time.LoadLocation(name)` / `.In(loc)` | 时区转换 |

### regexp 包核心 API 速查

| 函数 | 返回值 | 用途 |
|------|--------|------|
| `regexp.MustCompile(pattern)` | `*Regexp` | 编译正则（panic on error） |
| `.MatchString(s)` | `bool` | 是否匹配 |
| `.FindString(s)` | `string` | 返回第一个匹配 |
| `.FindStringSubmatch(s)` | `[]string` | 第一个匹配 + 捕获组 |
| `.FindAllString(s, n)` | `[]string` | 所有匹配 |
| `.FindAllStringSubmatch(s, n)` | `[][]string` | 所有匹配 + 捕获组 |
| `.ReplaceAllString(s, template)` | `string` | 用 `$1` 引用替换 |
| `.ReplaceAllStringFunc(s, fn)` | `string` | 用回调函数替换 |
| `.SubexpNames()` | `[]string` | 命名捕获组名称 |

---

## 完整可运行代码

### strings_manipulation.go

```go
// strings_manipulation.go - SOLUTION
package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "Hello, Go Programming World!"

	// 检查与搜索
	fmt.Printf("Contains 'Go': %t\n", strings.Contains(text, "Go"))
	fmt.Printf("Starts with 'Hello': %t\n", strings.HasPrefix(text, "Hello"))
	fmt.Printf("Index of 'Go': %d\n", strings.Index(text, "Go"))
	fmt.Printf("Count of 'o': %d\n", strings.Count(text, "o"))

	// 修改
	fmt.Printf("Upper: %s\n", strings.ToUpper(text))
	fmt.Printf("Replaced: %s\n", strings.Replace(text, "Go", "Golang", 1))

	// 分割与连接
	words := strings.Split(text, " ")
	fmt.Printf("Words: %v (count=%d)\n", words, len(words))
	joined := strings.Join([]string{"a", "b", "c"}, " | ")
	fmt.Printf("Joined: %s\n", joined)

	// Fields（按任意空白分割）
	fields := strings.Fields("  apple   banana   cherry  ")
	fmt.Printf("Fields: %v\n", fields)

	// 修剪
	fmt.Printf("TrimSpace: '%s'\n", strings.TrimSpace("  hello  "))
	fmt.Printf("TrimPrefix: '%s'\n", strings.TrimPrefix("Hello World", "Hello"))

	// Builder 高效拼接
	var b strings.Builder
	b.WriteString("Hello")
	b.WriteByte(' ')
	b.WriteString("World")
	b.WriteRune('🌍')
	fmt.Printf("Built: %s (len=%d)\n", b.String(), b.Len())

	// 比较
	fmt.Printf("EqualFold('Hello','hello'): %t\n", strings.EqualFold("Hello", "hello"))
}
```

### time_operations.go

```go
// time_operations.go - SOLUTION
package main

import (
	"fmt"
	"time"
)

func main() {
	now := time.Now()
	fmt.Printf("Now: %v\n", now.Format(time.RFC3339))
	fmt.Printf("Unix: %d\n", now.Unix())

	// 创建与解析
	birthday := time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)
	fmt.Printf("Birthday: %v\n", birthday)

	layout := "2006-01-02 15:04:05"
	parsed, _ := time.Parse(layout, "2023-12-25 15:30:45")
	fmt.Printf("Parsed: %v\n", parsed)

	// 格式化
	fmt.Printf("Kitchen: %s\n", now.Format(time.Kitchen))
	fmt.Printf("Custom: %s\n", now.Format("Jan 2, 2006 at 3:04pm"))

	// 算术
	future := now.Add(2 * time.Hour)
	diff := future.Sub(now)
	fmt.Printf("Duration: %v (%.1f hours)\n", diff, diff.Hours())

	// 比较
	t1 := time.Date(2023, 6, 15, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2023, 6, 15, 14, 30, 0, 0, time.UTC)
	fmt.Printf("t1.Before(t2): %t\n", t1.Before(t2))

	// Duration 运算
	d1 := 2*time.Hour + 30*time.Minute
	fmt.Printf("d1: %v = %.1f minutes\n", d1, d1.Minutes())

	// Timer
	timer := time.NewTimer(2 * time.Second)
	<-timer.C
	fmt.Println("Timer fired!")

	// Ticker
	ticker := time.NewTicker(500 * time.Millisecond)
	for i := 0; i < 3; i++ {
		<-ticker.C
		fmt.Printf("Tick %d\n", i+1)
	}
	ticker.Stop()

	// 时区
	utc := time.Now().UTC()
	est, _ := time.LoadLocation("America/New_York")
	fmt.Printf("EST: %s\n", utc.In(est).Format("15:04:05 MST"))
}
```

### regexp_advanced.go

```go
// regexp_advanced.go - SOLUTION
package main

import (
	"fmt"
	"regexp"
	"strings"
)

func main() {
	// === 命名捕获组：解析日期 ===
	datePattern := regexp.MustCompile(`^(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})$`)
	if m := datePattern.FindStringSubmatch("2023-12-25"); m != nil {
		names := datePattern.SubexpNames()
		for i, match := range m[1:] {
			fmt.Printf("%s: %s\n", names[i+1], match)
		}
	}

	// === 命名捕获组：解析 URL ===
	urlPattern := regexp.MustCompile(`^(?P<protocol>https?|ftp)://(?P<host>[^:/?#]+)(?::(?P<port>\d+))?(?P<path>/[^?#]*)?(?:\?(?P<query>[^#]*))?(?:#(?P<fragment>.*))?$`)
	if m := urlPattern.FindStringSubmatch("https://example.com:8080/path?q=1#sec"); m != nil {
		names := urlPattern.SubexpNames()
		for i, match := range m[1:] {
			if match != "" {
				fmt.Printf("%s = %s\n", names[i+1], match)
			}
		}
	}

	// === 替换：电话号码格式化 ===
	phonePattern := regexp.MustCompile(`\(?(\d{3})\)?[-.\s]*(\d{3})[-.\s]*(\d{4})`)
	formatted := phonePattern.ReplaceAllString("123-456-7890", "($1) $2-$3")
	fmt.Printf("Formatted: %s\n", formatted)

	// === 回调替换：条件替换 ===
	text := "The fox jumps. Both foxes ran."
	animalPattern := regexp.MustCompile(`(?i)\b(fox|dog)(es)?\b`)
	processed := animalPattern.ReplaceAllStringFunc(text, func(match string) string {
		lower := strings.ToLower(match)
		if strings.Contains(lower, "fox") {
			if strings.HasSuffix(lower, "es") {
				return "FOXES"
			}
			return "FOX"
		}
		return strings.ToUpper(match)
	})
	fmt.Printf("Processed: %s\n", processed)

	// === 查找所有：HTML 链接 ===
	linkPattern := regexp.MustCompile(`<a[^>]+href="([^"]+)"[^>]*>([^<]*)</a>`)
	links := linkPattern.FindAllStringSubmatch(`<a href="https://go.dev">Go</a>`, -1)
	for _, link := range links {
		fmt.Printf("URL: %s, Text: %s\n", link[1], link[2])
	}

	// === 数据校验 ===
	ipPattern := regexp.MustCompile(`^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$`)
	fmt.Printf("IP '192.168.1.1' valid: %t\n", ipPattern.MatchString("192.168.1.1"))
	fmt.Printf("IP '256.1.1.1' valid: %t\n", ipPattern.MatchString("256.1.1.1"))

	// 密码强度（RE2 不支持 (?= lookahead，拆分多次检查）
	pw := "StrongPass123!"
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(pw)
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(pw)
	hasDigit := regexp.MustCompile(`\d`).MatchString(pw)
	hasSpecial := regexp.MustCompile(`[@$!%*?&]`).MatchString(pw)
	hasLen := regexp.MustCompile(`^.{8,}$`).MatchString(pw)
	fmt.Printf("Password '%s' strong: %t\n", pw,
		hasLower && hasUpper && hasDigit && hasSpecial && hasLen)
}
```

---

## 运行方式

三个文件都是独立的 `package main`，可直接运行：

```bash
cd solutions/14_stdlib

go run strings_manipulation.go    # 字符串操作演示
go run time_operations.go          # 时间操作演示（含 2s + 1.5s 等待）
go run regexp_advanced.go          # 正则表达式演示
```

> **注意**：原始 solution 中 `regexp_advanced.go` 的 passwordPattern 使用了 `(?= lookahead` 语法，Go 的 RE2 引擎不支持，会 panic。文档代码已修复为多个简单正则拆分检查。

---

## 核心要点回顾

1. **strings 包**：`Contains` / `HasPrefix` / `HasSuffix` 是检查三件套；`Split` / `Join` / `Fields` 是分割连接三件套。
2. **`strings.Builder`** 是循环拼接的高效选择，避免 `+=` 的 O(n²) 拷贝。
3. **`EqualFold`** 做忽略大小写比较，比 `ToLower(a) == ToLower(b)` 更高效。
4. **`time.Parse` / `Format`** 的 layout 必须用参考时间 `2006-01-02 15:04:05`，不是 `YYYY-MM-DD`。
5. **时间比较**用 `Before` / `After` / `Equal`，**不要**用 `==`（时区不同但时刻相同时 `==` 会返回 false）。
6. **Timer** 一次性、**Ticker** 周期性，底层都是 channel，配合 `select` 实现超时控制。
7. **`time.LoadLocation`** 加载 IANA 时区，`t.In(loc)` 转换时区（不改时刻，只改显示）。
8. **`regexp.MustCompile`** 编译一次复用，比每次 `regexp.Compile` 高效。
9. **命名捕获组** `(?P<name>...)` + `FindStringSubmatch` + `SubexpNames` 是结构化解析的利器。
10. **RE2 不支持 lookahead** `(?=` 和 backreference `\1`，需拆分多次 `MatchString` 替代。
11. **`ReplaceAllString`** 用 `$1` 引用捕获组；**`ReplaceAllStringFunc`** 用回调做复杂逻辑。
