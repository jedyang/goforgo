# 18. Go 正则表达式 (Regular Expressions)

> Go 的 `regexp` 包基于 **RE2 引擎**（Google 开发），保证线性时间匹配、无灾难性回溯，但**不支持前瞻/后顾/反向引用**。本节覆盖三个核心场景：基础模式匹配（验证/提取/替换/分割）、结构化文本解析（日志/HTML/CSV/配置）、高级应用（命名组/归一化/脱敏/性能）。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | `regexp.MustCompile` — 编译模式 | 静态模式，编译失败即 panic |
| 2 | `regexp.Compile` — 安全编译 | 返回 `(regexp, error)`，动态模式用 |
| 3 | `MatchString` — 整串验证 | 只返回 bool |
| 4 | 锚定 vs 非锚定模式 | `^...$` 只能验证，不能提取 |
| 5 | `FindAllString` — 提取所有匹配 | 返回 `[]string` |
| 6 | `FindAllStringSubmatch` — 捕获组 | 返回 `[][]string`，含分组 |
| 7 | `ReplaceAllString` + `$n` — 替换 | 用 `$1`/`$2` 引用捕获组 |
| 8 | `Split` — 正则分割 | 按模式切分字符串 |
| 9 | RE2 不支持前瞻 `(?=)` | 用多个模式组合或捕获组替代 |
| 10 | `(?i)` 大小写不敏感 | 内联标志 |
| 11 | 贪婪 vs 非贪婪 `.*` / `.*?` | 影响匹配范围 |
| 12 | `(?P<name>)` 命名捕获组 | `SubexpNames()` 取组名 |
| 13 | 日志/HTML/配置解析 | 捕获组提取结构化字段 |
| 14 | 敏感信息脱敏 | 多个正则串联替换 |
| 15 | 电话号码归一化 | 先删杂字符再重组格式 |
| 16 | 反向引用 `\1` 不可用 | 分词 + 相邻比较替代 |
| 17 | 编译一次复用 | `MustCompile` 放包级别或复用变量 |

---

## 一、基础模式匹配 — regex_basics.go

### 1. 编译模式与整串验证

```go
// 静态模式用 MustCompile（编译失败直接 panic，适合硬编码模式）
emailPattern := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
phonePattern := regexp.MustCompile(`\d{3}-\d{3}-\d{4}`)

// MatchString 只判断"是否匹配"，返回 bool
for _, s := range testStrings {
    isEmail := emailPattern.MatchString(s)
    isPhone := phonePattern.MatchString(s)
    fmt.Printf("'%s' - Email: %t, Phone: %t\n", s, isEmail, isPhone)
}
```

**执行结果**：

```
=== Basic Pattern Matching ===
Testing email and phone patterns:
'john@example.com' - Email: true, Phone: false
'invalid-email' - Email: false, Phone: false
'555-123-4567' - Email: false, Phone: true
'not-a-phone' - Email: false, Phone: false
'alice@test.org' - Email: true, Phone: false
'123-456-7890' - Email: false, Phone: true
```

**要点**：
- `MustCompile` 适合**字面量模式**——编译错误在开发期暴露
- `Compile` 返回 `(re, err)`，适合**运行时拼接**的模式
- `MatchString` 内部等价于 `re.FindStringIndex(s) != nil`

---

### 2. 锚定 vs 非锚定 — 验证与提取是两种模式

```go
text := "Contact us at info@company.com or call 555-123-4567. ..."

// ⚠️ 锚定模式 ^...$ 只匹配"整个字符串"，在长文本中什么都找不到
emails := emailPattern.FindAllString(text, -1)
fmt.Printf("Anchored pattern found: %v\n", emails)      // [] 空切片！

// 提取必须用非锚定模式（去掉 ^ 和 $）
emailExtractPattern := regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
emails = emailExtractPattern.FindAllString(text, -1)
fmt.Printf("Extracted emails: %v\n", emails)
```

**执行结果**：

```
=== Finding Matches ===
Anchored pattern found: []
Extracted emails: [info@company.com support@help.org]
Found phones: [555-123-4567 123-456-7890]
```

**要点**：
- `^...$` 锚定的模式**只能做整串验证**，`FindAllString` 会返回空
- 提取（extract）场景必须去锚，验证（validate）场景必须加锚
- `FindAllString(s, -1)` 的 `-1` 表示找全部；传 `n` 表示最多找 n 个

---

### 3. 捕获组 — FindAllStringSubmatch

```go
// 括号 () 定义捕获组
namePattern := regexp.MustCompile(`Name: (\w+) (\w+)`)
nameText := "Name: John Doe, Age: 30, Name: Jane Smith, Age: 25"

// 返回 [][]string：每个元素是 [完整匹配, 组1, 组2, ...]
matches := namePattern.FindAllStringSubmatch(nameText, -1)
for i, match := range matches {
    fmt.Printf("Match %d: Full='%s', First='%s', Last='%s'\n",
        i+1, match[0], match[1], match[2])
}
```

**执行结果**：

```
=== Submatches and Groups ===
Name matches:
Match 1: Full='Name: John Doe', First='John', Last='Doe'
Match 2: Full='Name: Jane Smith', First='Jane', Last='Smith'
```

**要点**：
- `match[0]` 永远是**完整匹配**，`match[1]` 起才是捕获组
- 单次匹配用 `FindStringSubmatch`（返回 `[]string`），多处匹配用 `FindAllStringSubmatch`
- 只想要分组结果时，可用 `FindAllStringSubmatchIndex` 或直接取 `match[n]`

---

### 4. 替换 — ReplaceAllString 与 `$n` 引用

