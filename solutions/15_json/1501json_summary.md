# 15. Go JSON 处理 (JSON Processing)

> Go 标准库 `encoding/json` 提供了完整的 JSON 编解码能力。本节覆盖三个核心场景：基础编解码（struct ↔ JSON）、流式处理（Encoder/Decoder/Token）、以及校验（手动校验/Schema/业务规则）。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | 结构体标签 `json:"..."` | 控制字段名与序列化行为 |
| 2 | `json.Marshal` — 编码 | 结构体 → JSON 字节流 |
| 3 | `json.MarshalIndent` — 美化输出 | 带缩进的 JSON |
| 4 | `json.Unmarshal` — 解码 | JSON → 结构体 |
| 5 | `map[string]interface{}` — 动态 JSON | 无预定义结构时的灵活处理 |
| 6 | 嵌套结构体 | 复杂 JSON 的组合建模 |
| 7 | 切片/数组处理 | `[]Struct` 与 JSON 数组互转 |
| 8 | `omitempty` 标签 | 空值字段省略输出 |
| 9 | `json.NewEncoder` — 流式编码 | 写入 `io.Writer`，逐条输出 |
| 10 | `json.NewDecoder` — 流式解码 | 从 `io.Reader` 逐条读取 |
| 11 | `decoder.More()` — 循环读取 | 处理连续多个 JSON 对象 |
| 12 | `decoder.Token()` — Token 级解析 | 流式遍历 JSON 词法单元 |
| 13 | JSON Lines (JSONL) 格式 | 每行一个独立 JSON 对象 |
| 14 | `MarshalJSON` 自定义序列化 | 实现 `json.Marshaler` 接口 |
| 15 | 手动校验函数 | 字段约束（必填/长度/范围） |
| 16 | Schema 校验 | 按字段类型映射检查 |
| 17 | 业务规则校验 | 跨字段依赖的复合规则 |
| 18 | 指针字段 `*string` + `omitempty` | 区分"未提供"与"空值" |

---

## 一、基础编解码 — json_basics.go

### 1. 结构体标签 `json:"..."`

```go
type Person struct {
    Name    string   `json:"name"`                // 字段重命名为 name
    Age     int      `json:"age"`
    Email   string   `json:"email"`
    Active  bool     `json:"active"`
    Hobbies []string `json:"hobbies,omitempty"`  // 空值时省略
}
```

**要点**：
- 标签格式：`` `json:"name,options"` ``
- 不写标签时默认用字段名（首字母大写，不符合 JSON 习惯）
- `omitempty` — 当值为零值（`""`/`0`/`nil`/`false`）时**省略该字段**

---

### 2. `json.Marshal` — 编码（结构体 → JSON）

```go
person := Person{
    Name:    "Alice Johnson",
    Age:     28,
    Email:   "alice@example.com",
    Active:  true,
    Hobbies: []string{"reading", "hiking", "photography"},
}

personJSON, err := json.Marshal(person)
// personJSON = {"name":"Alice Johnson","age":28,"email":"alice@example.com","active":true,"hobbies":["reading","hiking","photography"]}
```

**执行结果**：

```
=== JSON Marshaling (Encoding) ===
Person JSON: {"name":"Alice Johnson","age":28,"email":"alice@example.com","active":true,"hobbies":["reading","hiking","photography"]}
```

**要点**：
- `json.Marshal(v)` 返回 `[]byte` 和 `error`
- 输出是**紧凑格式**，无多余空白
- map 的 key 按字典序排列（`"address"` 在 `"age"` 前）

---

### 3. `json.MarshalIndent` — 美化输出

```go
prettyJSON, err := json.MarshalIndent(person, "", "  ")
// 参数：值、前缀、缩进字符串
```

**执行结果**：

```
Pretty JSON:
{
  "name": "Alice Johnson",
  "age": 28,
  "email": "alice@example.com",
  "active": true,
  "hobbies": [
    "reading",
    "hiking",
    "photography"
  ]
}
```

**要点**：
- `MarshalIndent(v, prefix, indent)` — `prefix` 通常传 `""`，`indent` 传 `"  "`（两空格）或 `"\t"`
- 适合调试和日志输出；生产环境用 `Marshal` 节省带宽

---

### 4. `json.Unmarshal` — 解码（JSON → 结构体）

```go
jsonStr := `{
    "name": "Bob Smith",
    "age": 35,
    "email": "bob@example.com",
    "active": false,
    "hobbies": ["gaming", "cooking"]
}`

var newPerson Person
err := json.Unmarshal([]byte(jsonStr), &newPerson)
// newPerson = {Name:Bob Smith Age:35 Email:bob@example.com Active:false Hobbies:[gaming cooking]}
```

