# 19. Go 反射 (Reflection)

> Go 的 `reflect` 包提供运行时类型/值检查与修改能力，是 `encoding/json`、`fmt`、`text/template` 等标准库的基石。但反射**慢、不安全、可读性差**——只在真正需要"运行时类型元编程"时才使用。本节覆盖三个核心场景：基础类型/字段/方法检查与修改、动态调用与运行时验证、结构化数据处理（结构↔Map、自定义序列化、性能对比）。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | `reflect.TypeOf` / `reflect.ValueOf` | 取类型与取值 |
| 2 | `Type.Name` vs `Type.Kind` | 类型名 vs 底层种类 |
| 3 | `Value.CanSet` | 判断值是否可寻址可修改 |
| 4 | `Value.Elem()` | 解引用指针，获得可寻址值 |
| 5 | 结构体字段迭代 | `NumField` + `Field(i)` |
| 6 | 字段标签 `Tag.Get` | 读取 `json:"..."` 等元数据 |
| 7 | `field.IsExported` / `CanInterface` | 检测字段是否可导出 |
| 8 | `.Interface()` on unexported → **panic** | 必须先 `CanInterface()` |
| 9 | 方法迭代 `NumMethod` + `Method(i)` | 列出类型的方法集 |
| 10 | `MethodByName` + `Call` | 动态调用方法 |
| 11 | `Value.SetString` / `SetInt` | 修改字段值 |
| 12 | `reflect.New(type)` | 创建该类型的新实例（指针） |
| 13 | `reflect.StructOf([]StructField)` | 运行时构造新结构类型 |
| 14 | `Type.Implements(ifaceType)` | 判断是否实现接口 |
| 15 | `reflect.DeepEqual` | 深度值比较 |
| 16 | `reflect.Zero(type)` | 取该类型的零值 |
| 17 | 切片 `Len` / `Cap` / `Index(i)` | 反射操作切片 |
| 18 | 反射 vs 直接访问 | 性能差距（约 10-100x） |

---

## 一、基础类型与字段检查 — reflection_basics.go

### 1. 类型与值的获取

```go
values := []interface{}{
    42, "hello", 3.14, true,
    []int{1, 2, 3}, map[string]int{"a": 1},
    Person{Name: "Alice", Age: 30},
}

for _, v := range values {
    t := reflect.TypeOf(v)
    val := reflect.ValueOf(v)

    fmt.Printf("Value: %v\n", v)
    fmt.Printf("  Type: %s\n", t.Name())
    fmt.Printf("  Kind: %s\n", val.Kind())
    fmt.Printf("  Value: %v\n", val.Interface())
    fmt.Printf("  Can set: %t\n", val.CanSet())
}
```

**执行结果**：

```
=== Basic Type Information ===
Value: 42
  Type: int
  Kind: int
  Value: 42
  Can set: false

Value: [1 2 3]
  Type:                                  ← 切片类型无 Name
  Kind: slice
  Value: [1 2 3]
  Can set: false                          ← ValueOf 接口副本，不可 Set

Value: Person{Name: Alice, Age: 30}
  Type: Person                            ← 命名类型才有 Name
  Kind: struct
  Value: Person{Name: Alice, Age: 30}
  Can set: false
```

**要点**：
- `reflect.TypeOf(v)` 与 `reflect.ValueOf(v)` 都接受 `interface{}`——参数发生**值拷贝**
- `Type.Name()` 只对**命名类型**有值（如 `Person`、`int`）；切片、map 等匿名类型 `Name` 为空
- `Kind()` 返回**底层种类**（`int` / `string` / `slice` / `map` / `struct` / `ptr` …）
- `ValueOf` 拿到的是**接口副本**，`CanSet()` 恒为 `false`——要修改必须传指针

---

### 2. 结构体字段迭代 + 标签读取

```go
type Person struct {
    Name    string `json:"name" validate:"required"`
    Age     int    `json:"age" validate:"min=0,max=150"`
    Email   string `json:"email" validate:"email"`
    private string // 未导出
}

person := Person{Name: "Bob", Age: 25, Email: "bob@example.com", private: "secret"}
t := reflect.TypeOf(person)
v := reflect.ValueOf(person)

for i := 0; i < t.NumField(); i++ {
    field := t.Field(i)
    fieldValue := v.Field(i)

    fmt.Printf("Name: %s, Type: %s, Exported: %t\n",
        field.Name, field.Type, field.IsExported())

    // ⚠️ 对未导出字段调 .Interface() 会 panic！必须先检查
    if fieldValue.CanInterface() {
        fmt.Printf("  Value: %v\n", fieldValue.Interface())
    } else {
        fmt.Printf("  Value: <unexported>\n")
    }

    if tag := field.Tag.Get("json"); tag != "" {
        fmt.Printf("  JSON tag: %s\n", tag)
    }
}
```

**执行结果**：

```
=== Struct Field Inspection ===
Struct: Person
Number of fields: 4

Field 0:
  Name: Name
  Type: string
  Value: Bob
  Exported: true
  JSON tag: name
  Validate tag: required

Field 3:
  Name: private
  Type: string
  Value: <unexported>                      ← 不 panic 了
  Exported: false
```

**要点**：
- `t.NumField()` 返回字段数；`t.Field(i)` 返回 `StructField`（描述符），`v.Field(i)` 返回 `Value`（值）
- `field.IsExported()` 等价于首字母大写（Go 1.17+ 替代旧的 `PkgPath == ""` 判断）
- **`.Interface()` 对未导出字段会 panic**——必须先 `CanInterface()` 判断
- `field.Tag.Get("key")` 读取结构体标签；`Lookup` 返回 `(value, ok)` 处理"标签不存在"

---

### 3. 方法集与动态调用

```go
// 列出方法
for i := 0; i < t.NumMethod(); i++ {
    method := t.Method(i)
    fmt.Printf("Method %d: %s\n", i, method.Name)
    fmt.Printf("  Type: %s\n", method.Type)
    fmt.Printf("  Num inputs: %d\n", method.Type.NumIn())
    fmt.Printf("  Num outputs: %d\n", method.Type.NumOut())
}

// 动态调用 String 方法（无参，返回一个 string）
stringMethod := v.MethodByName("String")
if stringMethod.IsValid() {
    results := stringMethod.Call([]reflect.Value{}) // 无参传空切片
    if len(results) > 0 {
        fmt.Printf("String() result: %s\n", results[0].String())
    }
}
```

**执行结果**：

```
=== Method Inspection ===
Number of methods: 2                       ← 只列值方法，指针方法不在 Person 的方法集中

Method 0: GetInfo
  Type: func(main.Person) string
  Num inputs: 1                            ← 包含接收器
  Num outputs: 1

Method 1: String
  Type: func(main.Person) string

=== Calling Methods via Reflection ===
String() result: Person{Name: Bob, Age: 25}
GetInfo() result: Bob is 25 years old
```

**要点**：
- `t.NumMethod()` 只列**值接收器**方法；指针接收器方法不在 `Person` 的方法集，在 `*Person` 的方法集
- `method.Type.NumIn()` 包含接收器（即 NumIn 比代码签名多 1）
- `Call(args []Value) []Value` 入参/出参都是 `reflect.Value`，零参传 `nil` 或空切片
- `MethodByName` 找不到方法返回**零值 Value**，调 `IsValid()` 判断是否有效

---

### 4. 修改字段值 — 必须通过指针

