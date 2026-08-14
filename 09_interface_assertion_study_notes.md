# Go 接口类型断言（Type Assertion）学习笔记

## 1. 类型断言基本语法 — `value.(InterfaceType)`

使用 `value.(InterfaceType)` 判断一个 `interface{}` 类型的值是否实现了某个接口，返回两个值：断言结果和是否成功的布尔值。

首先定义接口和结构体：

```go
type Stringer interface {
    String() string
}

type Person struct {
    Name string
    Age  int
}

func (p Person) String() string {
    return fmt.Sprintf("Person{Name: %s, Age: %d}", p.Name, p.Age)
}

type WordCounter struct {
    words int
}

func (wc *WordCounter) AddWords(text string) {
    if text == "" {
        return
    }
    words := strings.Fields(text)
    wc.words += len(words)
}

func (wc WordCounter) String() string {
    return fmt.Sprintf("WordCounter{words: %d}", wc.words)
}
```

然后用类型断言检查是否实现了 `Stringer` 接口：

```go
func checkStringer(value interface{}) {
    if stringer, ok := value.(Stringer); ok {
        fmt.Printf("✓ Implements Stringer: %s\n", stringer.String())
    } else {
        fmt.Printf("✗ Does not implement Stringer: %v\n", value)
    }
}

func main() {
    person := Person{Name: "Alice", Age: 30}
    wc := &WordCounter{}
    wc.AddWords("hello world from Go")
    plainInt := 42
    plainString := "just a string"

    checkStringer(person)
    checkStringer(wc)
    checkStringer(plainInt)
    checkStringer(plainString)
}
```

调用结果：

```
✓ Implements Stringer: Person{Name: Alice, Age: 30}
✓ Implements Stringer: WordCounter{words: 4}
✗ Does not implement Stringer: 42
✗ Does not implement Stringer: just a string
```

**要点**：
- `ok` 为 `true` 时可以安全使用断言后的接口变量（如 `stringer.String()`）
- `ok` 为 `false` 时不会 panic，这是**安全断言**模式
- 如果不使用 `ok`，直接写 `stringer := value.(Stringer)`，断言失败会 panic

---

## 2. 对同一值做多个接口断言

一个类型可能同时实现多个接口，可以逐个断言检查。先补充 `Counter` 和 `Resetter` 接口定义：

```go
type Counter interface {
    Count() int
}

type Resetter interface {
    Reset()
}

func (wc WordCounter) Count() int {
    return wc.words
}

func (wc *WordCounter) Reset() {
    wc.words = 0
}
```

然后逐个断言检查：

```go
func checkInterfaces(value interface{}) {
    fmt.Printf("Checking interfaces for %T:\n", value)

    if _, ok := value.(Stringer); ok {
        fmt.Println("  ✓ Implements Stringer")
    } else {
        fmt.Println("  ✗ Does not implement Stringer")
    }

    if _, ok := value.(Counter); ok {
        fmt.Println("  ✓ Implements Counter")
    } else {
        fmt.Println("  ✗ Does not implement Counter")
    }

    if _, ok := value.(Resetter); ok {
        fmt.Println("  ✓ Implements Resetter")
    } else {
        fmt.Println("  ✗ Does not implement Resetter")
    }
}

func main() {
    person := Person{Name: "Alice", Age: 30}
    wc := &WordCounter{}
    wc.AddWords("hello world from Go")
    plainInt := 42

    checkInterfaces(person)
    checkInterfaces(wc)
    checkInterfaces(plainInt)
}
```

调用结果：

```
Checking interfaces for main.Person:
  ✓ Implements Stringer
  ✗ Does not implement Counter
  ✗ Does not implement Resetter

Checking interfaces for *main.WordCounter:
  ✓ Implements Stringer
  ✓ Implements Counter
  ✓ Implements Resetter

Checking interfaces for int:
  ✗ Does not implement Stringer
  ✗ Does not implement Counter
  ✗ Does not implement Resetter
```