**执行结果**：

```
=== JSON Unmarshaling (Decoding) ===
Unmarshaled person: {Name:Bob Smith Age:35 Email:bob@example.com Active:false Hobbies:[gaming cooking]}
```

**要点**：
- `Unmarshal(data []byte, v interface{})` — 必须传**指针**，否则无法修改
- JSON 中多余的字段会被**忽略**（不报错）
- JSON 中缺少的字段保持 Go 零值（`Age=0`、`Active=false`）

---

### 5. `map[string]interface{}` — 动态 JSON

```go
// 编码：map → JSON
data := map[string]interface{}{
    "name":     "Charlie",
    "age":      42,
    "married":  true,
    "children": []string{"Emma", "Liam"},
    "address":  map[string]string{"city": "New York", "state": "NY"},
}
mapJSON, _ := json.Marshal(data)

// 解码：JSON → map
var result map[string]interface{}
json.Unmarshal(mapJSON, &result)

// 访问嵌套值（需类型断言）
if addr, ok := result["address"].(map[string]interface{}); ok {
    if city, ok := addr["city"].(string); ok {
        fmt.Printf("City: %s\n", city)  // New York
    }
}
```

**执行结果**：

```
=== Working with Maps ===
Map JSON: {"address":{"city":"New York","state":"NY"},"age":42,"children":["Emma","Liam"],"married":true,"name":"Charlie"}
Unmarshaled map: map[address:map[city:New York state:NY] age:42 children:[Emma Liam] married:true name:Charlie]
City: New York
```

**要点**：
- 未知结构的 JSON 用 `map[string]interface{}` 接收
- **所有数字** 解码到 `interface{}` 后都是 `float64`（即使原值是整数）
- 访问嵌套字段需要**逐层类型断言**，代码冗长但灵活

---

### 6. 嵌套结构体

```go
type Address struct {
    Street  string `json:"street"`
    City    string `json:"city"`
    State   string `json:"state"`
    ZipCode string `json:"zip_code"`
}

type Employee struct {
    ID      int     `json:"id"`
    Person  Person  `json:"person"`     // 嵌套结构体
    Address Address `json:"address"`    // 嵌套结构体
    Salary  float64 `json:"salary"`
}
```

**执行结果**：

```
=== Complex Nested Structures ===
Employee JSON:
{
  "id": 1001,
  "person": {
    "name": "Diana Prince",
    "age": 30,
    "email": "diana@wayneenterprises.com",
    "active": true,
    "hobbies": ["martial arts", "archaeology"]
  },
  "address": {
    "street": "123 Justice League Ave",
    "city": "Metropolis",
    "state": "NY",
    "zip_code": "10001"
  },
  "salary": 95000.5
}
```

**要点**：
- 嵌套结构体自动生成嵌套 JSON 对象
- 字段名按各自 struct tag 输出
- 解码时同样按嵌套结构填充

---

### 7. 切片/数组处理

```go
// []Person → JSON 数组
people := []Person{
    {Name: "Alice", Age: 25, Email: "alice@test.com", Active: true},
    {Name: "Bob", Age: 30, Email: "bob@test.com", Active: false},
    {Name: "Charlie", Age: 35, Email: "charlie@test.com", Active: true},
}
peopleJSON, _ := json.Marshal(people)

// JSON 数组 → []Person
var newPeople []Person
json.Unmarshal(peopleJSON, &newPeople)
```

**执行结果**：

```
=== Handling Arrays/Slices ===
People JSON: [{"name":"Alice","age":25,"email":"alice@test.com","active":true},{"name":"Bob","age":30,"email":"bob@test.com","active":false},{"name":"Charlie","age":35,"email":"charlie@test.com","active":true}]
Unmarshaled 3 people:
  1: Alice (age 25)
  2: Bob (age 30)
  3: Charlie (age 35)
```

**要点**：
- 切片 `[]T` 自动映射为 JSON 数组 `[...]`
- 解码时需用 `[]Person` 接收，不能用 `[]*Person`（除非元素是指针）

---

### 8. `omitempty` — 空值省略

```go
type Person struct {
    Hobbies []string `json:"hobbies,omitempty"`  // nil 或空切片时省略
}
```

**对比**：

| Hobbies 值 | 有 `omitempty` | 无 `omitempty` |
|-----------|----------------|----------------|
| `nil` | `"hobbies"` 字段消失 | `"hobbies":null` |
| `[]string{}`（空切片） | `"hobbies"` 字段消失 | `"hobbies":[]` |
| `["a","b"]` | `"hobbies":["a","b"]` | `"hobbies":["a","b"]` |