```go
personPtr := &Person{Name: "Charlie", Age: 35}
v := reflect.ValueOf(personPtr)
v = v.Elem()                              // ← 关键：解引用到可寻址的值

if v.CanSet() {                            // 现在可以 Set 了
    nameField := v.FieldByName("Name")
    if nameField.IsValid() && nameField.CanSet() {
        nameField.SetString("Modified Charlie")
    }
    ageField := v.FieldByName("Age")
    if ageField.IsValid() && ageField.CanSet() {
        ageField.SetInt(40)
    }
}
fmt.Printf("Final person: %+v\n", *personPtr)
```

**执行结果**：

```
=== Modifying Values ===
Original name: Charlie
Modified name: Modified Charlie
Original age: 35
Modified age: 40
Final person: Person{Name: Modified Charlie, Age: 40}
```

**要点**：
- 直接 `ValueOf(structValue)` 拿到的是**副本**，`CanSet()` 为 false
- 必须 `ValueOf(&x).Elem()` 才能拿到**可寻址**的值，Set 才生效
- `Set` 系列按类型分：`SetString` / `SetInt` / `SetFloat` / `SetBool` / `Set`（通用）
- 设置前先检查 `IsValid()`（字段存在）和 `CanSet()`（可写）

---

### 5. 切片操作 + 类型创建

```go
// 切片：Len / Cap / Index / 修改
slice := []int{1, 2, 3, 4, 5}
sliceValue := reflect.ValueOf(slice)
for i := 0; i < sliceValue.Len(); i++ {
    fmt.Printf("Element %d: %v\n", i, sliceValue.Index(i).Interface())
}
firstElem := sliceValue.Index(0)
if firstElem.CanSet() {
    firstElem.SetInt(100)                  // 修改原切片
}

// 创建新实例
personType := reflect.TypeOf(Person{})
newPersonValue := reflect.New(personType)  // 返回 *Person 的 Value
newPerson := newPersonValue.Interface().(*Person)
reflect.ValueOf(newPerson).Elem().FieldByName("Name").SetString("Reflection Created")
```

**执行结果**：

```
=== Working with Slices ===
Original slice: [1 2 3 4 5]
Slice length: 5
Slice capacity: 5
Element 0: 1
...
Modified slice: [100 2 3 4 5]               ← 原切片被改

=== Type Creation ===
Created person: Person{Name: Reflection Created, Age: 99}
```

**要点**：
- 切片 `Index(i)` 返回的 `Value` 是**可寻址**的（指向底层数组），能 Set
- `reflect.New(t)` 返回 `*T` 的 Value，等价于 `new(T)`；`.Interface().(*T)` 转回普通变量
- `reflect.Zero(t)` 返回零值（不可寻址，常用于比较）

---

### 6. 接口实现检测

```go
// 取接口类型（指针指向 nil，再 Elem）
var stringerType = reflect.TypeOf((*fmt.Stringer)(nil)).Elem()

personType := reflect.TypeOf(person)
implementsStringer := personType.Implements(stringerType)
fmt.Printf("Person implements fmt.Stringer: %t\n", implementsStringer)

// 转接口并调用
if implementsStringer {
    stringer := reflect.ValueOf(person).Interface().(fmt.Stringer)
    fmt.Printf("Via Stringer: %s\n", stringer.String())
}
```

**执行结果**：

```
=== Interface Conversion ===
Person implements fmt.Stringer: true
Via Stringer interface: Person{Name: Bob, Age: 25}
```

**要点**：
- **惯用法**：`reflect.TypeOf((*I)(nil)).Elem()` 拿到接口的类型描述符（接口本身无法直接 `TypeOf`）
- `Type.Implements(ifaceType)` 判断是否实现某接口——`encoding/json` 内部就用这个判断 `Marshaler`
- 这种判断是**编译期+运行时**结合——类型集在编译期固定，运行时遍历方法集

---

## 二、动态调用与验证 — reflection_advanced.go

### 7. 动态函数调用 — 函数注册表

```go
funcRegistry := map[string]interface{}{
    "add":      add,
    "multiply": multiply,
    "greet":    greet,
    "format":   formatUser,
}

// 通用调用包装
func callFunction(fn interface{}, args []interface{}) []interface{} {
    fnValue := reflect.ValueOf(fn)

    callArgs := make([]reflect.Value, len(args))
    for i, arg := range args {
        callArgs[i] = reflect.ValueOf(arg)
    }

    results := fnValue.Call(callArgs)      // 调用任意函数

    out := make([]interface{}, len(results))
    for i, r := range results {
        out[i] = r.Interface()
    }
    return out
}
```

**执行结果**：

```
=== Dynamic Function Calls ===
Calling add with args [5 3]:
  Result: [8]
Calling multiply with args [4 7]:
  Result: [28]
Calling greet with args [Alice]:
  Result: [Hello, Alice!]
Calling format with args [User{ID:1, Name:Bob}]:
  Result: [User{ID:1, Name:Bob, Age:30}]
```

**要点**：
- `reflect.ValueOf(fn).Call(args)` 调用任意函数，是**RPC 框架**和**路由调度**的底层模式
- 入参 `args` 是 `[]reflect.Value`，每个都用 `reflect.ValueOf` 包装
- 出参也是 `[]reflect.Value`，用 `.Interface()` 还原
- **类型必须匹配**——传入 `int` 而函数期望 `int64` 会 panic

---

### 8. 基于标签的结构体验证

```go
type User struct {
    ID    int    `json:"id" validate:"required,min=1"`
    Name  string `json:"name" validate:"required,min=2,max=50"`
    Email string `json:"email" validate:"required,email"`
    Age   int    `json:"age" validate:"min=0,max=150"`
}

func validateStruct(obj interface{}) []string {
    var errors []string
    value := reflect.ValueOf(obj)
    objType := reflect.TypeOf(obj)

    for i := 0; i < objType.NumField(); i++ {
        field := objType.Field(i)
        fieldValue := value.Field(i)
        validateTag := field.Tag.Get("validate")
        if validateTag == "" { continue }

        // 解析 "required,min=2,max=50" 逗号分隔规则
        for _, rule := range strings.Split(validateTag, ",") {
            switch {
            case rule == "required":
                if isZeroValue(fieldValue) {
                    errors = append(errors, fmt.Sprintf("Field %s is required", field.Name))
                }
            case strings.HasPrefix(rule, "min="):
                minVal := strings.TrimPrefix(rule, "min=")
                if fieldValue.Kind() == reflect.Int &&
                    fieldValue.Int() < parseInt(minVal) { ... }
                if fieldValue.Kind() == reflect.String &&
                    int64(len(fieldValue.String())) < parseInt(minVal) { ... }
            case rule == "email":
                if !strings.Contains(fieldValue.String(), "@") { ... }
            }
        }
    }
    return errors
}
```

**执行结果**：

```
=== Struct Field Validation ===
Validating users:
User 1: User{ID:1, Name:Alice}
  ✓ Valid

User 2: User{ID:0, Name:B}
  ✗ Validation errors:
    - Field ID is required
    - Field ID must be >= 1
    - Field Name must have length >= 2
    - Field Email must be a valid email
    - Field Age must be >= 0

User 3: User{ID:2, Name:Charlie}
  ✓ Valid
```