**要点**：
- `*WordCounter` 同时实现了三个接口，而 `Person` 只实现了 `Stringer`
- 断言可以精确检测一个值到底实现了哪些接口
- 这里不需要断言后的变量，所以用 `_` 忽略

---

## 3. Type Switch — `switch v := value.(type)`

当需要对多种具体类型做分支处理时，使用 type switch 语法比逐个 `if` 断言更清晰：

```go
func convertToString(value interface{}) string {
    // 先检查是否实现了 Stringer 接口（优先级最高）
    if stringer, ok := value.(Stringer); ok {
        return stringer.String()
    }

    // 然后按具体类型分支处理
    switch v := value.(type) {
    case string:
        return v
    case int:
        return strconv.Itoa(v)
    case float64:
        return fmt.Sprintf("%.2f", v)
    case bool:
        if v {
            return "true"
        }
        return "false"
    default:
        return fmt.Sprintf("%v", v)
    }
}

func main() {
    person := Person{Name: "Alice", Age: 30}
    wc := &WordCounter{}
    wc.AddWords("hello world from Go")

    values := []interface{}{person, wc, 123, 3.14159, true, []int{1, 2, 3}}
    for _, value := range values {
        str := convertToString(value)
        fmt.Printf("%T -> \"%s\"\n", value, str)
    }
}
```

调用结果：

```
main.Person -> "Person{Name: Alice, Age: 30}"
*main.WordCounter -> "WordCounter{words: 4}"
int -> "123"
float64 -> "3.14"
bool -> "true"
[]int -> "[1 2 3]"
```

**要点**：
- 先检查接口（优先级高），再检查具体类型
- type switch 中 `v` 的类型在每个 `case` 分支中自动确定，无需再做断言
- `default` 分支兜底处理未知类型
- `.(type)` 只能在 switch 语句中使用，不能单独使用

---

## 4. 条件性方法调用 — 根据断言结果决定是否调用方法

在处理未知类型的数据时，通过断言检测它是否具备某些能力，有则调用，无则跳过：

```go
func processData(data interface{}) {
    fmt.Printf("Processing %T: ", data)

    fmt.Printf("Value = %v", data)

    // 如果实现了 Stringer，调用其 String 方法
    if stringer, ok := data.(Stringer); ok {
        fmt.Printf(", String() = %s", stringer.String())
    }

    // 如果实现了 Counter，显示计数
    if counter, ok := data.(Counter); ok {
        fmt.Printf(", Count() = %d", counter.Count())
    }

    fmt.Println()
}

func main() {
    person := Person{Name: "Alice", Age: 30}
    wc := &WordCounter{}
    wc.AddWords("hello world from Go")
    plainInt := 42
    plainString := "just a string"

    processData(person)
    processData(wc)
    processData(plainInt)
    processData(plainString)
}
```

调用结果：

```
Processing main.Person: Value = Person{Name: Alice, Age: 30}, String() = Person{Name: Alice, Age: 30}
Processing *main.WordCounter: Value = WordCounter{words: 4}, String() = WordCounter{words: 4}, Count() = 4
Processing int: Value = 42
Processing string: Value = just a string
```

**要点**：
- `Person` 只输出了 `String()` 的结果，`*WordCounter` 输出了 `String()` 和 `Count()`
- `int` 和 `string` 只输出了基本值，没有任何方法调用
- 断言让函数对不同类型做差异化处理，无需事先知道具体类型

---

## 5. 接口的 nil 陷阱 — nil 接口 ≠ 含 nil 指针的接口

这是 Go 接口最容易踩坑的地方：一个接口值为 `nil` 与接口内持有 `nil` 指针是两种不同状态。

```go
func main() {
    // 未赋值的接口变量，type 和 value 都为 nil
    var nilStringer Stringer
    var nilPerson *Person

    // 检查：未赋值的接口 == nil
    if nilStringer == nil {
        fmt.Println("nilStringer is nil")
    }

    // 将 nil 指针赋给接口后，接口 != nil（陷阱！）
    nilStringer = nilPerson
    if nilStringer == nil {
        fmt.Println("nilStringer with nil pointer is nil")
    } else {
        fmt.Printf("nilStringer with nil pointer is not nil: %T\n", nilStringer)
        // 此时调用 nilStringer.String() 会 panic
        fmt.Println("  (Cannot safely call String() method on nil pointer)")
    }
}
```