```go
// 简单替换
pricePattern := regexp.MustCompile(`\$\d+\.\d{2}`)     // \$ 转义美元符
replaced := pricePattern.ReplaceAllString(original, "PRICE")

// 用 $1/$2/$3 引用捕获组，重排日期格式
datePattern := regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})`)
formattedDates := datePattern.ReplaceAllString(dateText, "$2/$3/$1")  // YYYY-MM-DD → MM/DD/YYYY
```

**执行结果**：

```
=== String Replacement ===
Original: The price is $10.99 and the tax is $1.50.
Replaced: The price is PRICE and the tax is PRICE.
Original dates: Today is 2023-12-25 and tomorrow is 2023-12-26.
Formatted dates: Today is 12/25/2023 and tomorrow is 12/26/2023.
```

**要点**：
- 替换串中 `$1`、`$2` 引用捕获组，`${name}` 引用命名组
- `$` 在**模式**中要转义为 `\$`（美元符字面量），在**替换串**中要写 `$$`
- `ReplaceAllString` 返回新字符串，原串不变

---

### 5. 正则分割 — Split

```go
sentence := "apple,banana;cherry:grape|orange"
separatorPattern := regexp.MustCompile(`[,;:|]`)        // 字符类匹配任一分隔符
fruits := separatorPattern.Split(sentence, -1)
```

**执行结果**：

```
=== Splitting with Regex ===
Original: apple,banana;cherry:grape|orange
Split fruits: [apple banana cherry grape orange]
```

**要点**：
- 比 `strings.Split` 强大——支持**多种分隔符**、正则模式
- 第二个参数 `-1` 表示全部分割；传 `n` 则最多分 n 段（最后一段含剩余全部）
- 固定单字符分割时 `strings.Split` 更快

---

### 6. 常用验证模式 + RE2 前瞻限制

```go
// ⚠️ RE2 不支持前瞻 (?=...)。经典密码规则"必须含小写+大写+数字"
// 无法写成单个前瞻模式——MustCompile 会直接 panic！
// 错误写法（panic: invalid or unsupported Perl syntax: `(?=`）：
// regexp.MustCompile(`^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)[a-zA-Z\d@$!%*?&]{8,}$`)

// ✅ 正确做法：基础模式 + 多个字符类检查组合
patterns := map[string]*regexp.Regexp{
    "username": regexp.MustCompile(`^[a-zA-Z0-9_]{3,20}$`),
    "password": regexp.MustCompile(`^[a-zA-Z\d@$!%*?&]{8,}$`),  // 长度+合法字符
    "url":      regexp.MustCompile(`^https?://[\w.-]+\.[a-zA-Z]{2,}(/.*)?$`),
    "zipcode":  regexp.MustCompile(`^\d{5}(-\d{4})?$`),
}

hasLower := regexp.MustCompile(`[a-z]`)   // 必含小写
hasUpper := regexp.MustCompile(`[A-Z]`)   // 必含大写
hasDigit := regexp.MustCompile(`\d`)      // 必含数字

valid := patterns["password"].MatchString(test) &&
    hasLower.MatchString(test) &&
    hasUpper.MatchString(test) &&
    hasDigit.MatchString(test)
```

**执行结果**：

```
Password validation:
  'password': false        ← 无大写、无数字
  'Password123': true
  'weak': false            ← 长度不足
  'StrongPass1!': true
  '12345678': false        ← 无小写、无大写
```

**要点**：
- **RE2 无前瞻/后顾**：`(?=)`、`(?!)`、`(?<=)`、`(?<!)` 全部不支持
- "必须包含某类字符"这类**多条件规则**，用多个简单模式组合是惯用写法
- 换取的好处：RE2 **线性时间**匹配，永不灾难性回溯（PCRE 的经典陷阱）

---

### 7. `(?i)` 大小写不敏感

```go
text2 := "Hello WORLD and hello universe"
casePattern := regexp.MustCompile(`(?i)hello`)         // 内联标志，放在模式开头
matches2 := casePattern.FindAllString(text2, -1)
```

**执行结果**：

```
=== Advanced Features ===
Case-insensitive 'hello' matches: [Hello hello]
```

**要点**：
- `(?i)` 是**内联标志**，影响其后的整个模式
- 等价写法：`regexp.MustCompile(`hello`, ...) ` 无此选项，Go 只能内联或用 `(?i)` 包裹局部
- 其他标志：`(?s)` 单行模式（`.` 匹配换行）、`(?m)` 多行模式、`(?U)` 贪婪交换

---

### 8. 贪婪 vs 非贪婪

```go
htmlText := "<div>content1</div><div>content2</div>"

// 贪婪：.* 尽可能多吃 → 整串是一个匹配
greedyPattern := regexp.MustCompile(`<div>.*</div>`)
greedyMatch := greedyPattern.FindString(htmlText)      // 整个字符串

// 非贪婪：.*? 尽量少吃 → 每个 div 单独匹配
nonGreedyPattern := regexp.MustCompile(`<div>.*?</div>`)
nonGreedyMatches := nonGreedyPattern.FindAllString(htmlText, -1)
```

**执行结果**：

```
HTML text: <div>content1</div><div>content2</div>
Greedy match: <div>content1</div><div>content2</div>
Non-greedy matches: [<div>content1</div> <div>content2</div>]
```

**要点**：
- `*` `+` `?` 默认贪婪；加 `?` 变非贪婪（`.*?` `.+?`）
- 解析 HTML/标签类成对结构时**必须用非贪婪**，否则首尾标签会吞掉中间内容
- 提取成对内容首选非贪婪 + 捕获组：`<div>(.*?)</div>`

---

## 二、结构化文本解析 — regex_parsing.go

### 9. 日志解析

```go
logPattern := regexp.MustCompile(`(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) \[(\w+)\] (.+)`)

matches := logPattern.FindStringSubmatch(entry)
if len(matches) >= 4 {
    timestamp := matches[1]   // 2023-12-25 10:30:45
    level := matches[2]       // INFO
    message := matches[3]     // User alice logged in from 192.168.1.100
}
```

**执行结果**：

```
Entry 1:
  Timestamp: 2023-12-25 10:30:45
  Level: INFO
  Message: User alice logged in from 192.168.1.100

Entry 2:
  Timestamp: 2023-12-25 10:31:02
  Level: ERROR
  Message: Failed to connect to database: connection timeout
...
```

**要点**：
- 三个捕获组把日志行拆成 timestamp / level / message
- `(.+)` 贪婪匹配剩余全部作为消息体
- `FindStringSubmatch` 匹配失败返回 `nil`，判断 `len(matches) >= 4` 防御

---

### 10. HTML/网页数据提取

```go
// 各类数据的提取模式（注意捕获组只包要提取的部分）
namePattern     := regexp.MustCompile(`<h2>([^<]+)</h2>`)
emailPattern    := regexp.MustCompile(`([a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,})`)
phonePattern    := regexp.MustCompile(`(\+1-\d{3}-\d{3}-\d{4})`)
urlPattern      := regexp.MustCompile(`href="([^"]+)"`)
locationPattern := regexp.MustCompile(`<span class="location">([^<]+)</span>`)