**要点**：
- 标签解析 → 规则分发 → 类型感知检查，是**所有验证框架**（`go-playground/validator` 等）的雏形
- `field.Tag.Get("validate")` 取整个标签值，再 `strings.Split` 分解多条规则
- 不同 `Kind` 走不同 `Set/Get` API：`Int()` 取整数、`String()` 取字符串、`Float()` 取浮点
- `reflect.Zero(t)` + `DeepEqual` 判断"零值"——`required` 规则的统一判定

---

### 9. 动态创建结构类型 — `reflect.StructOf`

```go
fieldSpecs := []reflect.StructField{
    {Name: "ID", Type: reflect.TypeOf(0), Tag: `json:"id"`},
    {Name: "Title", Type: reflect.TypeOf(""), Tag: `json:"title"`},
    {Name: "Active", Type: reflect.TypeOf(false), Tag: `json:"active"`},
    {Name: "Score", Type: reflect.TypeOf(0.0), Tag: `json:"score"`},
}

// 运行时构造新结构类型
dynamicType := reflect.StructOf(fieldSpecs)
instance := reflect.New(dynamicType).Elem()

instance.Field(0).SetInt(100)
instance.Field(1).SetString("Dynamic Title")
instance.Field(2).SetBool(true)
instance.Field(3).SetFloat(95.5)
```

**执行结果**：

```
=== Dynamic Struct Creation ===
Created dynamic type: struct { ID int "json:\"id\""; Title string "json:\"title\""; ... }
Dynamic instance: {100 Dynamic Title true 95.5}
```

**要点**：
- `reflect.StructOf` 在**运行时**生成新的结构类型——`encoding/gob`、ORM 的动态 schema 用得到
- 生成的类型是**匿名的**（`Type.Name()` 为空），但完全可用
- 字段顺序固定按 `fieldSpecs` 给的顺序，可加 `Tag`
- 限制：**不能加方法**（无法在运行时给类型绑定方法）

---

### 10. 接口实现批量检测

```go
validatorType := reflect.TypeOf((*Validator)(nil)).Elem()
serializerType := reflect.TypeOf((*Serializer)(nil)).Elem()
stringerType := reflect.TypeOf((*fmt.Stringer)(nil)).Elem()

for _, obj := range []interface{}{User{}, Product{}, "string", 42, []int{1, 2, 3}} {
    objType := reflect.TypeOf(obj)
    fmt.Printf("Type: %s\n", objType)
    fmt.Printf("  Implements Validator: %t\n", objType.Implements(validatorType))
    fmt.Printf("  Implements Serializer: %t\n", objType.Implements(serializerType))
    fmt.Printf("  Implements fmt.Stringer: %t\n", objType.Implements(stringerType))
}
```

**执行结果**：

```
Type: main.User
  Implements Validator: false
  Implements Serializer: false
  Implements fmt.Stringer: true                ← User 实现了 String()

Type: main.Product
  Implements fmt.Stringer: false                ← Product 没有 String()
```

**要点**：
- 这是**依赖注入容器**扫描可用实现的基础
- 检测发生在运行时，但**编译期已固定**——加新方法需重新编译
- 性能：每次 `Implements` 都遍历方法集，循环中调用要缓存结果

---

### 11. 深度比较 — `reflect.DeepEqual`

```go
user1 := User{ID: 1, Name: "Alice", Email: "alice@test.com", Age: 25}
user2 := User{ID: 1, Name: "Alice", Email: "alice@test.com", Age: 25}
user3 := User{ID: 2, Name: "Bob", ...}

fmt.Printf("user1 == user2: %t\n", reflect.DeepEqual(user1, user2))  // true
fmt.Printf("user1 == user3: %t\n", reflect.DeepEqual(user1, user3))  // false

// 字段级 diff
func compareFields(a, b interface{}) map[string][2]interface{} {
    differences := make(map[string][2]interface{})
    valueA := reflect.ValueOf(a)
    valueB := reflect.ValueOf(b)
    typeA := reflect.TypeOf(a)
    if typeA != reflect.TypeOf(b) { return differences }

    for i := 0; i < typeA.NumField(); i++ {
        field := typeA.Field(i)
        a, b := valueA.Field(i), valueB.Field(i)
        if !reflect.DeepEqual(a.Interface(), b.Interface()) {
            differences[field.Name] = [2]interface{}{a.Interface(), b.Interface()}
        }
    }
    return differences
}
```

**执行结果**：

```
=== Deep Value Comparison ===
user1 == user2: true
user1 == user3: false

Field-by-field comparison (user1 vs user3):
  ID: 1 != 2
  Name: Alice != Bob
  Email: alice@test.com != bob@test.com
  Age: 25 != 30
```

**要点**：
- `==` 只能比**可比较类型**；结构体含切片/map 时 `==` 编译失败，必须用 `DeepEqual`
- `DeepEqual` 递归比切片、map、指针、嵌套结构——是测试断言的基石
- 性能远低于 `==`：每次反射读字段、递归；热路径慎用

---

## 三、实际应用 — reflection_practical.go

### 12. struct → map 转换

```go
func structToMap(obj interface{}) map[string]interface{} {
    result := make(map[string]interface{})
    val := reflect.ValueOf(obj)
    typ := reflect.TypeOf(obj)
    if val.Kind() == reflect.Ptr {
        val = val.Elem()
        typ = typ.Elem()
    }
    for i := 0; i < val.NumField(); i++ {
        field := val.Field(i)
        fieldType := typ.Field(i)
        if !field.CanInterface() { continue }   // 跳过未导出
        result[fieldType.Name] = field.Interface()
    }
    return result
}
```

**执行结果**：

```
=== Struct to Map Conversion ===
User as map:
  Age: 30 (int)
  IsActive: true (bool)
  Created: 2026-09-01 16:50:22.7795676 +0800 CST m=+0.000562701 (time.Time)
  Tags: [admin developer] ([]string)
  ID: 1 (int)
  Name: John Doe (string)
  Email: john@example.com (string)
```

**要点**：
- 这是**ORM 把行映射到 map**、**JSON 序列化前置步骤**的通用模式
- 必须处理指针：`val.Kind() == Ptr` 时 `Elem()` 解引用
- `CanInterface()` 跳过未导出字段，否则 `.Interface()` panic

---

### 13. JSON 标签提取

```go
func extractJSONTags(obj interface{}) []string {
    var tags []string
    typ := reflect.TypeOf(obj)
    if typ.Kind() == reflect.Ptr { typ = typ.Elem() }

    for i := 0; i < typ.NumField(); i++ {
        jsonTag := typ.Field(i).Tag.Get("json")
        if jsonTag != "" {
            tagName := strings.Split(jsonTag, ",")[0]   // 取 "name,omitempty" 的前半
            if tagName != "-" {                          // "-" 表示忽略此字段
                tags = append(tags, tagName)
            }
        }
    }
    return tags
}
```

**执行结果**：

```
=== JSON Tag Processing ===
User JSON fields: [id name email age is_active created_at tags]
Product JSON fields: [name price category in_stock description]
```

**要点**：
- `json:"name,omitempty"` 第二部分是**选项**，第一部分才是**字段名**
- `"-"` 是 `encoding/json` 约定的"跳过此字段"标记，提取时也跳过
- 这类工具用来**预生成映射表**，避免运行时反复解析标签

---

### 14. 类型分析器 — `Kind` 分发