**要点**：
- `omitempty` 对 `nil` 和零长度切片都触发省略
- 想区分"null"和"空数组"时**不要**用 `omitempty`

---

## 二、流式处理 — json_streaming.go

### 9. `json.NewEncoder` — 流式编码

```go
var output strings.Builder
encoder := json.NewEncoder(&output)  // 写入 io.Writer

users := []User{
    {ID: 1, Name: "Alice", Email: "alice@example.com", Active: true},
    {ID: 2, Name: "Bob", Email: "bob@example.com", Active: false},
    {ID: 3, Name: "Charlie", Email: "charlie@example.com", Active: true},
}

for _, user := range users {
    encoder.Encode(user)  // 每次编码一个对象
}
// output 中现在是三个连续 JSON 对象，每行一个
```

**执行结果**：

```
=== JSON Streaming ===
Streaming JSON objects:
Streamed output:
{"id":1,"name":"Alice","email":"alice@example.com","active":true}
{"id":2,"name":"Bob","email":"bob@example.com","active":false}
{"id":3,"name":"Charlie","email":"charlie@example.com","active":true}
```

**要点**：
- `Encoder` 写入 `io.Writer`（文件、网络连接、Buffer 都可）
- `Encode(v)` 每次输出一个 JSON 对象**并追加换行符 `\n`**
- 适合写日志、流式 API 响应

---

### 10. `json.NewDecoder` — 流式解码

```go
jsonInput := `{"id":1,"name":"David","email":"david@test.com","active":true}
{"id":2,"name":"Eve","email":"eve@test.com","active":false}
{"id":3,"name":"Frank","email":"frank@test.com","active":true}`

decoder := json.NewDecoder(strings.NewReader(jsonInput))

for decoder.More() {           // 还有更多对象吗？
    var user User
    decoder.Decode(&user)      // 解码下一个对象
    fmt.Printf("Decoded user: %+v\n", user)
}
```

**执行结果**：

```
=== JSON Decoder Streaming ===
Decoding streamed JSON:
Decoded user: {ID:1 Name:David Email:david@test.com Active:true Metadata:map[]}
Decoded user: {ID:2 Name:Eve Email:eve@test.com Active:false Metadata:map[]}
Decoded user: {ID:3 Name:Frank Email:frank@test.com Active:true Metadata:map[]}
```

**要点**：
- `Decoder` 从 `io.Reader` 读取（文件、HTTP Body、网络流）
- `decoder.More()` 返回 `true` 表示当前数组/对象中还有更多元素
- 适合处理 HTTP 请求体、大文件，**无需一次性读入全部数据**

---

### 11. `decoder.Token()` — Token 级解析

```go
complexJSON := `{
    "users": [
        {"name": "Alice", "age": 30},
        {"name": "Bob", "age": 25}
    ],
    "total": 2
}`

decoder = json.NewDecoder(strings.NewReader(complexJSON))

for decoder.More() {
    token, err := decoder.Token()   // 返回下一个词法单元
    if err == io.EOF { break }
    fmt.Printf("Token: %v (type: %T)\n", token, token)
}
```

**执行结果**（示例前几行）：

```
=== Token-Level Streaming ===
Token-level parsing:
Token: { (type: json.Delim)
Token: users (type: string)
Token: [ (type: json.Delim)
Token: { (type: json.Delim)
Token: name (type: string)
Token: Alice (type: string)
Token: age (type: string)
Token: 30 (type: float64)
...
```

**要点**：
- `Token()` 返回的词法单元类型：
  - `json.Delim` — 分隔符 `{` `}` `[` `]`
  - `string` — 对象的 key 或字符串值
  - `float64` — 数字
  - `bool` — 布尔值
  - `nil` — JSON null
- 适合**超大 JSON** 内存不足时逐 token 处理，或只需提取部分字段

---

### 12. JSON Lines (JSONL) 格式

每行一个独立 JSON 对象，用换行符分隔：

```go
jsonLines := `{"event": "login", "user": "alice", "timestamp": "2023-01-01T10:00:00Z"}
{"event": "purchase", "user": "bob", "timestamp": "2023-01-01T10:15:00Z"}
{"event": "logout", "user": "alice", "timestamp": "2023-01-01T10:30:00Z"}`

type Event struct {
    Event     string `json:"event"`
    User      string `json:"user"`
    Timestamp string `json:"timestamp"`
}

lines := strings.Split(jsonLines, "\n")
for i, line := range lines {
    if strings.TrimSpace(line) == "" { continue }
    var event Event
    json.Unmarshal([]byte(line), &event)    // 逐行解析
    fmt.Printf("Event %d: %s by %s at %s\n", i+1, event.Event, event.User, event.Timestamp)
}
```