// 提取并只取分组值
names := namePattern.FindAllStringSubmatch(htmlContent, -1)
for _, match := range names {
    namesList = append(namesList, match[1])    // 只要组 1
}
```

**执行结果**：

```
Extracting web data:
Names found: [John Doe Jane Smith]
Emails found: [john.doe@example.com jane.smith@company.org]
Phones found: [+1-555-123-4567 +1-555-987-6543]
URLs found: [https://github.com/johndoe https://linkedin.com/in/janesmith]
Locations found: [San Francisco, CA New York, NY]
```

**要点**：
- `[^<]+` / `[^"]+` 用**否定字符类**匹配到边界为止，比 `.*` 更精确
- `href="([^"]+)"` 提取属性值是通用套路：引号内非引号字符
- 正则解析 HTML 只适合**简单固定结构**；复杂 HTML 用 `golang.org/x/net/html`

---

### 11. CSV 解析（及其陷阱）

```go
csvPattern := regexp.MustCompile(`"([^"]*(?:""[^"]*)*)"|([^,]+)`)

matches := csvPattern.FindAllStringSubmatch(line, -1)
for _, match := range matches {
    if match[1] != "" {
        fields = append(fields, match[1])   // 带引号字段
    } else {
        fields = append(fields, match[2])   // 无引号字段
    }
}
```

**执行结果**：

```
Line 1: Found 4 fields
  Field 1: Product Name
  ...
Line 3: Found 5 fields
  Field 1: Book: \
  Field 2: Go Programming\
  ...
```

**要点**：
- 模式思路：`"..."` 带引号字段（内含 `""` 转义引号）**或** `[^,]+` 普通字段
- **陷阱**：含转义引号的字段（Line 3 的 `"Book: \"Go Programming\""`）解析出错了——正则解析 CSV 天然脆弱
- **生产环境用 `encoding/csv` 标准库**，它正确处理引号、转义、多行字段

---

### 12. 配置文件解析

```go
configPattern := regexp.MustCompile(`^\s*([a-zA-Z0-9_.]+)\s*=\s*(.+)\s*$`)

for _, line := range configLines {
    line = strings.TrimSpace(line)
    // 跳过注释和空行
    if line == "" || strings.HasPrefix(line, "#") {
        continue
    }
    matches := configPattern.FindStringSubmatch(line)
    if len(matches) >= 3 {
        key, value := matches[1], strings.Trim(matches[2], `"`)
        config[key] = value
    }
}
```

**执行结果**：

```
Config: db.host = localhost
Config: db.port = 5432
Config: db.username = admin
Config: db.password = secret123
Config: server.port = 8080
...
Parsed 9 configuration items
```

**要点**：
- 正则做**粗筛**（key = value 结构），`strings` 做精修（Trim 引号、空格）
- `\s*` 容忍键值两端的任意空白
- 复杂配置（INI/TOML/YAML）用专门解析库，正则只适合简单 `key=value` 格式

---

### 13. 敏感信息脱敏

```go
masked := sourceText
masked = emailMask.ReplaceAllString(masked, "***@***.***")  // 邮箱
masked = phoneMask.ReplaceAllString(masked, "***-****")     // 电话
masked = idMask.ReplaceAllString(masked, "ID ****")         // ID
```

**执行结果**：

```
Original: The user john.doe@email.com has ID 12345 and phone 555-0123.
Masked: The user ***@***.*** has ID **** and phone ***-****.
```

**要点**：
- 多个正则**串联替换**，每个负责一类敏感数据
- 日志脱敏的典型流水线：邮箱 → 电话 → 身份证 → 银行卡，依次 Replace
- `\bID \d+` 中 `\b` 是词边界，防止误匹配（如 "VALID 123"）

---

## 三、高级应用 — regex_advanced.go

### 14. 命名捕获组 — `(?P<name>)` + SubexpNames

```go
// (?P<name>...) 定义命名组
logRegex, _ := regexp.Compile(
    `(?P<timestamp>\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) (?P<level>\w+): (?P<message>.+)`)

matches := logRegex.FindStringSubmatch(line)
result := make(map[string]string)
names := logRegex.SubexpNames()          // ["", "timestamp", "level", "message"]
for i, name := range names {
    if i != 0 && name != "" {            // 跳过组 0（完整匹配）和未命名组
        result[name] = matches[i]
    }
}
fmt.Printf("Timestamp: %s, Level: %s, Message: %s\n",
    result["timestamp"], result["level"], result["message"])
```

**执行结果**：

```
Parsed log entries:
  Timestamp: 2023-08-06 14:30:25, Level: ERROR, Message: Failed to connect to database
  Timestamp: 2023-08-06 14:35:12, Level: WARN, Message: High memory usage detected (85%)
  ...
```

**要点**：
- `(?P<name>...)` 是 Go 支持**命名组**的语法（沿用 PCRE 风格，`P` 不可省）
- `SubexpNames()` 返回所有组名，**索引 0 恒为空串**（对应完整匹配）
- 命名组让解析代码自文档化，避免 `matches[3]` 这种魔法数字

---

### 15. 电话号码归一化

```go
// 匹配多种电话格式：(\+?1[-.\s]?)?\(?([0-9]{3})\)?[-.\s]?([0-9]{3})[-.\s]?([0-9]{4})
phoneMatches := phoneRegex.FindAllStringSubmatch(sampleText, -1)
for _, match := range phoneMatches {
    normalized := normalizePhoneNumber(match[0])
}

func normalizePhoneNumber(phone string) string {
    // 第一步：删掉所有非数字非+字符
    digitRegex, _ := regexp.Compile(`[^\d+]`)
    normalized := digitRegex.ReplaceAllString(phone, "")

    // 第二步：按位数重组标准格式
    if len(normalized) == 10 {
        return fmt.Sprintf("(%s) %s-%s", normalized[:3], normalized[3:6], normalized[6:])
    } else if len(normalized) == 11 && strings.HasPrefix(normalized, "1") {
        return fmt.Sprintf("1-(%s) %s-%s", normalized[1:4], normalized[4:7], normalized[7:])
    }
    return normalized
}
```

**执行结果**：

```
Found 3 phone numbers:
  1. Original: (555) 123-4567
      Normalized: (555) 123-4567
  2. Original: +1-555-987-6543
      Normalized: +15559876543
  3. Original: 555.456.7890
      Normalized: (555) 456-7890
```

**要点**：
- 归一化两步走：**先破坏**（`[^\d+]` 删杂字符）→ **再重建**（按位数切片重组）
- `[-.\s]?` 容忍 `-`、`.`、空格三种分隔符，`\(?\)?` 容忍括号
- 正则做格式识别，`fmt.Sprintf` + 切片做格式输出——各司其职

---

### 16. URL 组件解析

```go
urlRegex, _ := regexp.Compile(`(https?|ftp)://([^/\s]+)(/[^\s]*)?`)

urls := urlRegex.FindAllString(sampleText, -1)
for _, url := range urls {
    matches := urlRegex.FindStringSubmatch(url)
    protocol := matches[1]   // https / http / ftp
    domain := matches[2]     // www.example.com（含端口）
    path := matches[3]       // /api/v1/users?id=123&active=true
}
```

**执行结果**：

```
Found 3 URLs:
  1. https://www.example.com/api/v1/users?id=123&active=true
      Protocol: https, Domain: www.example.com, Path: /api/v1/users?id=123&active=true
  2. http://localhost:8080/health
      Protocol: http, Domain: localhost:8080, Path: /health
  3. ftp://files.company.com/documents/report.pdf
      Protocol: ftp, Domain: files.company.com, Path: /documents/report.pdf
```

**要点**：
- 三段式拆解：协议 `(https?|ftp)` → 域名 `([^/\s]+)` → 路径 `(/[^\s]*)?`
- `[^/\s]+` = 非斜杠非空白，正好吃掉域名+端口
- 严格 URL 解析用 `net/url.Parse`，正则版适合从自然文本中**先抠出 URL**

---

### 17. 前瞻的替代方案 — 捕获组

```go
// ⚠️ 原模式 \b[A-Z][a-z]*\b(?=[.,:;!?]) 用前瞻断言，RE2 编译失败：
//    error parsing regexp: invalid or unsupported Perl syntax: `(?=`
// ✅ 替代：把标点放进模式，用捕获组只取单词部分
capitalWordRegex, _ := regexp.Compile(`\b([A-Z][a-z]*)[.,:;!?]`)

capitalWordMatches := capitalWordRegex.FindAllStringSubmatch(sampleText, -1)
for _, m := range capitalWordMatches {
    capitalWords = append(capitalWords, m[1])    // 组 1 = 不含标点的单词
}
```

**执行结果**：

```
Capitalized words before punctuation: [Information Hello World Name Age Email]
```

**要点**：
- RE2 无前瞻 → 把"后面跟着"的条件**并进模式**，再用捕获组**排除不想要的部分**
- 匹配含标点，但取 `m[1]` 只有单词——效果等价于前瞻
- 如果需要保持原文本不变，可配合 `FindAllStringSubmatchIndex` 拿位置切片

---

### 18. 反向引用的替代方案 — 分词比对

```go
// ⚠️ 原模式 \b(\w+)\s+\1\b 用反向引用找重复词，RE2 不支持 \1
// ✅ 替代：先分词，再比较相邻单词
testText := "This is is a test test with with repeated repeated words words."
wordRegex := regexp.MustCompile(`\w+`)
words := wordRegex.FindAllString(testText, -1)
repeatedWords := make([]string, 0)
for i := 1; i < len(words); i++ {
    if words[i] == words[i-1] {
        repeatedWords = append(repeatedWords, words[i])
    }
}
```

**执行结果**：

```
Repeated words in test text: [is test with repeated words]
```

**要点**：
- RE2 **无反向引用**（`\1` 引用前面捕获组），这是与 PCRE 的最大差距之一
- "找重复/回文/配对"类需求 → 分词（tokenize）+ 普通 Go 代码处理
- 权衡：失去反向引用换来**线性时间保证**——长文本永不超时

---

### 19. 话题标签与提及提取

```go
socialText := "Check out this #golang tutorial! Thanks @john_doe for the help. ..."

hashtagRegex, _ := regexp.Compile(`#\w+`)     // # 开头接单词字符
mentionRegex, _ := regexp.Compile(`@\w+`)     // @ 开头接单词字符

hashtags := hashtagRegex.FindAllString(socialText, -1)
mentions := mentionRegex.FindAllString(socialText, -1)
```

**执行结果**：

```
Hashtags: [#golang #programming #learning]
Mentions: [@john_doe]
```

**要点**：
- `#\w+` / `@\w+` 是社交媒体提取的最小可用模式
- 注意 `@\w+` 也会误匹配邮箱中的 `@company`——实际应用要先排除邮箱场景（如 `(?<!\S)@\w+` 不可用时，用 `\s@` 或先删邮箱）

---

### 20. 性能：编译一次 + 复用

```go
// 大文本测试（sampleText 重复 1000 次）
largeText := strings.Repeat(sampleText, 1000)

// 预编译的 regex（复用同一 *Regexp）
start := time.Now()
matches := emailRegex.FindAllString(largeText, -1)
elapsed := time.Since(start)
fmt.Printf("Compiled regex found %d matches in %v\n", len(matches), elapsed)

// 对照：纯字符串操作
start = time.Now()
count := strings.Count(largeText, "@")
fmt.Printf("String count found %d '@' characters in %v\n", count, time.Since(start))
```

**执行结果**：

```
=== Performance Testing ===
Compiled regex found 4000 matches in 31.4443ms
String count found 4000 '@' characters in 0s
```

**要点**：
- **`MustCompile` 提升到包级别**或函数外复用——每次调用都编译是常见性能坑
- 简单计数（`strings.Count`）比正则快几个数量级——**能用字符串函数就不用正则**
- RE2 线性时间：文本再长也不会像 PCRE 那样指数爆炸

---

### 21. 验证函数封装

```go
func isValidEmail(email string) bool {
    emailRegex, _ := regexp.Compile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
    return emailRegex.MatchString(email)
}
```

**执行结果**：

```
=== Custom Validation Functions ===
Input: john.doe@example.com      Email: true  Phone: false URL: false
Input: invalid-email             Email: false Phone: false URL: false
Input: (555) 123-4567            Email: false Phone: true  URL: false
Input: 555-invalid               Email: false Phone: false URL: false
Input: https://www.example.com   Email: false Phone: false URL: true
Input: not-a-url                 Email: false Phone: false URL: false
```

**要点**：
- 验证函数应使用**非锚定提取版**模式做提取、**锚定版**做验证——本例中提取版 `emailRegex.FindAllString` 也把 `john@example.com` 从代码片段中抠了出来
- 生产代码中把 `regexp` 提到**包级变量**避免重复编译：

```go
var emailRe = regexp.MustCompile(`^...$`)   // 包级，进程内只编译一次
func isValidEmail(s string) bool { return emailRe.MatchString(s) }
```

---

## 关键对比

### regexp 核心 API 速查

| 方法 | 返回 | 用途 |
|------|------|------|
| `MatchString(s)` | `bool` | 整串是否匹配（验证） |
| `FindString(s)` | `string` | 第一个匹配 |
| `FindAllString(s, n)` | `[]string` | 所有匹配（n=-1 全部） |
| `FindStringSubmatch(s)` | `[]string` | 第一个匹配 + 各分组 |
| `FindAllStringSubmatch(s, n)` | `[][]string` | 所有匹配 + 各分组 |
| `FindStringIndex(s)` | `[]int` | 匹配的起止位置 |
| `ReplaceAllString(s, repl)` | `string` | 替换全部（`$n` 引用组） |
| `Split(s, n)` | `[]string` | 按匹配分割 |
| `SubexpNames()` | `[]string` | 命名组名字列表 |

### RE2 vs PCRE 特性对比

| 特性 | Go (RE2) | PCRE/Perl |
|------|----------|-----------|
| 前瞻 `(?=)` / `(?!)` | ❌ 不支持 | ✅ |
| 后顾 `(?<=)` / `(?<!)` | ❌ 不支持 | ✅ |
| 反向引用 `\1` | ❌ 不支持 | ✅ |
| 命名组 `(?P<name>)` | ✅ | ✅ |
| 非贪婪 `.*?` | ✅ | ✅ |
| 内联标志 `(?i)` `(?s)` `(?m)` | ✅ | ✅ |
| Unicode 类 `\p{L}` | ✅ | ✅ |
| 匹配时间 | **线性**（保证） | 可能指数回溯 |

### 贪婪 vs 非贪婪

| 模式 | 输入 | 匹配结果 |
|------|------|---------|
| `<div>.*</div>` | `<div>A</div><div>B</div>` | 整串（一次吞掉） |
| `<div>.*?</div>` | `<div>A</div><div>B</div>` | `<div>A</div>` 和 `<div>B</div>` |
| `\d+` | `12345` | `12345`（全吃） |
| `\d+?` | `12345` | `1`（只吃一个） |

### 验证 vs 提取模式设计

| 场景 | 模式形态 | 方法 |
|------|---------|------|
| 整串验证 | `^pattern$`（必须加锚） | `MatchString` |
| 文本内提取 | `pattern`（必须去锚） | `FindAllString` |
| 结构化提取 | `label (group1) (group2)` | `FindAllStringSubmatch` |
| 格式重排 | 捕获组 + `$1$2$3` | `ReplaceAllString` |

---

## 完整可运行代码

### regex_basics.go

```go
// regex_basics.go - SOLUTION
package main

import (
	"fmt"
	"regexp"
	"strings"
)

func main() {
	fmt.Println("=== Basic Pattern Matching ===")

	emailPattern := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	phonePattern := regexp.MustCompile(`\d{3}-\d{3}-\d{4}`)

	testStrings := []string{
		"john@example.com", "invalid-email", "555-123-4567",
		"not-a-phone", "alice@test.org", "123-456-7890",
	}

	for _, s := range testStrings {
		fmt.Printf("'%s' - Email: %t, Phone: %t\n",
			s, emailPattern.MatchString(s), phonePattern.MatchString(s))
	}

	fmt.Println("\n=== Finding Matches ===")

	text := "Contact us at info@company.com or call 555-123-4567. You can also email support@help.org or call 123-456-7890."

	// ⚠️ 锚定模式只能整串验证，长文本中提取为空
	emails := emailPattern.FindAllString(text, -1)
	fmt.Printf("Anchored pattern found: %v\n", emails)

	// 非锚定模式用于提取
	emailExtractPattern := regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	emails = emailExtractPattern.FindAllString(text, -1)
	fmt.Printf("Extracted emails: %v\n", emails)

	phones := phonePattern.FindAllString(text, -1)
	fmt.Printf("Found phones: %v\n", phones)

	fmt.Println("\n=== Submatches and Groups ===")

	namePattern := regexp.MustCompile(`Name: (\w+) (\w+)`)
	nameText := "Name: John Doe, Age: 30, Name: Jane Smith, Age: 25"

	matches := namePattern.FindAllStringSubmatch(nameText, -1)
	for i, match := range matches {
		fmt.Printf("Match %d: Full='%s', First='%s', Last='%s'\n",
			i+1, match[0], match[1], match[2])
	}

	fmt.Println("\n=== String Replacement ===")

	original := "The price is $10.99 and the tax is $1.50."
	pricePattern := regexp.MustCompile(`\$\d+\.\d{2}`)
	fmt.Printf("Replaced: %s\n", pricePattern.ReplaceAllString(original, "PRICE"))

	dateText := "Today is 2023-12-25 and tomorrow is 2023-12-26."
	datePattern := regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})`)
	fmt.Printf("Formatted dates: %s\n",
		datePattern.ReplaceAllString(dateText, "$2/$3/$1"))

	fmt.Println("\n=== Splitting with Regex ===")

	sentence := "apple,banana;cherry:grape|orange"
	separatorPattern := regexp.MustCompile(`[,;:|]`)
	fmt.Printf("Split fruits: %v\n", separatorPattern.Split(sentence, -1))

	fmt.Println("\n=== Validation Examples ===")

	// ⚠️ RE2 不支持前瞻 (?=...)，密码多规则用模式组合实现
	patterns := map[string]*regexp.Regexp{
		"username": regexp.MustCompile(`^[a-zA-Z0-9_]{3,20}$`),
		"password": regexp.MustCompile(`^[a-zA-Z\d@$!%*?&]{8,}$`),
		"url":      regexp.MustCompile(`^https?://[\w.-]+\.[a-zA-Z]{2,}(/.*)?$`),
		"zipcode":  regexp.MustCompile(`^\d{5}(-\d{4})?$`),
	}

	hasLower := regexp.MustCompile(`[a-z]`)
	hasUpper := regexp.MustCompile(`[A-Z]`)
	hasDigit := regexp.MustCompile(`\d`)

	testData := map[string][]string{
		"username": {"john_doe", "a", "user123", "invalid-user", "toolongusername123456"},
		"password": {"password", "Password123", "weak", "StrongPass1!", "12345678"},
		"url":      {"https://example.com", "http://test.org/path", "invalid-url", "ftp://files.com"},
		"zipcode":  {"12345", "12345-6789", "1234", "12345-67890", "abcde"},
	}

	for patternName, pattern := range patterns {
		fmt.Printf("\n%s validation:\n", strings.Title(patternName))
		for _, test := range testData[patternName] {
			valid := pattern.MatchString(test)
			if patternName == "password" && valid {
				valid = hasLower.MatchString(test) &&
					hasUpper.MatchString(test) &&
					hasDigit.MatchString(test)
			}
			fmt.Printf("  '%s': %t\n", test, valid)
		}
	}

	fmt.Println("\n=== Advanced Features ===")

	text2 := "Hello WORLD and hello universe"
	casePattern := regexp.MustCompile(`(?i)hello`)
	fmt.Printf("Case-insensitive 'hello' matches: %v\n",
		casePattern.FindAllString(text2, -1))

	htmlText := "<div>content1</div><div>content2</div>"
	greedyPattern := regexp.MustCompile(`<div>.*</div>`)
	nonGreedyPattern := regexp.MustCompile(`<div>.*?</div>`)

	fmt.Printf("Greedy match: %s\n", greedyPattern.FindString(htmlText))
	fmt.Printf("Non-greedy matches: %v\n", nonGreedyPattern.FindAllString(htmlText, -1))
}
```

### regex_parsing.go

```go
// regex_parsing.go - SOLUTION
package main