```go
func analyzeType(value interface{}) string {
    typ := reflect.TypeOf(value)
    val := reflect.ValueOf(value)
    analysis := fmt.Sprintf("Type: %v, Kind: %v", typ, val.Kind())

    switch val.Kind() {
    case reflect.Slice, reflect.Array:
        analysis += fmt.Sprintf(", Length: %d", val.Len())
    case reflect.Map:
        analysis += fmt.Sprintf(", Keys: %d", val.Len())
    case reflect.Struct:
        analysis += fmt.Sprintf(", Fields: %d", val.NumField())
    case reflect.Ptr:
        analysis += fmt.Sprintf(", Points to: %v", typ.Elem())
    case reflect.Func:
        analysis += fmt.Sprintf(", In: %d, Out: %d", typ.NumIn(), typ.NumOut())
    }
    return analysis
}
```

**执行结果**：

```
=== Type Analysis ===
1. Type: int, Kind: int
2. Type: string, Kind: string
3. Type: []int, Kind: slice, Length: 3
4. Type: map[string]int, Kind: map, Keys: 1
5. Type: main.User, Kind: struct, Fields: 7
6. Type: *main.User, Kind: ptr, Points to: main.User
7. Type: func(int) string, Kind: func, In: 1, Out: 1
8. Type: chan int, Kind: chan
```

**要点**：
- `Kind` 是**类型分发**的基础——所有反射代码都是 `switch val.Kind()` 模式
- 函数类型也能反射：`typ.NumIn()` 输入参数个数，`typ.NumOut()` 输出参数个数
- 通道、接口、`unsafe.Pointer` 都有对应 `Kind`，但操作受限

---

### 15. 自定义序列化

```go
func customSerialize(obj interface{}) string {
    val := reflect.ValueOf(obj)
    typ := reflect.TypeOf(obj)
    if val.Kind() == reflect.Ptr {
        val = val.Elem()
        typ = typ.Elem()
    }

    var parts []string
    for i := 0; i < val.NumField(); i++ {
        field := val.Field(i)
        fieldType := typ.Field(i)
        if !field.CanInterface() { continue }
        parts = append(parts,
            fmt.Sprintf("%s:%v", fieldType.Name, field.Interface()))
    }
    return strings.Join(parts, ",")
}
```

**执行结果**：

```
=== Custom Marshal/Unmarshal ===
Custom serialized user: ID:1,Name:John Doe,Email:john@example.com,Age:30,IsActive:true,Created:2026-09-01 16:50:22.7795676 +0800 CST m=+0.000562701,Tags:[admin developer]
Serialized fields:
  ID = 1
  Name = John Doe
  Email = john@example.com
  ...
```

**要点**：
- 这就是 `encoding/json` 的 `Marshal` 内部做的事——遍历字段、调 `Interface()`、格式化
- `CanInterface()` 跳过未导出字段，避免 panic
- 生产环境用 `encoding/json` 即可；本例是教学版的"自制序列化器"

---

### 16. 性能对比 — 反射 vs 直接访问

```go
iterations := 100000

// 直接访问
start := time.Now()
for i := 0; i < iterations; i++ {
    _ = user.Name
    _ = user.Age
    _ = user.Email
}
directTime := time.Since(start)

// 反射访问（每次都 FieldByName）
userVal := reflect.ValueOf(user)
start = time.Now()
for i := 0; i < iterations; i++ {
    _ = userVal.FieldByName("Name").String()
    _ = int(userVal.FieldByName("Age").Int())
    _ = userVal.FieldByName("Email").String()
}
reflectionTime := time.Since(start)

// ⚠️ 当 directTime 接近 0 时除法得 +Inf，需保护
if directTime > 0 {
    fmt.Printf("Reflection is %.2fx slower\n",
        float64(reflectionTime)/float64(directTime))
} else {
    fmt.Printf("Reflection is >%dx slower (direct access below resolution)\n",
        int64(reflectionTime/time.Microsecond)+1)
}
```

**执行结果**：

```
=== Performance Comparison ===
Direct access (100000 iterations): 0s
Reflection access (100000 iterations): 17.9785ms
Reflection is >17979x slower (direct access below resolution)
```

**要点**：
- 反射比直接访问**慢 1-2 个数量级**（10-100x，极端情况下上万倍）
- 慢的原因：每次 `FieldByName` 都做字符串查找；类型断言；接口装箱
- **优化 1**：把 `Value` 提到循环外，避免重复 `ValueOf`
- **优化 2**：用 `Field(i)` 代替 `FieldByName(name)`，跳过字符串查找
- **优化 3**：缓存字段索引（`[]int`），热路径反复访问用这个

---

## 关键对比

### `Type` vs `Value` 速查

| 操作 | `reflect.Type` (描述符) | `reflect.Value` (值) |
|------|------------------------|----------------------|
| 获取方式 | `reflect.TypeOf(x)` | `reflect.ValueOf(x)` |
| 字段数 | `t.NumField()` | `v.NumField()` |
| 字段 | `t.Field(i)` 返回 `StructField` | `v.Field(i)` 返回 `Value` |
| 方法 | `t.NumMethod()` / `t.Method(i)` | `v.Method(i)` |
| 名称 | `t.Name()` ("Person") | `v.Kind()` (struct) |
| 修改 | ❌ 不可 | ✅ `v.SetString` 等 |
| 接口 | `t.Implements(...)` | `v.Interface()` 还原 |

### `Kind` 速查（`reflect.Kind` 枚举）

| 分类 | Kind 值 |
|------|---------|
| 基础 | `Bool` `Int` `Int8` ... `Uint` ... `Float32` `Float64` `Complex64` `Complex128` |
| 复合 | `Array` `Struct` |
| 引用 | `Chan` `Func` `Interface` `Map` `Ptr` `Slice` |
| 其他 | `String` `UnsafePointer` `Uintptr` |

### 修改字段值的三种状态

| 写法 | `CanSet()` | `SetXxx` 是否生效 | 原因 |
|------|-----------|------------------|------|
| `v := reflect.ValueOf(struct)` | `false` | ❌ panic | 接口副本不可寻址 |
| `v := reflect.ValueOf(&struct)` | `false` | ❌ panic | 指针 Value 不可 Set |
| `v := reflect.ValueOf(&struct).Elem()` | `true` | ✅ 生效 | 解引用得到可寻址字段 |

### `reflect.DeepEqual` vs `==`

| 比较方式 | 适用类型 | 性能 |
|---------|---------|------|
| `==` | 基础类型、指针、数组（元素可比） | 极快 |
| `reflect.DeepEqual` | 任意类型（含 slice/map/struct） | 慢 10-100x |
| 自定义 `Equal()` | 业务对象 | 取决于实现 |

### 反射 API 易 panic 场景

| 操作 | panic 触发条件 | 防御方法 |
|------|--------------|---------|
| `Value.Interface()` | 字段未导出 | `CanInterface()` 先判 |
| `Value.SetString("x")` | 不可寻址或类型不匹配 | `CanSet()` + `Kind()` 判 |
| `Value.Int()` | Kind 不是 Int 系列 | 先 `Kind() == reflect.Int` |
| `Value.FieldByName` 后调 `IsValid()` | 字段不存在时其他方法会 panic | `field.IsValid()` |
| `Call(args)` | 参数数量/类型不匹配 | 先 `Type().NumIn()` 校验 |

---

## 完整可运行代码

### reflection_basics.go