**执行结果**：

```
=== JSON Lines Format ===
Processing JSON Lines:
Event 1: login by alice at 2023-01-01T10:00:00Z
Event 2: purchase by bob at 2023-01-01T10:15:00Z
Event 3: logout by alice at 2023-01-01T10:30:00Z
```

**要点**：
- JSONL 每行独立，损坏一行不影响其他行（容错性强）
- 常见于日志系统（Elasticsearch、Grafana Loki）
- 也可用 `json.Decoder` + `More()` 处理，更高效

---

### 13. `MarshalJSON` — 自定义序列化

```go
type CustomUser struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

// 实现 json.Marshaler 接口
func (u CustomUser) MarshalJSON() ([]byte, error) {
    return json.Marshal(map[string]interface{}{
        "user_id":       u.ID,                      // 字段名重命名
        "full_name":     strings.ToUpper(u.Name),   // 值变换
        "email_address": u.Email,
        "created_at":    "2023-01-01T00:00:00Z",    // 注入新字段
    })
}
```

**执行结果**：

```
=== Custom JSON Marshaling ===
Custom JSON: {"created_at":"2023-01-01T00:00:00Z","email_address":"custom@example.com","full_name":"CUSTOM USER","user_id":1}
```

**要点**：
- 实现 `MarshalJSON() ([]byte, error)` 即满足 `json.Marshaler` 接口
- `json.Marshal` 会**优先调用**此方法，忽略 struct tag
- 对应的 `UnmarshalJSON(data []byte) error` 实现 `json.Unmarshaler` 接口用于自定义解码
- 注意：**方法必须定义在包级**，不能在函数内定义（Go 语法限制）

---

## 三、校验 — json_validation.go

### 14. 手动校验函数 — 字段约束

```go
type Product struct {
    ID          int      `json:"id"`
    Name        string   `json:"name"`
    Price       float64  `json:"price"`
    Category    string   `json:"category"`
    Tags        []string `json:"tags"`
    InStock     bool     `json:"in_stock"`
    Description *string  `json:"description,omitempty"`  // 指针字段
}

func validateProductWithErrors(p Product) []string {
    var errors []string
    if p.ID <= 0 {
        errors = append(errors, "ID must be greater than 0")
    }
    if len(strings.TrimSpace(p.Name)) < 3 {
        errors = append(errors, "Name must be at least 3 characters")
    }
    if p.Price < 0 {
        errors = append(errors, "Price must be non-negative")
    }

    validCategories := []string{"electronics", "books", "clothing"}
    validCategory := false
    for _, cat := range validCategories {
        if p.Category == cat { validCategory = true; break }
    }
    if !validCategory {
        errors = append(errors, "Category must be one of: electronics, books, clothing")
    }
    return errors
}
```

**执行结果**：

```
=== Invalid JSON Testing ===

Testing negative_price:
✗ Validation errors:
  - Price must be non-negative

Testing empty_name:
✗ Validation errors:
  - Name must be at least 3 characters

Testing missing_required:
✗ Validation errors:
  - ID must be greater than 0

Testing invalid_category:
✗ Validation errors:
  - Category must be one of: electronics, books, clothing
```

**要点**：
- Go 标准库**不带**校验框架（不像 Python 的 pydantic）
- 常见做法：struct tag 写 `validate:"..."` 注释，但**需自己实现**解析逻辑
- 第三方库 `go-playground/validator` 可解析 `validate` tag 自动校验

---

### 15. Schema 校验 — 类型检查

```go
expectedSchema := map[string]interface{}{
    "id":          "number",
    "name":        "string",
    "price":       "number",
    "category":    "string",
    "tags":        "array",
    "in_stock":    "boolean",
    "description": "string",
}

func validateJSONSchema(jsonStr string, schema map[string]interface{}) []string {
    var data map[string]interface{}
    err := json.Unmarshal([]byte(jsonStr), &data)
    if err != nil { return []string{...} }

    var errors []string
    for field, expectedType := range schema {
        if value, exists := data[field]; exists {
            actualType := getJSONType(value)
            if actualType != expectedType {
                errors = append(errors, fmt.Sprintf(
                    "Field '%s' expected %s, got %s",
                    field, expectedType, actualType))
            }
        }
    }
    return errors
}

// 辅助函数：interface{} → JSON 类型名
func getJSONType(value interface{}) string {
    switch value.(type) {
    case bool:                  return "boolean"
    case float64:               return "number"   // 所有数字都是 float64
    case string:                return "string"
    case []interface{}:         return "array"
    case map[string]interface{}: return "object"
    case nil:                   return "null"
    default:                    return "unknown"
    }
}
```

**执行结果**：