import (
	"fmt"
	"regexp"
	"strings"
)

func main() {
	fmt.Println("=== Advanced Regex Parsing ===")

	fmt.Println("\n=== Log File Parsing ===")

	logEntries := []string{
		"2023-12-25 10:30:45 [INFO] User alice logged in from 192.168.1.100",
		"2023-12-25 10:31:02 [ERROR] Failed to connect to database: connection timeout",
		"2023-12-25 10:31:15 [WARN] High memory usage detected: 85%",
		"2023-12-25 10:32:00 [INFO] User bob performed action: purchase_item",
		"2023-12-25 10:32:30 [DEBUG] Cache miss for key: user_preferences_123",
	}

	logPattern := regexp.MustCompile(`(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) \[(\w+)\] (.+)`)

	for i, entry := range logEntries {
		matches := logPattern.FindStringSubmatch(entry)
		if len(matches) >= 4 {
			fmt.Printf("Entry %d:\n", i+1)
			fmt.Printf("  Timestamp: %s\n", matches[1])
			fmt.Printf("  Level: %s\n", matches[2])
			fmt.Printf("  Message: %s\n", matches[3])
		}
	}

	fmt.Println("=== Web Data Extraction ===")

	htmlContent := `
	<div class="user-profile">
		<h2>John Doe</h2>
		<p>Email: john.doe@example.com</p>
		<p>Phone: +1-555-123-4567</p>
		<a href="https://github.com/johndoe">GitHub Profile</a>
		<span class="location">San Francisco, CA</span>
	</div>
	<div class="user-profile">
		<h2>Jane Smith</h2>
		<p>Email: jane.smith@company.org</p>
		<p>Phone: +1-555-987-6543</p>
		<a href="https://linkedin.com/in/janesmith">LinkedIn Profile</a>
		<span class="location">New York, NY</span>
	</div>
	`

	namePattern := regexp.MustCompile(`<h2>([^<]+)</h2>`)
	emailPattern := regexp.MustCompile(`([a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,})`)
	phonePattern := regexp.MustCompile(`(\+1-\d{3}-\d{3}-\d{4})`)
	urlPattern := regexp.MustCompile(`href="([^"]+)"`)
	locationPattern := regexp.MustCompile(`<span class="location">([^<]+)</span>`)

	extract := func(re *regexp.Regexp) []string {
		var result []string
		for _, m := range re.FindAllStringSubmatch(htmlContent, -1) {
			result = append(result, m[1])
		}
		return result
	}

	fmt.Printf("Names found: %v\n", extract(namePattern))
	fmt.Printf("Emails found: %v\n", extract(emailPattern))
	fmt.Printf("Phones found: %v\n", extract(phonePattern))
	fmt.Printf("URLs found: %v\n", extract(urlPattern))
	fmt.Printf("Locations found: %v\n", extract(locationPattern))

	fmt.Println("\n=== CSV Data Parsing ===")

	csvData := `"Product Name","Price","Description","Tags"
"Laptop Computer","$1,299.99","High-performance laptop with 16GB RAM","electronics,computer,portable"
"Book: \"Go Programming\"","$49.95","Learn Go programming language","books,programming,go"`

	csvPattern := regexp.MustCompile(`"([^"]*(?:""[^"]*)*)"|([^,]+)`)

	for i, line := range strings.Split(csvData, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		matches := csvPattern.FindAllStringSubmatch(line, -1)
		fields := make([]string, 0, len(matches))
		for _, match := range matches {
			if match[1] != "" {
				fields = append(fields, match[1])
			} else {
				fields = append(fields, match[2])
			}
		}
		fmt.Printf("Line %d: Found %d fields\n", i+1, len(fields))
	}

	fmt.Println("\n=== Configuration File Parsing ===")

	configData := `
	# Database configuration
	db.host = localhost
	db.port = 5432
	db.username = admin
	db.password = "secret123"
	server.port = 8080
	server.debug = true
	server.allowed_hosts = ["localhost", "127.0.0.1", "example.com"]
	features.enable_logging = true
	features.max_connections = 100
	`

	configPattern := regexp.MustCompile(`^\s*([a-zA-Z0-9_.]+)\s*=\s*(.+)\s*$`)

	config := make(map[string]string)
	for _, line := range strings.Split(configData, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		matches := configPattern.FindStringSubmatch(line)
		if len(matches) >= 3 {
			key := matches[1]
			value := strings.Trim(strings.TrimSpace(matches[2]), `"`)
			config[key] = value
			fmt.Printf("Config: %s = %s\n", key, value)
		}
	}
	fmt.Printf("\nParsed %d configuration items\n", len(config))

	fmt.Println("\n=== Text Transformation ===")

	sourceText := "The user john.doe@email.com has ID 12345 and phone 555-0123."
	emailMask := regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	phoneMask := regexp.MustCompile(`\d{3}-\d{4}`)
	idMask := regexp.MustCompile(`\bID \d+`)

	masked := sourceText
	masked = emailMask.ReplaceAllString(masked, "***@***.***")
	masked = phoneMask.ReplaceAllString(masked, "***-****")
	masked = idMask.ReplaceAllString(masked, "ID ****")
	fmt.Printf("Masked: %s\n", masked)
}
```

### regex_advanced.go

```go
// regex_advanced.go - SOLUTION
package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