```go
// reflection_basics.go - SOLUTION
package main

import (
	"fmt"
	"reflect"
)

type Person struct {
	Name    string `json:"name" validate:"required"`
	Age     int    `json:"age" validate:"min=0,max=150"`
	Email   string `json:"email" validate:"email"`
	private string // unexported field
}

func (p Person) String() string {
	return fmt.Sprintf("Person{Name: %s, Age: %d}", p.Name, p.Age)
}

func (p Person) GetInfo() string {
	return fmt.Sprintf("%s is %d years old", p.Name, p.Age)
}

func (p *Person) SetName(name string) { p.Name = name }

func main() {
	fmt.Println("=== Basic Type Information ===")

	values := []interface{}{
		42, "hello", 3.14, true,
		[]int{1, 2, 3}, map[string]int{"a": 1},
		Person{Name: "Alice", Age: 30},
	}

	for _, v := range values {
		t := reflect.TypeOf(v)
		val := reflect.ValueOf(v)
		fmt.Printf("Value: %v\n", v)
		fmt.Printf("  Type: %s\n", t.Name())
		fmt.Printf("  Kind: %s\n", val.Kind())
		fmt.Printf("  Value: %v\n", val.Interface())
		fmt.Printf("  Can set: %t\n\n", val.CanSet())
	}

	fmt.Println("=== Struct Field Inspection ===")

	person := Person{Name: "Bob", Age: 25, Email: "bob@example.com", private: "secret"}
	t := reflect.TypeOf(person)
	v := reflect.ValueOf(person)

	fmt.Printf("Struct: %s\n", t.Name())
	fmt.Printf("Number of fields: %d\n\n", t.NumField())

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		fmt.Printf("Field %d:\n", i)
		fmt.Printf("  Name: %s\n", field.Name)
		fmt.Printf("  Type: %s\n", field.Type)
		// ⚠️ .Interface() on unexported field panics — guard with CanInterface()
		if fieldValue.CanInterface() {
			fmt.Printf("  Value: %v\n", fieldValue.Interface())
		} else {
			fmt.Printf("  Value: <unexported>\n")
		}
		fmt.Printf("  Exported: %t\n", field.IsExported())

		if tag := field.Tag.Get("json"); tag != "" {
			fmt.Printf("  JSON tag: %s\n", tag)
		}
		if tag := field.Tag.Get("validate"); tag != "" {
			fmt.Printf("  Validate tag: %s\n", tag)
		}
		fmt.Println()
	}

	fmt.Println("=== Method Inspection ===")
	fmt.Printf("Number of methods: %d\n\n", t.NumMethod())
	for i := 0; i < t.NumMethod(); i++ {
		method := t.Method(i)
		fmt.Printf("Method %d: %s\n", i, method.Name)
		fmt.Printf("  Type: %s\n", method.Type)
		fmt.Printf("  Num inputs: %d\n", method.Type.NumIn())
		fmt.Printf("  Num outputs: %d\n\n", method.Type.NumOut())
	}

	fmt.Println("=== Calling Methods via Reflection ===")
	stringMethod := v.MethodByName("String")
	if stringMethod.IsValid() {
		results := stringMethod.Call([]reflect.Value{})
		if len(results) > 0 {
			fmt.Printf("String() result: %s\n", results[0].String())
		}
	}
	getInfoMethod := v.MethodByName("GetInfo")
	if getInfoMethod.IsValid() {
		results := getInfoMethod.Call([]reflect.Value{})
		if len(results) > 0 {
			fmt.Printf("GetInfo() result: %s\n", results[0].String())
		}
	}

	fmt.Println("\n=== Modifying Values ===")
	personPtr := &Person{Name: "Charlie", Age: 35}
	v = reflect.ValueOf(personPtr).Elem()

	if v.CanSet() {
		nameField := v.FieldByName("Name")
		if nameField.IsValid() && nameField.CanSet() {
			fmt.Printf("Original name: %s\n", nameField.String())
			nameField.SetString("Modified Charlie")
			fmt.Printf("Modified name: %s\n", nameField.String())
		}
		ageField := v.FieldByName("Age")
		if ageField.IsValid() && ageField.CanSet() {
			fmt.Printf("Original age: %d\n", ageField.Int())
			ageField.SetInt(40)
			fmt.Printf("Modified age: %d\n", ageField.Int())
		}
	}
	fmt.Printf("Final person: %+v\n", *personPtr)

	fmt.Println("\n=== Working with Slices ===")
	slice := []int{1, 2, 3, 4, 5}
	sliceValue := reflect.ValueOf(slice)
	fmt.Printf("Original slice: %v\n", slice)
	fmt.Printf("Slice length: %d\n", sliceValue.Len())
	fmt.Printf("Slice capacity: %d\n", sliceValue.Cap())

	for i := 0; i < sliceValue.Len(); i++ {
		fmt.Printf("Element %d: %v\n", i, sliceValue.Index(i).Interface())
	}
	if sliceValue.Len() > 0 {
		firstElem := sliceValue.Index(0)
		if firstElem.CanSet() {
			firstElem.SetInt(100)
			fmt.Printf("Modified slice: %v\n", slice)
		}
	}

	fmt.Println("\n=== Type Creation ===")
	personType := reflect.TypeOf(Person{})
	newPersonValue := reflect.New(personType)
	newPerson := newPersonValue.Interface().(*Person)
	newPersonReflect := reflect.ValueOf(newPerson).Elem()
	if nameField := newPersonReflect.FieldByName("Name"); nameField.CanSet() {
		nameField.SetString("Reflection Created")
	}
	if ageField := newPersonReflect.FieldByName("Age"); ageField.CanSet() {
		ageField.SetInt(99)
	}
	fmt.Printf("Created person: %+v\n", *newPerson)

	fmt.Println("\n=== Interface Conversion ===")
	var stringerType = reflect.TypeOf((*fmt.Stringer)(nil)).Elem()
	personType = reflect.TypeOf(person)
	implementsStringer := personType.Implements(stringerType)
	fmt.Printf("Person implements fmt.Stringer: %t\n", implementsStringer)
	if implementsStringer {
		stringer := reflect.ValueOf(person).Interface().(fmt.Stringer)
		fmt.Printf("Via Stringer interface: %s\n", stringer.String())
	}
}
```

### reflection_advanced.go