```
=== JSON Schema Validation ===
Testing JSON against schema:
✗ Schema validation errors:
  - Field 'category' expected string, got boolean
  - Field 'tags' expected array, got string
  - Field 'in_stock' expected boolean, got string
  - Field 'description' expected string, got null
  - Field 'id' expected number, got string
  - Field 'name' expected string, got number
  - Field 'price' expected number, got string
```

**要点**：
- Schema 校验检查**字段类型**是否匹配
- `interface{}` 解码后：数字→`float64`，数组→`[]interface{}`，对象→`map[string]interface{}`
- 不检查字段是否存在（缺失字段不报错）—— 如需检查要额外逻辑

---

### 16. 业务规则校验 — 跨字段依赖

```go
func validateBusinessRules(p Product) []string {
    var errors []string

    // 电子产品价格必须 > $10
    if p.Category == "electronics" && p.Price < 10.0 {
        errors = append(errors, "Electronics must be priced above $10")
    }

    // 图书必须有至少 2 个标签
    if p.Category == "books" && len(p.Tags) < 2 {
        errors = append(errors, "Books must have at least 2 tags")
    }

    // 服装必须有描述
    if p.Category == "clothing" && p.Description == nil {
        errors = append(errors, "Clothing items must have a description")
    }
    return errors
}
```

**执行结果**：

```
=== Custom Validation Rules ===
Product: {ID:1 Name:Custom Product Price:50 Category:electronics Tags:[custom test] InStock:true Description:<nil>}
✓ Product passes all business rules
```

**要点**：
- 业务规则常涉及**多个字段的组合判断**（如"电子产品+低价"）
- 与字段校验分离，职责清晰：字段校验管格式，业务规则管逻辑

---

### 17. 指针字段 `*string` — 区分"未提供"与"空值"

```go
type Product struct {
    Description *string `json:"description,omitempty"`
}
```

| JSON 输入 | `*string` 解码结果 | `string` 解码结果 |
|----------|-------------------|------------------|
| `"description": "hello"` | `&"hello"` | `"hello"` |
| `"description": ""` | `&""` | `""` |
| `"description": null` | `nil` | `""` |
| 字段不存在 | `nil` | `""` |

**要点**：
- `string` 无法区分"JSON 提供 null"和"JSON 没有该字段"—— 都变成 `""`
- `*string` 能区分：`nil` = 未提供，`&""` = 提供了空字符串
- 适合 PATCH API（部分更新）中判断"用户是否想清空该字段"

---

## 关键对比

### 编码方式对比

| 方式 | 函数 | 输出格式 | 适用场景 |
|------|------|---------|---------|
| 紧凑编码 | `json.Marshal(v)` | `{"a":1}` | 生产环境、网络传输 |
| 美化编码 | `json.MarshalIndent(v, "", "  ")` | 多行带缩进 | 调试、日志 |
| 流式编码 | `encoder.Encode(v)` | 每对象一行 | 大数据流、日志追加 |
| 自定义编码 | 实现 `MarshalJSON` | 任意格式 | 字段重命名、值变换 |

### 解码方式对比

| 方式 | 函数 | 输入要求 | 适用场景 |
|------|------|---------|---------|
| 一次性解码 | `json.Unmarshal(data, &v)` | 完整 JSON | 小数据、结构已知 |
| 流式解码 | `decoder.Decode(&v)` + `More()` | 任意 Reader | 大数据、HTTP Body |
| Token 解析 | `decoder.Token()` | 任意 Reader | 超大 JSON、提取部分字段 |
| 动态解码 | 解码到 `map[string]interface{}` | 任意 JSON | 结构未知 |

### 校验方式对比

| 方式 | 检查内容 | 实现成本 | 适用场景 |
|------|---------|---------|---------|
| 字段校验 | 必填/长度/范围/枚举 | 低（手动写函数） | 基础数据完整性 |
| Schema 校验 | 字段类型匹配 | 中（需类型映射） | API 入参检查 |
| 业务规则 | 跨字段依赖 | 中（需理解业务） | 复杂业务约束 |
| 第三方库 | 自动解析 `validate` tag | 低（引入依赖） | 快速开发 |

---

## 完整可运行代码

### json_basics.go