func main() {
	fmt.Println("=== Advanced Regular Expressions ===")

	sampleText := `
		Contact Information:
		John Doe - john.doe@company.com - (555) 123-4567
		Jane Smith - jane.smith@example.org - +1-555-987-6543
		Bob Johnson - bob.johnson@test.net - 555.456.7890
		
		Log entries:
		2023-08-06 14:30:25 ERROR: Failed to connect to database
		2023-08-06 14:35:12 WARN: High memory usage detected (85%)
		2023-08-06 14:40:01 INFO: User login successful
		2023-08-06 14:45:33 DEBUG: Cache miss for key 'user_123'
		
		URLs:
		https://www.example.com/api/v1/users?id=123&active=true
		http://localhost:8080/health
		ftp://files.company.com/documents/report.pdf
		
		Code snippets:
		func main() { fmt.Println("Hello, World!") }
		var user = User{Name: "John", Age: 30, Email: "john@example.com"}
		if err != nil { return fmt.Errorf("failed: %w", err) }
	`

	fmt.Println("=== Email Extraction and Validation ===")

	emailRegex, err := regexp.Compile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	if err != nil {
		fmt.Printf("Email regex compile error: %v\n", err)
		return
	}

	emails := emailRegex.FindAllString(sampleText, -1)
	fmt.Printf("Found %d emails:\n", len(emails))
	for i, email := range emails {
		fmt.Printf("  %d. %s (valid: %t)\n", i+1, email, emailRegex.MatchString(email))
	}

	fmt.Println("\n=== Phone Number Processing ===")

	phoneRegex, err := regexp.Compile(`(\+?1[-.\s]?)?\(?([0-9]{3})\)?[-.\s]?([0-9]{3})[-.\s]?([0-9]{4})`)
	if err != nil {
		fmt.Printf("Phone regex compile error: %v\n", err)
		return
	}

	phoneMatches := phoneRegex.FindAllStringSubmatch(sampleText, -1)
	fmt.Printf("Found %d phone numbers:\n", len(phoneMatches))
	for i, match := range phoneMatches {
		fmt.Printf("  %d. Original: %s\n", i+1, match[0])
		fmt.Printf("      Normalized: %s\n", normalizePhoneNumber(match[0]))
	}

	fmt.Println("\n=== Log Entry Parsing ===")

	// 命名捕获组 (?P<name>...)
	logRegex, err := regexp.Compile(
		`(?P<timestamp>\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) (?P<level>\w+): (?P<message>.+)`)
	if err != nil {
		fmt.Printf("Log regex compile error: %v\n", err)
		return
	}

	for _, line := range strings.Split(sampleText, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !logRegex.MatchString(line) {
			continue
		}
		matches := logRegex.FindStringSubmatch(line)
		result := make(map[string]string)
		for i, name := range logRegex.SubexpNames() {
			if i != 0 && name != "" {
				result[name] = matches[i]
			}
		}
		fmt.Printf("  Timestamp: %s, Level: %s, Message: %s\n",
			result["timestamp"], result["level"], result["message"])
	}

	fmt.Println("\n=== URL Analysis ===")

	urlRegex, err := regexp.Compile(`(https?|ftp)://([^/\s]+)(/[^\s]*)?`)
	if err != nil {
		fmt.Printf("URL regex compile error: %v\n", err)
		return
	}

	urls := urlRegex.FindAllString(sampleText, -1)
	fmt.Printf("Found %d URLs:\n", len(urls))
	for i, url := range urls {
		fmt.Printf("  %d. %s\n", i+1, url)
		matches := urlRegex.FindStringSubmatch(url)
		if len(matches) >= 4 {
			fmt.Printf("      Protocol: %s, Domain: %s, Path: %s\n",
				matches[1], matches[2], matches[3])
		}
	}

	fmt.Println("\n=== Code Pattern Matching ===")

	funcRegex, _ := regexp.Compile(`func\s+\w+\s*\([^)]*\)\s*\{[^}]*\}`)
	for i, fn := range funcRegex.FindAllString(sampleText, -1) {
		fmt.Printf("  function %d: %s\n", i+1, fn)
	}

	varRegex, _ := regexp.Compile(`var\s+\w+\s*=\s*[^;\n]+`)
	for i, v := range varRegex.FindAllString(sampleText, -1) {
		fmt.Printf("  variable %d: %s\n", i+1, v)
	}

	fmt.Println("\n=== Text Replacement and Cleaning ===")

	redactedText := sampleText
	redactedText = emailRegex.ReplaceAllString(redactedText, "[EMAIL]")
	redactedText = phoneRegex.ReplaceAllString(redactedText, "[PHONE]")
	redactedText = urlRegex.ReplaceAllString(redactedText, "[URL]")
	fmt.Println("Redacted text:")
	fmt.Println(redactedText)

	fmt.Println("\n=== Advanced Pattern Matching ===")

	// ⚠️ RE2 无前瞻：原模式 `\b[A-Z][a-z]*\b(?=[.,:;!?])` 编译失败
	// ✅ 替代：标点并进模式 + 捕获组只取单词
	capitalWordRegex, err := regexp.Compile(`\b([A-Z][a-z]*)[.,:;!?]`)
	if err != nil {
		fmt.Printf("Capital word regex compile error: %v\n", err)
		return
	}
	capitalWords := make([]string, 0)
	for _, m := range capitalWordRegex.FindAllStringSubmatch(sampleText, -1) {
		capitalWords = append(capitalWords, m[1])
	}
	fmt.Printf("Capitalized words before punctuation: %v\n", capitalWords)

	// ⚠️ RE2 无反向引用：原模式 `\b(\w+)\s+\1\b` 编译失败
	// ✅ 替代：分词 + 相邻比较
	testText := "This is is a test test with with repeated repeated words words."
	wordRegex := regexp.MustCompile(`\w+`)
	words := wordRegex.FindAllString(testText, -1)
	repeatedWords := make([]string, 0)
	for i := 1; i < len(words); i++ {
		if words[i] == words[i-1] {
			repeatedWords = append(repeatedWords, words[i])
		}
	}
	fmt.Printf("Repeated words in test text: %v\n", repeatedWords)

	socialText := "Check out this #golang tutorial! Thanks @john_doe for the help. #programming #learning"
	hashtagRegex, _ := regexp.Compile(`#\w+`)
	mentionRegex, _ := regexp.Compile(`@\w+`)
	fmt.Printf("Hashtags: %v\n", hashtagRegex.FindAllString(socialText, -1))
	fmt.Printf("Mentions: %v\n", mentionRegex.FindAllString(socialText, -1))

	fmt.Println("\n=== Performance Testing ===")

	largeText := strings.Repeat(sampleText, 1000)

	start := time.Now()
	matches := emailRegex.FindAllString(largeText, -1)
	fmt.Printf("Compiled regex found %d matches in %v\n", len(matches), time.Since(start))

	start = time.Now()
	count := strings.Count(largeText, "@")
	fmt.Printf("String count found %d '@' characters in %v\n", count, time.Since(start))

	fmt.Println("\n=== Custom Validation Functions ===")

	testInputs := []string{
		"john.doe@example.com", "invalid-email", "(555) 123-4567",
		"555-invalid", "https://www.example.com", "not-a-url",
	}
	for _, input := range testInputs {
		fmt.Printf("Input: %-25s Email: %-5t Phone: %-5t URL: %t\n",
			input, isValidEmail(input), isValidPhone(input), isValidURL(input))
	}
}