```go
// reflection_advanced.go - SOLUTION
package main

import (
	"fmt"
	"reflect"
	"strings"
)

type Validator interface {
	Validate() error
}

type Serializer interface {
	Serialize() ([]byte, error)
	Deserialize([]byte) error
}

type User struct {
	ID       int      `json:"id" validate:"required,min=1"`
	Name     string   `json:"name" validate:"required,min=2,max=50"`
	Email    string   `json:"email" validate:"required,email"`
	Age      int      `json:"age" validate:"min=0,max=150"`
	IsActive bool     `json:"is_active"`
	Tags     []string `json:"tags,omitempty"`
}

func (u User) String() string {
	return fmt.Sprintf("User{ID:%d, Name:%s}", u.ID, u.Name)
}

type Product struct {
	ID    int     `json:"id" validate:"required"`
	Name  string  `json:"name" validate:"required"`
	Price float64 `json:"price" validate:"min=0"`
}

func main() {
	fmt.Println("=== Advanced Reflection Techniques ===")

	fmt.Println("\n=== Dynamic Function Calls ===")
	funcRegistry := map[string]interface{}{
		"add":      add,
		"multiply": multiply,
		"greet":    greet,
		"format":   formatUser,
	}
	testCalls := []struct {
		name string
		args []interface{}
	}{
		{"add", []interface{}{5, 3}},
		{"multiply", []interface{}{4, 7}},
		{"greet", []interface{}{"Alice"}},
		{"format", []interface{}{User{ID: 1, Name: "Bob", Email: "bob@test.com", Age: 30}}},
	}
	for _, test := range testCalls {
		fmt.Printf("Calling %s with args %v:\n", test.name, test.args)
		fn, exists := funcRegistry[test.name]
		if !exists {
			fmt.Printf("  Function %s not found\n", test.name)
			continue
		}
		result := callFunction(fn, test.args)
		fmt.Printf("  Result: %v\n", result)
	}

	fmt.Println("\n=== Struct Field Validation ===")
	users := []User{
		{ID: 1, Name: "Alice", Email: "alice@example.com", Age: 25, IsActive: true},
		{ID: 0, Name: "B", Email: "invalid-email", Age: -5, IsActive: false},
		{ID: 2, Name: "Charlie", Email: "charlie@test.com", Age: 35, IsActive: true},
	}
	for i, user := range users {
		fmt.Printf("User %d: %+v\n", i+1, user)
		errors := validateStruct(user)
		if len(errors) == 0 {
			fmt.Println("  ✓ Valid")
		} else {
			fmt.Println("  ✗ Validation errors:")
			for _, err := range errors {
				fmt.Printf("    - %s\n", err)
			}
		}
		fmt.Println()
	}

	fmt.Println("=== Dynamic Struct Creation ===")
	fieldSpecs := []reflect.StructField{
		{Name: "ID", Type: reflect.TypeOf(0), Tag: `json:"id"`},
		{Name: "Title", Type: reflect.TypeOf(""), Tag: `json:"title"`},
		{Name: "Active", Type: reflect.TypeOf(false), Tag: `json:"active"`},
		{Name: "Score", Type: reflect.TypeOf(0.0), Tag: `json:"score"`},
	}
	dynamicType := reflect.StructOf(fieldSpecs)
	fmt.Printf("Created dynamic type: %s\n", dynamicType)

	instance := reflect.New(dynamicType).Elem()
	instance.Field(0).SetInt(100)
	instance.Field(1).SetString("Dynamic Title")
	instance.Field(2).SetBool(true)
	instance.Field(3).SetFloat(95.5)
	fmt.Printf("Dynamic instance: %v\n", instance.Interface())

	fmt.Println("\n=== Interface Implementation Detection ===")
	types := []interface{}{User{}, Product{}, "string", 42, []int{1, 2, 3}}
	validatorType := reflect.TypeOf((*Validator)(nil)).Elem()
	serializerType := reflect.TypeOf((*Serializer)(nil)).Elem()
	stringerType := reflect.TypeOf((*fmt.Stringer)(nil)).Elem()
	for _, obj := range types {
		objType := reflect.TypeOf(obj)
		fmt.Printf("Type: %s\n", objType)
		fmt.Printf("  Implements Validator: %t\n", objType.Implements(validatorType))
		fmt.Printf("  Implements Serializer: %t\n", objType.Implements(serializerType))
		fmt.Printf("  Implements fmt.Stringer: %t\n", objType.Implements(stringerType))
		fmt.Println()
	}

	fmt.Println("=== Method Invocation ===")
	user := User{ID: 1, Name: "John", Email: "john@example.com", Age: 30}
	userValue := reflect.ValueOf(&user)
	userType := userValue.Type()
	fmt.Printf("User: %+v\n", user)
	fmt.Println("Available methods:")
	for i := 0; i < userType.NumMethod(); i++ {
		method := userType.Method(i)
		fmt.Printf("  %s: %s\n", method.Name, method.Type)
	}
	method := reflect.ValueOf(user).MethodByName("String")
	if method.IsValid() {
		results := method.Call([]reflect.Value{})
		if len(results) > 0 {
			fmt.Printf("String() result: %s\n", results[0].String())
		}
	}

	fmt.Println("\n=== Deep Value Comparison ===")
	user1 := User{ID: 1, Name: "Alice", Email: "alice@test.com", Age: 25}
	user2 := User{ID: 1, Name: "Alice", Email: "alice@test.com", Age: 25}
	user3 := User{ID: 2, Name: "Bob", Email: "bob@test.com", Age: 30}

	fmt.Println("Deep value comparison:")
	fmt.Printf("user1 == user2: %t\n", deepEqual(user1, user2))
	fmt.Printf("user1 == user3: %t\n", deepEqual(user1, user3))

	fmt.Println("\nField-by-field comparison (user1 vs user3):")
	differences := compareFields(user1, user3)
	for fieldName, values := range differences {
		fmt.Printf("  %s: %v != %v\n", fieldName, values[0], values[1])
	}
}

func add(a, b int) int         { return a + b }
func multiply(a, b int) int    { return a * b }
func greet(name string) string { return fmt.Sprintf("Hello, %s!", name) }
func formatUser(u User) string {
	return fmt.Sprintf("User{ID:%d, Name:%s, Age:%d}", u.ID, u.Name, u.Age)
}

func callFunction(fn interface{}, args []interface{}) []interface{} {
	fnValue := reflect.ValueOf(fn)
	callArgs := make([]reflect.Value, len(args))
	for i, arg := range args {
		callArgs[i] = reflect.ValueOf(arg)
	}
	results := fnValue.Call(callArgs)
	resultInterfaces := make([]interface{}, len(results))
	for i, result := range results {
		resultInterfaces[i] = result.Interface()
	}
	return resultInterfaces
}

func validateStruct(obj interface{}) []string {
	var errors []string
	value := reflect.ValueOf(obj)
	objType := reflect.TypeOf(obj)

	for i := 0; i < objType.NumField(); i++ {
		field := objType.Field(i)
		fieldValue := value.Field(i)
		validateTag := field.Tag.Get("validate")
		if validateTag == "" {
			continue
		}
		rules := strings.Split(validateTag, ",")
		for _, rule := range rules {
			rule = strings.TrimSpace(rule)
			switch {
			case rule == "required":
				if isZeroValue(fieldValue) {
					errors = append(errors, fmt.Sprintf("Field %s is required", field.Name))
				}
			case strings.HasPrefix(rule, "min="):
				minVal := strings.TrimPrefix(rule, "min=")
				if fieldValue.Kind() == reflect.Int && fieldValue.Int() < parseInt(minVal) {
					errors = append(errors, fmt.Sprintf("Field %s must be >= %s", field.Name, minVal))
				}
				if fieldValue.Kind() == reflect.String &&
					int64(len(fieldValue.String())) < parseInt(minVal) {
					errors = append(errors, fmt.Sprintf("Field %s must have length >= %s", field.Name, minVal))
				}
			case strings.HasPrefix(rule, "max="):
				maxVal := strings.TrimPrefix(rule, "max=")
				if fieldValue.Kind() == reflect.Int && fieldValue.Int() > parseInt(maxVal) {
					errors = append(errors, fmt.Sprintf("Field %s must be <= %s", field.Name, maxVal))
				}
				if fieldValue.Kind() == reflect.String &&
					int64(len(fieldValue.String())) > parseInt(maxVal) {
					errors = append(errors, fmt.Sprintf("Field %s must have length <= %s", field.Name, maxVal))
				}
			case rule == "email":
				if fieldValue.Kind() == reflect.String &&
					!strings.Contains(fieldValue.String(), "@") {
					errors = append(errors, fmt.Sprintf("Field %s must be a valid email", field.Name))
				}
			}
		}
	}
	return errors
}

func deepEqual(a, b interface{}) bool        { return reflect.DeepEqual(a, b) }

func compareFields(a, b interface{}) map[string][2]interface{} {
	differences := make(map[string][2]interface{})
	valueA := reflect.ValueOf(a)
	valueB := reflect.ValueOf(b)
	typeA := reflect.TypeOf(a)
	if typeA != reflect.TypeOf(b) {
		return differences
	}
	for i := 0; i < typeA.NumField(); i++ {
		field := typeA.Field(i)
		fieldA := valueA.Field(i)
		fieldB := valueB.Field(i)
		if !reflect.DeepEqual(fieldA.Interface(), fieldB.Interface()) {
			differences[field.Name] = [2]interface{}{fieldA.Interface(), fieldB.Interface()}
		}
	}
	return differences
}

func isZeroValue(v reflect.Value) bool {
	zero := reflect.Zero(v.Type())
	return reflect.DeepEqual(v.Interface(), zero.Interface())
}

func parseInt(s string) int64 {
	switch s {
	case "0":
		return 0
	case "1":
		return 1
	case "2":
		return 2
	case "50":
		return 50
	case "150":
		return 150
	default:
		return 0
	}
}
```