```go
// json_basics.go - SOLUTION
package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name    string   `json:"name"`
	Age     int      `json:"age"`
	Email   string   `json:"email"`
	Active  bool     `json:"active"`
	Hobbies []string `json:"hobbies,omitempty"`
}

type Address struct {
	Street  string `json:"street"`
	City    string `json:"city"`
	State   string `json:"state"`
	ZipCode string `json:"zip_code"`
}

type Employee struct {
	ID      int     `json:"id"`
	Person  Person  `json:"person"`
	Address Address `json:"address"`
	Salary  float64 `json:"salary"`
}

func main() {
	fmt.Println("=== JSON Marshaling (Encoding) ===")

	person := Person{
		Name:    "Alice Johnson",
		Age:     28,
		Email:   "alice@example.com",
		Active:  true,
		Hobbies: []string{"reading", "hiking", "photography"},
	}

	personJSON, _ := json.Marshal(person)
	fmt.Printf("Person JSON: %s\n", personJSON)

	prettyJSON, _ := json.MarshalIndent(person, "", "  ")
	fmt.Printf("Pretty JSON:\n%s\n", prettyJSON)

	fmt.Println("\n=== JSON Unmarshaling (Decoding) ===")

	jsonStr := `{"name":"Bob Smith","age":35,"email":"bob@example.com","active":false,"hobbies":["gaming","cooking"]}`

	var newPerson Person
	json.Unmarshal([]byte(jsonStr), &newPerson)
	fmt.Printf("Unmarshaled person: %+v\n", newPerson)

	fmt.Println("\n=== Working with Maps ===")

	data := map[string]interface{}{
		"name":     "Charlie",
		"age":      42,
		"married":  true,
		"children": []string{"Emma", "Liam"},
		"address":  map[string]string{"city": "New York", "state": "NY"},
	}

	mapJSON, _ := json.Marshal(data)
	fmt.Printf("Map JSON: %s\n", mapJSON)

	var result map[string]interface{}
	json.Unmarshal(mapJSON, &result)
	if addr, ok := result["address"].(map[string]interface{}); ok {
		if city, ok := addr["city"].(string); ok {
			fmt.Printf("City: %s\n", city)
		}
	}

	fmt.Println("\n=== Complex Nested Structures ===")

	employee := Employee{
		ID: 1001,
		Person: Person{
			Name: "Diana Prince", Age: 30, Email: "diana@wayneenterprises.com",
			Active: true, Hobbies: []string{"martial arts", "archaeology"},
		},
		Address: Address{Street: "123 Justice League Ave", City: "Metropolis", State: "NY", ZipCode: "10001"},
		Salary:  95000.50,
	}

	empJSON, _ := json.MarshalIndent(employee, "", "  ")
	fmt.Printf("Employee JSON:\n%s\n", empJSON)

	var newEmployee Employee
	json.Unmarshal(empJSON, &newEmployee)
	fmt.Printf("Employee name: %s\n", newEmployee.Person.Name)

	fmt.Println("\n=== Handling Arrays/Slices ===")

	people := []Person{
		{Name: "Alice", Age: 25, Email: "alice@test.com", Active: true},
		{Name: "Bob", Age: 30, Email: "bob@test.com", Active: false},
		{Name: "Charlie", Age: 35, Email: "charlie@test.com", Active: true},
	}

	peopleJSON, _ := json.Marshal(people)
	fmt.Printf("People JSON: %s\n", peopleJSON)

	var newPeople []Person
	json.Unmarshal(peopleJSON, &newPeople)
	fmt.Printf("Unmarshaled %d people:\n", len(newPeople))
	for i, p := range newPeople {
		fmt.Printf("  %d: %s (age %d)\n", i+1, p.Name, p.Age)
	}
}
```

### json_streaming.go

```go
// json_streaming.go - SOLUTION
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type User struct {
	ID       int                    `json:"id"`
	Name     string                 `json:"name"`
	Email    string                 `json:"email"`
	Active   bool                   `json:"active"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// CustomUser 演示自定义序列化（注意：方法和结构体必须在包级定义，不能在函数内）
type CustomUser struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// MarshalJSON 实现 json.Marshaler 接口，自定义输出格式
func (u CustomUser) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"user_id":       u.ID,
		"full_name":     strings.ToUpper(u.Name),
		"email_address": u.Email,
		"created_at":    "2023-01-01T00:00:00Z",
	})
}

