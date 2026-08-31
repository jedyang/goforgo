# 9.2 Go 接口组合学习笔记

## 1. 基础接口定义

定义三个最小化的接口，每个只包含一个方法：

```go
type Reader interface {
    Read([]byte) (int, error)
}

type Writer interface {
    Write([]byte) (int, error)
}

type Closer interface {
    Close() error
}
```

**要点**：Go 推崇**小接口**设计原则——接口越小，越容易被更多类型实现，组合起来也更灵活。标准库中 `io.Reader`、`io.Writer`、`io.Closer` 就是这样的设计。

---

## 2. 接口组合 — 嵌入多个接口

在接口中嵌入其他接口，组合出更复杂的接口：

```go
type ReadWriter interface {
    Reader  // 嵌入 Reader
    Writer  // 嵌入 Writer
}

type ReadWriteCloser interface {
    ReadWriter  // 嵌入 ReadWriter（已有 Reader + Writer）
    Closer      // 嵌入 Closer
}
```

也可以直接嵌入所有基础接口，效果相同：

```go
type ReadWriteCloser2 interface {
    Reader
    Writer
    Closer
}
```

`ReadWriteCloser` 和 `ReadWriteCloser2` 是**等价的**——一个类型要实现它，必须同时实现 Read、Write、Close 三个方法。

**要点**：
- 接口组合类似 struct 嵌入，但嵌入的是接口而非结构体
- 组合出的接口 = 所有嵌入接口方法的总和
- Go 标准库大量使用这种模式：`io.ReadWriter` = `io.Reader` + `io.Writer`

---

## 3. 实现组合接口

File 结构体实现了 Read、Write、Close、Seek 四个方法，因此同时满足 Reader、Writer、Closer、Seeker 四个接口：

```go
type File struct {
    name     string
    content  []byte
    position int
    closed   bool
}

func (f *File) Read(p []byte) (int, error) { ... }
func (f *File) Write(p []byte) (int, error) { ... }
func (f *File) Close() error { ... }
func (f *File) Seek(offset int64, whence int) (int64, error) { ... }
```

因为 File 满足 Reader + Writer + Closer，它自动满足 `ReadWriteCloser` 接口；因为还满足 Seeker，它也满足 `ReadWriteSeeker` 等更复杂的组合接口。

---

## 4. 用小接口写函数 — 更灵活

函数参数应该尽量使用**最小的接口**，而不是最大的：

```go
// 只需要 Reader — 任何实现了 Read 的类型都能传入
func readAll(r Reader) ([]byte, error) { ... }

// 只需要 Writer — 任何实现了 Write 的类型都能传入
func writeAll(w Writer, data []byte) error { ... }

// 需要 Reader + Writer — 传入的参数必须同时实现两者
func copyData(src Reader, dst Writer) (int64, error) { ... }
```

调用示例：

```go
func NewFile(name string, content string) *File {
    return &File{
        name:     name,
        content:  []byte(content),
        position: 0,
        closed:   false,
    }
}

file := NewFile("test.txt", "Initial content")

// file 可以作为 Reader 使用
data, _ := readAll(file)
// 输出: Read: Initial content

// file 也可以作为 Writer 使用
writeAll(file, []byte(" + additional content"))

// 还可以用标准库的 strings.NewReader
stringReader := strings.NewReader("Hello from strings.Reader!")
data, _ = readAll(stringReader)
// 输出: Read: Hello from strings.Reader!
```

**要点**：
- `strings.NewReader` 只实现了 Read，但它可以传给 `readAll`（参数是 Reader）
- 如果 `readAll` 参数写成 `ReadWriteCloser`，`strings.NewReader` 就无法传入
- **接受者应使用最小接口，实现者应实现更多接口** — 这让函数更通用

---

## 5. 接口切片 — 不同实现统一遍历

```go
var readers []Reader = []Reader{
    strings.NewReader("Reader 1 content"),
    strings.NewReader("Reader 2 content"),
    NewFile("mem1.txt", "File reader content"),
}

for i, reader := range readers {
    data, _ := readAll(reader)
    fmt.Printf("Reader %d: %s\n", i+1, data)
}
```

执行结果：
```
Reader 1: Reader 1 content
Reader 2: Reader 2 content
Reader 3: File reader content
```

**要点**：`strings.NewReader` 和 `*File` 是不同类型，但都实现了 `Reader` 接口，所以可以放在同一个 `[]Reader` 切片中统一处理。

---

## 6. 接口升级 — 运行时检测更多能力

函数参数是 `ReadWriteCloser`，但运行时可以检测类型是否还满足其他接口：

```go
func processFile(rwc ReadWriteCloser) {
    // rwc 满足 Read + Write + Close

    // 接口升级：检测是否还满足 Seeker
    if seeker, ok := rwc.(Seeker); ok {
        fmt.Println("File also implements Seeker!")
        seeker.Seek(0, 0)  // 可以调用 Seek 方法
    }

    // rwc 作为 Reader 读取
    data, _ := readAll(rwc)
    fmt.Printf("Read data: %s", data)

    rwc.Close()
}
```

执行结果：
```
Processing ReadWriteCloser: *main.File
File also implements Seeker!
Read data: Initial content + additional contentHello from composed interface!
File test.txt closed
```

**要点**：
- 函数参数只需要 `ReadWriteCloser`，但通过类型断言可以发现传入的类型是否有更多能力
- 这就是**接口升级** — 从已知接口出发，运行时检测是否满足更大接口
- 类似的概念：`io.ReadWriteCloser` 可以升级检测是否满足 `io.ReadWriteSeeker`

---

## 7. 接口设计原则总结

| 原则 | 说明 |
|---|---|
| 小接口 | 每个接口只包含1-3个方法，越小越灵活 |
| 组合优于继承 | 用接口嵌入组合出复杂接口，而非定义大接口 |
| 接受者用最小接口 | 函数参数使用满足需求的最小接口，让更多类型可传入 |
| 实现者实现更多 | 类型尽量实现更多小接口，在不同场景灵活使用 |
| 运行时升级 | 通过类型断言检测类型是否满足更多接口 |

Go 标准库 `io` 包的接口设计就是典范：
- `io.Reader` — 1个方法
- `io.Writer` — 1个方法
- `io.Closer` — 1个方法
- `io.ReadWriter` = Reader + Writer — 2个方法
- `io.ReadWriteCloser` = ReadWriter + Closer — 3个方法

这种从小接口组合出大接口的方式，比直接定义大接口更灵活、更通用。