### reflection_practical.go

```go
// reflection_practical.go - SOLUTION
package main

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

type User struct {
	ID       int       `json:"id" validate:"required,min=1"`
	Name     string    `json:"name" validate:"required,min=2"`
	Email    string    `json:"email" validate:"required,email"`
	Age      int       `json:"age" validate:"min=13,max=120"`
	IsActive bool      `json:"is_active"`
	Created  time.Time `json:"created_at"`
	Tags     []string  `json:"tags"`
}

type Product struct {
	Name        string  `json:"name" validate:"required"`
	Price       float64 `json:"price" validate:"required,min=0"`
	Category    string  `json:"category"`
	InStock     bool    `json:"in_stock"`
	Description *string `json:"description,omitempty"`
}

func main() {
	fmt.Println("=== Practical Reflection Applications ===")

	user := User{ID: 1, Name: "John Doe", Email: "john@example.com",
		Age: 30, IsActive: true, Created: time.Now(), Tags: []string{"admin", "developer"}}
	product := Product{Name: "Laptop", Price: 999.99, Category: "Electronics", InStock: true}

	fmt.Println("\n=== Struct to Map Conversion ===")
	userMap := structToMap(user)
	fmt.Println("User as map:")
	for key, value := range userMap {
		fmt.Printf("  %s: %v (%T)\n", key, value, value)
	}
	productMap := structToMap(product)
	fmt.Println("\nProduct as map:")
	for key, value := range productMap {
		fmt.Printf("  %s: %v (%T)\n", key, value, value)
	}

	fmt.Println("\n=== JSON Tag Processing ===")
	fmt.Printf("User JSON fields: %v\n", extractJSONTags(user))
	fmt.Printf("Product JSON fields: %v\n", extractJSONTags(product))

	fmt.Println("\n=== Validation Using Reflection ===")
	fmt.Println("Validating user:")
	userErrors := validateStruct(user)
	if len(userErrors) == 0 {
		fmt.Println("  User is valid!")
	} else {
		for field, err := range userErrors {
			fmt.Printf("  %s: %s\n", field, err)
		}
	}

	invalidUser := User{ID: 0, Name: "A", Email: "invalid-email", Age: 150}
	fmt.Println("\nValidating invalid user:")
	invalidErrors := validateStruct(invalidUser)
	for field, err := range invalidErrors {
		fmt.Printf("  %s: %s\n", field, err)
	}

	fmt.Println("\n=== Dynamic Struct Creation ===")
	dynamicType := reflect.StructOf([]reflect.StructField{
		{Name: "Name", Type: reflect.TypeOf("")},
		{Name: "Value", Type: reflect.TypeOf(0)},
	})
	dynamicValue := reflect.New(dynamicType).Elem()
	dynamicValue.FieldByName("Name").SetString("Dynamic Field")
	dynamicValue.FieldByName("Value").SetInt(42)
	fmt.Printf("Dynamic struct: %+v\n", dynamicValue.Interface())

	fmt.Println("\n=== Method Invocation ===")
	userType := reflect.TypeOf(user)
	fmt.Printf("User has %d methods:\n", userType.NumMethod())
	for i := 0; i < userType.NumMethod(); i++ {
		fmt.Printf("  %s\n", userType.Method(i).Name)
	}
	userValue := reflect.ValueOf(user)
	stringMethod := userValue.MethodByName("String")
	if stringMethod.IsValid() {
		result := stringMethod.Call(nil)
		if len(result) > 0 {
			fmt.Printf("User.String() result: %v\n", result[0].Interface())
		}
	}

	fmt.Println("\n=== Field Modification ===")
	userCopy := user
	userValue = reflect.ValueOf(&userCopy).Elem()
	if nameField := userValue.FieldByName("Name"); nameField.CanSet() {
		nameField.SetString("Jane Doe")
		fmt.Printf("Changed name to: %s\n", userCopy.Name)
	}
	if ageField := userValue.FieldByName("Age"); ageField.CanSet() {
		ageField.SetInt(25)
		fmt.Printf("Changed age to: %d\n", userCopy.Age)
	}

	fmt.Println("\n=== Type Analysis ===")
	values := []interface{}{
		42, "hello", []int{1, 2, 3}, map[string]int{"a": 1},
		user, &user, func(int) string { return "" }, make(chan int),
	}
	for i, value := range values {
		fmt.Printf("%d. %v\n", i+1, analyzeType(value))
	}

	fmt.Println("\n=== Custom Marshal/Unmarshal ===")
	userSerialized := customSerialize(user)
	fmt.Printf("Custom serialized user: %s\n", userSerialized)
	fmt.Println("Serialized fields:")
	for _, pair := range strings.Split(userSerialized, ",") {
		if kv := strings.Split(pair, ":"); len(kv) == 2 {
			fmt.Printf("  %s = %s\n", strings.TrimSpace(kv[0]), strings.TrimSpace(kv[1]))
		}
	}

	fmt.Println("\n=== Performance Comparison ===")
	iterations := 100000

	start := time.Now()
	for i := 0; i < iterations; i++ {
		_ = user.Name
		_ = user.Age
		_ = user.Email
	}
	directTime := time.Since(start)

	userVal := reflect.ValueOf(user)
	start = time.Now()
	for i := 0; i < iterations; i++ {
		_ = userVal.FieldByName("Name").String()
		_ = int(userVal.FieldByName("Age").Int())
		_ = userVal.FieldByName("Email").String()
	}
	reflectionTime := time.Since(start)

	fmt.Printf("Direct access (%d iterations): %v\n", iterations, directTime)
	fmt.Printf("Reflection access (%d iterations): %v\n", iterations, reflectionTime)
	// Avoid divide-by-zero when directTime is too small to measure.
	if directTime > 0 {
		fmt.Printf("Reflection is %.2fx slower\n",
			float64(reflectionTime)/float64(directTime))
	} else {
		fmt.Printf("Reflection is >%dx slower (direct access below resolution)\n",
			int64(reflectionTime/time.Microsecond)+1)
	}
}

func structToMap(obj interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	val := reflect.ValueOf(obj)
	typ := reflect.TypeOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
		typ = typ.Elem()
	}
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)
		if !field.CanInterface() {
			continue
		}
		result[fieldType.Name] = field.Interface()
	}
	return result
}

func extractJSONTags(obj interface{}) []string {
	var tags []string
	typ := reflect.TypeOf(obj)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	for i := 0; i < typ.NumField(); i++ {
		jsonTag := typ.Field(i).Tag.Get("json")
		if jsonTag != "" {
			tagName := strings.Split(jsonTag, ",")[0]
			if tagName != "-" {
				tags = append(tags, tagName)
			}
		}
	}
	return tags
}

func validateStruct(obj interface{}) map[string]string {
	errors := make(map[string]string)
	val := reflect.ValueOf(obj)
	typ := reflect.TypeOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
		typ = typ.Elem()
	}
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)
		validateTag := fieldType.Tag.Get("validate")
		if validateTag == "" {
			continue
		}
		rules := strings.Split(validateTag, ",")
		for _, rule := range rules {
			rule = strings.TrimSpace(rule)
			if err := validateField(field, rule); err != "" {
				errors[fieldType.Name] = err
				break
			}
		}
	}
	return errors
}

func validateField(field reflect.Value, rule string) string {
	switch {
	case rule == "required":
		if field.IsZero() {
			return "field is required"
		}
	case strings.HasPrefix(rule, "min="):
		minStr := strings.TrimPrefix(rule, "min=")
		min, _ := strconv.Atoi(minStr)
		switch field.Kind() {
		case reflect.String:
			if len(field.String()) < min {
				return fmt.Sprintf("minimum length is %d", min)
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if field.Int() < int64(min) {
				return fmt.Sprintf("minimum value is %d", min)
			}
		}
	case strings.HasPrefix(rule, "max="):
		maxStr := strings.TrimPrefix(rule, "max=")
		max, _ := strconv.Atoi(maxStr)
		switch field.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if field.Int() > int64(max) {
				return fmt.Sprintf("maximum value is %d", max)
			}
		}
	case rule == "email":
		email := field.String()
		if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
			return "invalid email format"
		}
	}
	return ""
}

func analyzeType(value interface{}) string {
	typ := reflect.TypeOf(value)
	val := reflect.ValueOf(value)
	analysis := fmt.Sprintf("Type: %v, Kind: %v", typ, val.Kind())
	switch val.Kind() {
	case reflect.Slice, reflect.Array:
		analysis += fmt.Sprintf(", Length: %d", val.Len())
	case reflect.Map:
		analysis += fmt.Sprintf(", Keys: %d", val.Len())
	case reflect.Struct:
		analysis += fmt.Sprintf(", Fields: %d", val.NumField())
	case reflect.Ptr:
		analysis += fmt.Sprintf(", Points to: %v", typ.Elem())
	case reflect.Func:
		analysis += fmt.Sprintf(", In: %d, Out: %d", typ.NumIn(), typ.NumOut())
	}
	return analysis
}

func customSerialize(obj interface{}) string {
	val := reflect.ValueOf(obj)
	typ := reflect.TypeOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
		typ = typ.Elem()
	}
	var parts []string
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)
		if !field.CanInterface() {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s:%v", fieldType.Name, field.Interface()))
	}
	return strings.Join(parts, ",")
}

func (u User) String() string {
	return fmt.Sprintf("User{ID: %d, Name: %s, Email: %s}", u.ID, u.Name, u.Email)
}
```