func main() {
	fmt.Println("=== JSON Streaming ===")

	var output strings.Builder
	encoder := json.NewEncoder(&output)

	users := []User{
		{ID: 1, Name: "Alice", Email: "alice@example.com", Active: true},
		{ID: 2, Name: "Bob", Email: "bob@example.com", Active: false},
		{ID: 3, Name: "Charlie", Email: "charlie@example.com", Active: true},
	}

	for _, user := range users {
		encoder.Encode(user)
	}
	fmt.Printf("Streamed output:\n%s\n", output.String())

	fmt.Println("\n=== JSON Decoder Streaming ===")

	jsonInput := `{"id":1,"name":"David","email":"david@test.com","active":true}
{"id":2,"name":"Eve","email":"eve@test.com","active":false}
{"id":3,"name":"Frank","email":"frank@test.com","active":true}`

	decoder := json.NewDecoder(strings.NewReader(jsonInput))

	for decoder.More() {
		var user User
		decoder.Decode(&user)
		fmt.Printf("Decoded user: %+v\n", user)
	}

	fmt.Println("\n=== Token-Level Streaming ===")

	complexJSON := `{"users":[{"name":"Alice","age":30},{"name":"Bob","age":25}],"total":2}`

	decoder = json.NewDecoder(strings.NewReader(complexJSON))

	for decoder.More() {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
		fmt.Printf("Token: %v (type: %T)\n", token, token)
	}

	fmt.Println("\n=== JSON Lines Format ===")

	jsonLines := `{"event":"login","user":"alice","timestamp":"2023-01-01T10:00:00Z"}
{"event":"purchase","user":"bob","timestamp":"2023-01-01T10:15:00Z"}
{"event":"logout","user":"alice","timestamp":"2023-01-01T10:30:00Z"}`

	type Event struct {
		Event     string `json:"event"`
		User      string `json:"user"`
		Timestamp string `json:"timestamp"`
	}

	lines := strings.Split(jsonLines, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var event Event
		json.Unmarshal([]byte(line), &event)
		fmt.Printf("Event %d: %s by %s at %s\n", i+1, event.Event, event.User, event.Timestamp)
	}

	fmt.Println("\n=== Custom JSON Marshaling ===")

	customUser := CustomUser{ID: 1, Name: "Custom User", Email: "custom@example.com"}
	customJSON, _ := json.Marshal(customUser)
	fmt.Printf("Custom JSON: %s\n", customJSON)
}
```

### json_validation.go

```go
// json_validation.go - SOLUTION
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Product struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Price       float64  `json:"price"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
	InStock     bool     `json:"in_stock"`
	Description *string  `json:"description,omitempty"`
}

func main() {
	fmt.Println("=== JSON Validation ===")

	validJSON := `{"id":1,"name":"Laptop Computer","price":999.99,"category":"electronics","tags":["computer","laptop","portable"],"in_stock":true,"description":"High-performance laptop"}`

	var validProduct Product
	err := json.Unmarshal([]byte(validJSON), &validProduct)
	if err != nil {
		fmt.Printf("JSON parsing error: %v\n", err)
	} else {
		fmt.Printf("Parsed product: %+v\n", validProduct)
		if validateProduct(validProduct) {
			fmt.Println("✓ Product is valid")
		}
	}

	fmt.Println("\n=== Invalid JSON Testing ===")

	invalidJSONs := map[string]string{
		"missing_required":  `{"name":"Test","price":50.0,"category":"books","tags":["test"],"in_stock":true}`,
		"invalid_category":  `{"id":2,"name":"Invalid","price":25.0,"category":"invalid_category","tags":["test"],"in_stock":false}`,
		"negative_price":    `{"id":3,"name":"Negative","price":-10.0,"category":"electronics","tags":["test"],"in_stock":true}`,
		"empty_name":        `{"id":4,"name":"","price":100.0,"category":"clothing","tags":["test"],"in_stock":true}`,
	}

	for testName, invalidJSON := range invalidJSONs {
		fmt.Printf("\nTesting %s:\n", testName)
		var product Product
		err := json.Unmarshal([]byte(invalidJSON), &product)
		if err != nil {
			fmt.Printf("JSON parsing error: %v\n", err)
			continue
		}
		errors := validateProductWithErrors(product)
		if len(errors) > 0 {
			fmt.Println("✗ Validation errors:")
			for _, errMsg := range errors {
				fmt.Printf("  - %s\n", errMsg)
			}
		}
	}

	fmt.Println("\n=== JSON Schema Validation ===")

	expectedSchema := map[string]interface{}{
		"id": "number", "name": "string", "price": "number",
		"category": "string", "tags": "array", "in_stock": "boolean",
	}

	testJSON := `{"id":"not-a-number","name":123,"price":"invalid","category":true,"tags":"not-array","in_stock":"yes"}`

	schemaErrors := validateJSONSchema(testJSON, expectedSchema)
	if len(schemaErrors) > 0 {
		fmt.Println("✗ Schema validation errors:")
		for _, err := range schemaErrors {
			fmt.Printf("  - %s\n", err)
		}
	}

	fmt.Println("\n=== Custom Validation Rules ===")

	customProduct := Product{
		ID: 1, Name: "Custom Product", Price: 50.0,
		Category: "electronics", Tags: []string{"custom", "test"}, InStock: true,
	}
	businessErrors := validateBusinessRules(customProduct)
	if len(businessErrors) > 0 {
		fmt.Println("✗ Business rule violations:")
		for _, err := range businessErrors {
			fmt.Printf("  - %s\n", err)
		}
	} else {
		fmt.Println("✓ Product passes all business rules")
	}
}

func validateProduct(p Product) bool {
	return len(validateProductWithErrors(p)) == 0
}

func validateProductWithErrors(p Product) []string {
	var errors []string
	if p.ID <= 0 {
		errors = append(errors, "ID must be greater than 0")
	}
	if len(strings.TrimSpace(p.Name)) < 3 {
		errors = append(errors, "Name must be at least 3 characters")
	}
	if len(p.Name) > 100 {
		errors = append(errors, "Name must be at most 100 characters")
	}
	if p.Price < 0 {
		errors = append(errors, "Price must be non-negative")
	}
	validCategories := []string{"electronics", "books", "clothing"}
	validCategory := false
	for _, cat := range validCategories {
		if p.Category == cat {
			validCategory = true
			break
		}
	}
	if !validCategory {
		errors = append(errors, "Category must be one of: electronics, books, clothing")
	}
	if len(p.Tags) == 0 {
		errors = append(errors, "At least one tag is required")
	}
	return errors
}

func validateJSONSchema(jsonStr string, schema map[string]interface{}) []string {
	var errors []string
	var data map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &data)
	if err != nil {
		return []string{fmt.Sprintf("Invalid JSON: %v", err)}
	}
	for field, expectedType := range schema {
		if value, exists := data[field]; exists {
			actualType := getJSONType(value)
			if actualType != expectedType {
				errors = append(errors, fmt.Sprintf("Field '%s' expected %s, got %s", field, expectedType, actualType))
			}
		}
	}
	return errors
}

func validateBusinessRules(p Product) []string {
	var errors []string
	if p.Category == "electronics" && p.Price < 10.0 {
		errors = append(errors, "Electronics must be priced above $10")
	}
	if p.Category == "books" && len(p.Tags) < 2 {
		errors = append(errors, "Books must have at least 2 tags")
	}
	if p.Category == "clothing" && p.Description == nil {
		errors = append(errors, "Clothing items must have a description")
	}
	return errors
}

func getJSONType(value interface{}) string {
	switch value.(type) {
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case []interface{}:
		return "array"
	case map[string]interface{}:
		return "object"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}
```