func normalizePhoneNumber(phone string) string {
	digitRegex, _ := regexp.Compile(`[^\d+]`)
	normalized := digitRegex.ReplaceAllString(phone, "")

	if len(normalized) == 10 {
		return fmt.Sprintf("(%s) %s-%s", normalized[:3], normalized[3:6], normalized[6:])
	} else if len(normalized) == 11 && strings.HasPrefix(normalized, "1") {
		return fmt.Sprintf("1-(%s) %s-%s", normalized[1:4], normalized[4:7], normalized[7:])
	}
	return normalized
}

func isValidEmail(email string) bool {
	emailRegex, _ := regexp.Compile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func isValidPhone(phone string) bool {
	phoneRegex, _ := regexp.Compile(`^(\+?1[-.\s]?)?\(?([0-9]{3})\)?[-.\s]?([0-9]{3})[-.\s]?([0-9]{4})$`)
	return phoneRegex.MatchString(phone)
}

func isValidURL(url string) bool {
	urlRegex, _ := regexp.Compile(`^(https?|ftp)://[^\s/$.?#].[^\s]*$`)
	return urlRegex.MatchString(url)
}
```

---

## 运行方式

```bash
cd solutions/18_regex

# 基础：验证/提取/替换/分割/贪婪
go run regex_basics.go

# 解析：日志/HTML/CSV/配置文件/脱敏
go run regex_parsing.go

# 高级：命名组/归一化/URL解析/性能测试
go run regex_advanced.go
```

> **修复 1**：原 `regex_basics.go` 的密码模式 `^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)...` 含前瞻断言，RE2 不支持，`MustCompile` 直接 **panic**。已改为"基础模式（长度+合法字符）+ 三个字符类检查组合"，这也是 Go 中表达"必须包含某类字符"的惯用法。
>
> **修复 2**：原 `regex_basics.go` 用**锚定**邮箱模式 `^...$` 调 `FindAllString` 提取，结果恒为空切片（锚定模式只能整串验证）。已补充非锚定提取版并保留空结果演示。
>
> **修复 3**：原 `regex_advanced.go` 有两处 RE2 不支持的语法：`\b[A-Z][a-z]*\b(?=[.,:;!?])`（前瞻）和 `\b(\w+)\s+\1\b`（反向引用）。前者导致编译失败后 `return`，**后面 3 个章节全部跳过**。已分别改为"捕获组排除标点"和"分词+相邻比较"。

---

## 核心要点回顾

1. **RE2 引擎三大不支持**：前瞻 `(?=)`、后顾 `(?<=)`、反向引用 `\1`——遇到编译即报错 `invalid or unsupported Perl syntax`。换来的是**线性时间匹配保证**，长文本永不灾难性回溯。
2. **前瞻的替代**：把"后面跟着 X"的条件并进模式（`word[.,:;!?]`），再用**捕获组**只取需要的部分。
3. **反向引用的替代**：分词（`\w+` 提取所有词）+ 普通 Go 循环比对相邻元素。
4. **锚定 vs 非锚定**：`^...$` 只能整串验证（配 `MatchString`）；提取（`FindAllString`）必须去锚。这是最常见的正则 bug 之一。
5. **`MustCompile` vs `Compile`**：字面量模式用前者（错误在开发期暴露）；运行时拼接的模式用后者并处理 error。
6. **编译一次，处处复用**：把 `regexp` 提到包级变量，函数内反复 `Compile` 是性能大坑。
7. **捕获组**：`match[0]` 是完整匹配，`match[n]` 才是分组；命名组 `(?P<name>)` + `SubexpNames()` 消除魔法数字。
8. **替换引用分组**：替换串里用 `$1`/`$2`；模式里匹配字面量 `$` 要写 `\$`，替换串里字面量 `$` 要写 `$$`。
9. **贪婪 vs 非贪婪**：`.*` 尽量多吃，`.*?` 尽量少吃；解析成对标签（HTML/XML）必须用非贪婪。
10. **否定字符类优于点号**：`[^<]+`、`[^"]+` 匹配到边界即停，比 `.*` 精确且安全。
11. **归一化套路**：先破坏（`[^\d+]` 删所有杂字符）再重建（按位数切片 + `Sprintf` 重组）。
12. **脱敏流水线**：多个正则串联 `ReplaceAllString`，邮箱 → 电话 → ID 依次替换。
13. **能用字符串函数就别用正则**：`strings.Count` 比正则快几个数量级（示例中 0s vs 31ms）。
14. **正则解析 CSV 是陷阱**：引号内转义引号（`""`）等边界情况极易出错，生产环境用 `encoding/csv`。
15. **复杂结构化数据用专门解析器**：HTML 用 `x/net/html`，URL 用 `net/url`，配置用专门库——正则只适合"从自然文本里抠东西"和简单固定格式。