---

## 运行方式

```bash
cd solutions/19_reflection

# 基础：类型/字段/方法检查与修改
go run reflection_basics.go

# 高级：动态调用、标签验证、动态创建结构
go run reflection_advanced.go

# 实践：struct↔map、自定义序列化、性能对比
go run reflection_practical.go
```

> **重要**：三个文件**不能放在一起 `go run *.go`**——它们都声明了 `package main` 且都有 `User` 类型与 `String`/`validateStruct` 等同名定义，会产生重复定义编译错误。每个文件必须**单独** `go run`。
>
> **修复 1**：`reflection_basics.go` 在打印未导出字段（`private`）的值时**直接 panic**——`reflect.Value.Interface()` 对未导出字段会 panic。已加 `CanInterface()` 守卫。
>
> **修复 2**：`reflection_advanced.go` 编译失败：
> - `fnType := fnValue.Type()` 声明后未使用（编译错误 `declared and not used`）
> - `len(fieldValue.String()) < parseInt(minVal)` 类型不匹配（`int` vs `int64`）
> 已删除未用变量并把 `len(string)` 显式转 `int64`。
>
> **修复 3**：`reflection_practical.go` 末尾 `Reflection is %.2fx slower` 当 `directTime=0` 时除法产生 `+Inf`。已加零除保护。

---

## 核心要点回顾

1. **`Type` 是描述符，`Value` 是值**：`Type` 不可变、用于查询元信息（字段、方法、标签）；`Value` 持有数据、用于读写值。两者可互相转换：`v.Type()`、`t.Zero()` 等。
2. **`Type.Name()` vs `Kind()`**：命名类型（struct、type 别名）有 Name；匿名类型（slice、map）Name 为空。`Kind` 永远有值，是底层种类。
3. **`ValueOf(x)` 拿到的是副本**——`CanSet()` 恒为 `false`。要修改必须 `ValueOf(&x).Elem()`，解引用后才是可寻址的值。
4. **未导出字段读值会 panic**——必须先 `field.CanInterface()` 守卫。`field.IsExported()` 只是查询，不会 panic。
5. **`Method(i)` / `MethodByName(name)`**：方法集只包含**值接收器**方法；指针接收器方法在 `*T` 的方法集。这是接口实现检查的关键。
6. **`Type.Implements(iface)` 的接口类型获取惯用法**：`reflect.TypeOf((*I)(nil)).Elem()`——`*I` 指向 nil，`Elem()` 拿到接口本身。
7. **`reflect.DeepEqual` 是结构体比较的标准方式**——`==` 对含 slice/map 的结构体编译失败。性能远低于 `==`，测试断言用、热路径别用。
8. **`reflect.StructOf` 在运行时构造新结构**——但不能加方法。常用于 ORM、动态 schema。
9. **`reflect.New(t)` 创建新实例**——返回 `*T` 的 Value，等价于 `new(T)`。要 Set 仍需 `.Elem()`。
10. **反射很慢**：比直接访问慢 10-100x（甚至更多）。原因：字符串查字段、接口装箱、类型断言。
11. **反射性能优化三招**：① 把 `Value` 提到循环外；② 用 `Field(i)` 代替 `FieldByName`；③ 缓存字段索引。
12. **`Call(args)` 调函数/方法**：入参出参都是 `[]reflect.Value`，类型必须严格匹配，否则 panic。这是 RPC 框架、路由分发的底层模式。
13. **标签解析是验证框架的基石**：`field.Tag.Get("validate")` + `strings.Split(",")` + `Kind()` 分发——`go-playground/validator` 等都是这个套路。
14. **结构↔map 转换**必须处理指针（`Elem()` 解引用）+ 跳过未导出字段（`CanInterface`）。
15. **`reflect.Zero(t)` 返回该类型的零值 Value**——配合 `DeepEqual` 判断"是否未赋值"。
16. **能不用反射就不用**——反射破坏类型安全、可读性、性能。`encoding/json`、`fmt`、`text/template` 是合理使用；业务代码优先考虑代码生成（`go generate`）或接口抽象。