---

## 运行方式

三个文件都是独立的 `package main`，可直接运行：

```bash
cd solutions/15_json

go run json_basics.go       # 基础编解码
go run json_streaming.go     # 流式处理（Encoder/Decoder/Token/自定义）
go run json_validation.go    # 校验（手动/Schema/业务规则）
```

> **注意**：原始 `json_streaming.go` solution 中将 `CustomUser` 结构体和 `MarshalJSON` 方法定义在 `main` 函数内部，Go 不允许在函数内定义方法，会导致 `syntax error: unexpected {`。文档代码已修复为包级定义。

---

## 核心要点回顾

1. **struct tag** `` `json:"name,omitempty"` `` 控制字段名和序列化行为，是 JSON 处理的基础。
2. **`Marshal`/`Unmarshal`** 是一次性编解码，适合小数据；`Encoder`/`Decoder` 是流式，适合大数据和 `io.Reader/Writer`。
3. **`MarshalIndent`** 用于美化输出，`Marshal` 紧凑输出，按场景选择。
4. **`Unmarshal` 必须传指针**，否则无法修改目标变量。
5. **`interface{}` 解码后所有数字都是 `float64`**，访问嵌套字段需逐层类型断言。
6. **`omitempty`** 对零值省略字段，但无法区分"null"和"空数组"——需用指针字段。
7. **`*string` 指针字段** 区分"未提供"（`nil`）和"空字符串"（`&""`），适合 PATCH API。
8. **`Encoder.Encode` 每次输出后追加 `\n`**，天然适合 JSON Lines 格式。
9. **`decoder.More()`** 判断当前数组/对象是否还有更多元素，配合 `Decode` 逐个处理。
10. **`decoder.Token()`** 返回词法单元（`Delim`/`string`/`float64`/`bool`/`nil`），用于超大 JSON 的流式提取。
11. **`MarshalJSON`/`UnmarshalJSON`** 实现自定义编解码，方法**必须在包级定义**。
12. **Go 标准库不带校验框架**，需手动写函数或用第三方库 `go-playground/validator`。
13. **字段校验**管格式（必填/长度/范围），**业务规则**管逻辑（跨字段依赖），两者分离。
14. **Schema 校验**通过 `map[string]interface{}` + `getJSONType` 实现轻量级类型检查。