执行结果：

```
nilStringer is nil
nilStringer with nil pointer is not nil: *main.Person
  (Cannot safely call String() method on nil pointer)
```

**要点**：
- 接口内部由 `(type, value)` 两部分组成，只有两者都为 `nil` 时，接口才等于 `nil`
- 将一个 `nil` 指针赋给接口后，`type` 部分不为空（是 `*Person`），所以接口 != `nil`
- 此时调用方法会 panic，因为底层指针是 nil，方法无法访问字段
- 这是 Go 中最常见的 bug 来源之一：函数检查 `if err != nil` 时，含 nil 指针的接口会绕过检查。例如：

```go
// 定义一个返回 error 的函数
func returnsNilPointerError() error {
    var p *MyError  // p 是 nil 指针，但类型是 *MyError
    return p        // 返回值是 error 接口，内部 (type=*MyError, value=nil)
}

func main() {
    err := returnsNilPointerError()
    // err != nil！因为接口的 type 部分不为空
    if err != nil {
        fmt.Println("error occurred:", err)  // 会执行，但 err 实际上没有错误信息
        // 这就是 bug：本应跳过的错误处理逻辑却被执行了
    } else {
        fmt.Println("no error")  // 永远不会走到这里
    }
}
```

正确的做法是函数直接返回 `nil`，而不是返回 nil 指针：

```go
func returnsNilError() error {
    return nil  // 返回 (type=nil, value=nil)，接口真正为 nil
}
```

---

## 6. 同一对象的不同接口断言与协作操作

对同一个对象可以断言出不同接口，然后分别操作：

```go
func main() {
    wc := &WordCounter{}
    wc.AddWords("hello world from Go")

    // 先断言为 Counter 接口
    if counter, ok := interface{}(wc).(Counter); ok {
        fmt.Printf("Initial count: %d\n", counter.Count())
        wc.AddWords("more words here")
        fmt.Printf("After adding words: %d\n", counter.Count())

        // 再断言为 Resetter 接口
        if resetter, ok := interface{}(wc).(Resetter); ok {
            resetter.Reset()
            fmt.Printf("After reset: %d\n", counter.Count())
        }
    }
}
```

执行结果：

```
Initial count: 4
After adding words: 7
After reset: 0
```

**要点**：
- 同一个 `*WordCounter` 对象，先断言为 `Counter` 调用 `Count()`，再断言为 `Resetter` 调用 `Reset()`
- 不同接口视图操作同一个底层对象，体现了接口的组合使用
- `interface{}(wc)` 先把 `wc` 转为 `interface{}`，再做断言——这是显式类型转换的写法。
为什么需要这样做？因为 `.(Type)` 类型断言只能作用于**接口类型**的值。`wc` 是具体类型 `*WordCounter`，直接写 `wc.(Counter)` 会编译报错。必须先包装成接口类型（如 `interface{}(wc)`），才能在其上做断言。对比前面的 `checkStringer(value interface{})`，参数已经是 `interface{}` 类型，所以不需要额外转换

---

## 知识点总结

| 知识点 | 关键概念 |
|---|---|
| 安全类型断言 | `value.(Interface), ok` — ok=true 可安全使用，ok=false 不 panic |
| 多接口断言 | 同一值可逐个断言多个接口，精确检测实现了哪些接口 |
| Type Switch | `switch v := value.(type)` — 对多种具体类型做分支处理，v 类型自动确定 |
| 条件性方法调用 | 断言后根据结果决定是否调用方法，实现差异化处理 |
| nil 接口陷阱 | 接口 = (type, value)，含 nil 指针的接口 ≠ nil，调用方法会 panic |
| 多接口协作 | 同一对象可断言为不同接口，分别操作，体现接口组合 |
