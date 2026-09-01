# 17. Go 文件操作 (File Operations)

> Go 标准库 `os` / `io` / `bufio` / `path/filepath` 提供了完整的文件系统操作能力。本节覆盖三个核心场景：基础文件 I/O（读写/复制/路径）、文件权限与元数据（Stat/Chmod/Walk）、文件系统监控（轮询方式）。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | `os.WriteFile` — 一次性写入 | 简单写入整个文件 |
| 2 | `os.ReadFile` — 一次性读取 | 简单读取整个文件到 `[]byte` |
| 3 | `os.Stat` — 文件信息 | 获取 `FileInfo`（大小/权限/时间） |
| 4 | `bufio.Scanner` — 按行读取 | 流式读取长文件 |
| 5 | `bufio.Writer` — 缓冲写入 | 批量写入减少系统调用 |
| 6 | `io.Copy` — 文件复制 | 高效复制（内部用 32KB 缓冲） |
| 7 | `os.Open` / `os.Create` | 打开现有 / 创建新文件 |
| 8 | `defer file.Close()` 时机 | LIFO 延迟关闭的注意事项 |
| 9 | `os.Mkdir` / `os.MkdirAll` | 创建单层 / 多层目录 |
| 10 | `os.ReadDir` — 列目录 | 返回 `[]DirEntry`（Go 1.16+） |
| 11 | `filepath.Dir/Base/Ext/Join` | 跨平台路径操作 |
| 12 | `filepath.Abs` — 绝对路径 | 解析相对路径为绝对路径 |
| 13 | `os.FileMode` — 权限位 | Unix 权限位 + 类型位 |
| 14 | `os.Chmod` — 修改权限 | 改变文件权限位 |
| 15 | `filepath.Walk` — 递归遍历 | 深度优先遍历目录树 |
| 16 | `os.IsNotExist` — 错误判断 | 区分"不存在"和其他错误 |
| 17 | 文件变更轮询监控 | `os.Stat` 周期比对 ModTime |
| 18 | 跨平台 syscall 差异 | Unix `syscall.Stat_t` 在 Windows 不可用 |

---

## 一、基础文件 I/O — file_operations.go

### 1. 一次性写入与读取

```go
filename := "test.txt"
content := "Hello, Go file operations!\nThis is line 2.\nThis is line 3."

// 一次写入整个文件（覆盖式）
err := os.WriteFile(filename, []byte(content), 0644)

// 一次读取整个文件到 []byte
data, err := os.ReadFile(filename)
fmt.Printf("File content:\n%s\n", data)
```

**执行结果**：

```
=== Basic File Writing ===
Successfully wrote to test.txt

=== Basic File Reading ===
File content:
Hello, Go file operations!
This is line 2.
This is line 3.
```

**要点**：
- `os.WriteFile(name, data, perm)` — Go 1.16+，等价于 `os.Create` + `Write` + `Close`
- `os.ReadFile(name)` — Go 1.16+，等价于 `os.Open` + `io.ReadAll` + `Close`
- 适合**小文件**；大文件用流式读写避免一次性占用内存

---

### 2. `os.Stat` — 文件元信息

```go
info, err := os.Stat(filename)
fmt.Printf("Name: %s\n", info.Name())         // 文件名
fmt.Printf("Size: %d bytes\n", info.Size())  // 字节数
fmt.Printf("Mode: %s\n", info.Mode())        // 权限 + 类型
fmt.Printf("ModTime: %s\n", info.ModTime())  // 修改时间
fmt.Printf("IsDir: %t\n", info.IsDir())      // 是否目录
```

**执行结果**：

```
=== File Info ===
Name: test.txt
Size: 58 bytes
Mode: -rw-rw-rw-
ModTime: 2026-09-01 15:56:31.8596259 +0800 CST
IsDir: false
```

**要点**：
- `os.Stat` 返回 `FileInfo` 接口，不打开文件
- `info.Mode()` 返回 `os.FileMode`，`String()` 显示为 `drwxr-xr-x` 格式
- `ModTime` 是 `time.Time`，可用 `time.Since(info.ModTime())` 算"多久没更新"

---

### 3. `bufio.Scanner` — 按行读取

```go
file, err := os.Open(filename)
if err != nil { return }

scanner := bufio.NewScanner(file)
lineNum := 1
for scanner.Scan() {                    // 扫描下一行
    line := scanner.Text()               // 取当前行（不含换行符）
    fmt.Printf("Line %d: %s\n", lineNum, line)
    lineNum++
}
if err := scanner.Err(); err != nil {    // 检查扫描错误
    fmt.Printf("Scan error: %v\n", err)
}
file.Close()                            // 读完显式关闭
```

**执行结果**：

```
=== Line-by-Line Reading ===
Reading line by line:
Line 1: Hello, Go file operations!
Line 2: This is line 2.
Line 3: This is line 3.
```

**要点**：
- `Scanner.Scan()` 返回 `bool`，读到 EOF 或出错时返回 `false`
- `scanner.Text()` 返回当前行**不含** `\n`
- 默认按行分割，可用 `scanner.Split(bufio.ScanWords)` 改为按词
- **默认行最大 64KB**，长行需 `scanner.Buffer(buf, maxSize)` 扩容
- 扫描完成后**必须检查** `scanner.Err()`，否则会漏掉 I/O 错误

---

### 4. `bufio.Writer` — 缓冲写入

```go
file, err := os.Create(bufferedFile)
if err != nil { return }

writer := bufio.NewWriter(file)          // 包一层缓冲

lines := []string{"First buffered line", "Second buffered line", "Third buffered line"}
for _, line := range lines {
    writer.WriteString(line + "\n")      // 写入缓冲（不直接落盘）
}

writer.Flush()                           // ⚠️ 必须刷新，否则丢数据
file.Close()
```

**执行结果**：

```
=== Buffered Writing ===
Successfully wrote buffered content to buffered.txt
```

**要点**：
- `bufio.NewWriter` 默认 4KB 缓冲，满后才调用底层 `file.Write`
- **必须 `Flush()`**——缓冲区可能还有未落盘的数据
- 顺序：先 `Flush()` 再 `Close()`，否则 `Close` 时缓冲丢失
- 适合高频小写入，减少系统调用次数

---

### 5. `io.Copy` — 文件复制

```go
func copyFile(src, dst string) error {
    srcFile, err := os.Open(src)
    if err != nil { return err }
    defer srcFile.Close()

    dstFile, err := os.Create(dst)
    if err != nil { return err }
    defer dstFile.Close()

    _, err = io.Copy(dstFile, srcFile)    // 高效复制
    return err
}
```

**执行结果**：

```
=== File Copying ===
Successfully copied test.txt to copy.txt
```

**要点**：
- `io.Copy(dst, src)` 内部用 32KB 缓冲循环读写，避免一次性读入大文件
- 返回 `(n int64, err error)`，`n` 是复制的字节数
- 等价于手动循环 `src.Read(buf)` + `dst.Write(buf)`，但更简洁高效

---

### 6. `defer Close` 的执行时机陷阱

```go
// ⚠️ 反例：defer 会推迟到 main 退出才执行
file, _ := os.Open("test.txt")
defer file.Close()                       // ← 直到 main 返回才关闭！
// ... 后续 os.RemoveAll("test.txt") 失败（Windows 上文件被占用）

// ✅ 正例：用完后立即关闭
file, _ := os.Open("test.txt")
// ... 读取 ...
file.Close()                             // 立即释放句柄
```

**要点**：
- `defer` 是 LIFO 栈，**只在当前函数返回时**执行
- Windows **不允许删除正被进程占用的文件**（Unix 可以，inode 引用计数机制）
- 长生命周期函数中**不要 defer** 关闭文件，应显式 `Close()`
- 短函数（如 helper）用 `defer` 是安全的

---

### 7. 目录操作与列目录

```go
// 创建目录
os.Mkdir("testdir", 0755)               // 单层，已存在则报错
os.MkdirAll("a/b/c", 0755)              // 多层，幂等

// 列出目录内容（Go 1.16+，推荐）
entries, err := os.ReadDir(".")
for _, entry := range entries {
    fmt.Printf("  %s (dir: %t)\n", entry.Name(), entry.IsDir())
}
```

**执行结果**：

```
=== Directory Operations ===
Created directory: testdir
Directory contents:
  buffered.txt (dir: false)
  copy.txt (dir: false)
  file_operations.go (dir: false)
  test.txt (dir: false)
  testdir (dir: true)
```

**要点**：
- `os.ReadDir` 返回 `[]DirEntry`，**只读元数据不打开文件**，比旧的 `ioutil.ReadDir` 快
- `DirEntry.Info()` 按需获取 `FileInfo`（可能需要额外 stat 调用）
- `os.MkdirAll` 幂等——目录已存在不报错，适合初始化项目结构

---

### 8. `filepath` — 跨平台路径操作

```go
fullPath := "/home/user/documents/file.txt"

filepath.Dir(fullPath)      // /home/user/documents  — 目录部分
filepath.Base(fullPath)     // file.txt               — 文件名部分
filepath.Ext(fullPath)      // .txt                   — 扩展名（含点）

filepath.Join("testdir", "subdir", "file.txt")  // testdir/subdir/file.txt
filepath.Abs(".")           // /current/working/dir  — 绝对路径
```

**执行结果**（Windows）：

```
=== Path Operations ===
Full path: /home/user/documents/file.txt
Dir: \home\user\documents
Base: file.txt
Ext: .txt
Joined path: testdir\subdir\file.txt
Absolute path: D:\haier\learn-go\solutions\17_files
```

**要点**：
- **永远用 `filepath.Join` 拼路径**，不要用 `+` 或 `fmt.Sprintf`——自动处理平台分隔符
- Windows 用 `\`，Unix 用 `/`，`filepath` 自动适配
- `filepath.Ext` 返回**包含点**的扩展名（`.txt`），空字符串表示无扩展名

---

## 二、文件权限与元数据 — file_permissions.go

### 9. 权限位检查

```go
fileInfo, _ := os.Stat(testFile)
mode := fileInfo.Mode()

fmt.Printf("Permissions: %s\n", mode.Perm())     // -rw-r--r--

// 位运算检查特定权限
fmt.Printf("Owner read: %t\n", mode&0400 != 0)   // owner 读
fmt.Printf("Owner write: %t\n", mode&0200 != 0)  // owner 写
fmt.Printf("Owner exec: %t\n", mode&0100 != 0)   // owner 执行
fmt.Printf("Group read: %t\n", mode&0040 != 0)   // group 读
fmt.Printf("Others read: %t\n", mode&0004 != 0)  // others 读
```

**执行结果**：

```
=== Permission Checks ===
Permissions: -rw-rw-rw-
Owner can read: true
Owner can write: true
Owner can execute: false
Group can read: true
Others can read: true
```

**权限位速查**：

| 八进制 | 符号 | 含义 | 适用对象 |
|--------|------|------|---------|
| 0400 | `r--------` | owner 读 | owner |
| 0200 | `-w-------` | owner 写 | owner |
| 0100 | `--x------` | owner 执行 | owner |
| 0040 | `---r-----` | group 读 | group |
| 0004 | `------r--` | others 读 | others |

**要点**：
- `mode.Perm()` 返回**仅权限位**（剥离类型位），便于显示
- `os.FileMode` 是 `uint32`，可位运算
- **Windows 忽略大部分 Unix 权限位**——只区分"只读"和"可写"

---

### 10. `os.Chmod` — 修改权限

```go
newMode := os.FileMode(0600)            // -rw-------
err := os.Chmod(testFile, newMode)

fileInfo, _ = os.Stat(testFile)
fmt.Printf("New permissions: %s (%o)\n", fileInfo.Mode().Perm(), fileInfo.Mode().Perm())
```

**执行结果**（Linux）：

```
=== Changing Permissions ===
Changed permissions to: 600
New permissions: -rw------- (600)
```

**执行结果**（Windows）：

```
Changed permissions to: 600
New permissions: -rw-rw-rw- (666)    ← Windows 忽略，仍显示原始权限
```

**要点**：
- **Unix**：`os.Chmod` 修改 inode 权限位，对所有用户生效
- **Windows**：`os.Chmod` 只能切换"只读"位（`0200` 写权限），其他位被忽略
- 想在 Windows 精确控制权限需用 Windows ACL API（`github.com/hectane/go-acl`）

---

### 11. `filepath.Walk` — 递归遍历目录

```go
func walkFunc(path string, info fs.FileInfo, err error) error {
    if err != nil { return err }

    relPath, _ := filepath.Rel(".", path)
    fileType := "FILE"
    if info.IsDir() { fileType = "DIR " }

    fmt.Printf("  %s %s %s (%o)\n",
        fileType,
        info.Mode().Perm(),
        relPath,
        info.Mode().Perm())
    return nil
}

filepath.Walk(testDir, walkFunc)        // 深度优先遍历
```

**执行结果**：

```
=== Directory Walking with Permissions ===
Walking directory: test_directory
  DIR  -rwxrwxrwx test_directory (777)
  FILE -rw-rw-rw- test_directory\executable.sh (666)
  FILE -rw-rw-rw- test_directory\private.txt (666)
  FILE -rw-rw-rw- test_directory\public.txt (666)
  DIR  -rwxrwxrwx test_directory\subdir (777)
  DIR  -rwxrwxrwx test_directory\subdir\nested (777)
  FILE -r--r--r-- test_directory\subdir\nested\secret.txt (444)
```

**要点**：
- `filepath.Walk(root, walkFn)` 深度优先遍历，**自动递归子目录**
- `walkFn(path, info, err)` 签名：路径、文件信息、错误（如权限不足）
- 返回 `error` 可中断遍历（如 `filepath.SkipDir` 跳过当前目录）
- Go 1.16+ 推荐 `filepath.WalkDir`，更快（不调用 `Stat`，直接用 `DirEntry`）

---

### 12. 文件存在与可访问性检查

```go
// 检查文件是否存在
_, err := os.Stat(file)
exists := err == nil
if os.IsNotExist(err) { exists = false }

// 检查可读：尝试 Open
f, err := os.Open(file)
readable := err == nil
if f != nil { f.Close() }

// 检查可写：尝试 OpenFile
f, err = os.OpenFile(file, os.O_WRONLY, 0)
writable := err == nil
if f != nil { f.Close() }
```

**执行结果**：

```
=== Access Checks ===
File: test_permissions.txt
  Exists: true
  Readable: true
  Writable: true

File: test_directory\nonexistent.txt
  Exists: false
```

**要点**：
- Go **没有** `os.Exists` 函数——用 `os.Stat` + 检查 `os.IsNotExist(err)` 模拟
- 直接判断 `err == nil` 不严谨：权限不足时 `Stat` 也返回错误，但文件存在
- 可访问性检查是"试探性"操作，有 TOCTOU 竞态（检查与使用之间文件可能变化）

---

### 13. 临时文件

```go
// 创建临时文件（系统 temp 目录，自动唯一名）
tempFile, err := os.CreateTemp("", "perm_test_*.txt")
defer os.Remove(tempFile.Name())        // 用完删除
defer tempFile.Close()

tempFile.WriteString("Temporary file content")
tempInfo, _ := tempFile.Stat()
fmt.Printf("Temp file: %s\n", tempFile.Name())
```

**执行结果**：

```
=== Temporary Files with Permissions ===
Temp file: C:\Users\01471076\AppData\Local\Temp\perm_test_2471983980.txt
Temp file permissions: -rw-rw-rw- (666)
```

**要点**：
- `os.CreateTemp(dir, pattern)` — `dir` 传 `""` 用系统默认（`os.TempDir()`）
- `pattern` 支持 `*` 通配符，会被随机字符串替换
- **必须自己删除**——Go 不会自动清理临时文件

---

### 14. 跨平台 syscall 差异

```go
// ❌ 在 Windows 上编译失败
// var stat syscall.Stat_t
// syscall.Stat(path, &stat)
// stat.Ino / stat.Uid / stat.Gid / stat.Atim ... ← Unix 专属字段

// ✅ 用构建标签拆分到不同文件
// file_stat_unix.go:    //go:build !windows
// file_stat_windows.go: //go:build windows
```

**要点**：
- `syscall.Stat_t` 在 Windows 包中**不存在**，直接用会编译失败
- `syscall` 包是平台相关的，不同 OS 字段不同
- 解决方案：用 `//go:build` 标签把平台代码拆到不同文件
- 跨平台代码优先用 `os` / `io/fs` 等抽象层，避免直接 `syscall`

---

## 三、文件系统监控 — file_watching.go

### 15. 轮询监控文件修改

```go
// 取初始 ModTime
initialStat, _ := os.Stat(testFile)
lastModTime := initialStat.ModTime()

// 周期轮询比对
for pollCount < maxPolls {
    time.Sleep(500 * time.Millisecond)
    pollCount++

    currentStat, err := os.Stat(testFile)
    if err != nil {
        if os.IsNotExist(err) {
            fmt.Printf("Poll %d: File deleted!\n", pollCount)
            break
        }
        continue
    }

    if currentStat.ModTime().After(lastModTime) {
        fmt.Printf("Poll %d: File modified!\n", pollCount)
        fmt.Printf("  New size: %d bytes\n", currentStat.Size())
        lastModTime = currentStat.ModTime()
    }
}
```

**执行结果**：

```
=== File Stat Monitoring ===
Initial file stats:
  Size: 53 bytes
  Mode: -rw-rw-rw-
  ModTime: 2026-09-01T15:56:31+08:00

Starting file monitoring (polling method)...
File modified programmatically
Poll 4: File modified!
  New size: 92 bytes
  New ModTime: 2026-09-01T15:56:33+08:00
```

**要点**：
- **轮询**是最简单的监控方式，无需第三方依赖
- 比对 `ModTime` 即可检测修改，`After()` 方法判断时间先后
- 缺点：**有延迟**（取决于轮询间隔），CPU 占用高
- 生产环境用 `fsnotify` 库（基于 OS 原生 inotify/ReadDirectoryChangesW）

---

### 16. 目录变更监控

```go
// 记录初始文件数
initialFiles, _ := os.ReadDir(testDir)
lastFileCount := len(initialFiles)

// 轮询目录
for dirPollCount < maxDirPolls {
    time.Sleep(500 * time.Millisecond)
    dirPollCount++

    currentFiles, _ := os.ReadDir(testDir)
    currentFileCount := len(currentFiles)

    if currentFileCount != lastFileCount {
        fmt.Printf("Directory poll %d: File count changed from %d to %d\n",
            dirPollCount, lastFileCount, currentFileCount)
        lastFileCount = currentFileCount
    }
}
```

**执行结果**：

```
=== Directory Monitoring ===
Initial directory contents (1 items):
  - watched_file.txt (dir: false)

Monitoring directory for changes...
Created: test_watch\file_1.txt
Directory poll 2: File count changed from 1 to 2
Created: test_watch\file_2.txt
Directory poll 4: File count changed from 2 to 3
Created: test_watch\file_3.txt
Directory poll 6: File count changed from 3 to 4
Removed: file_1.txt
Directory poll 10: File count changed from 4 to 3
```

**要点**：
- 用文件数变化检测增删，简单但有局限（不能检测"同名替换"）
- 更精细的监控需比对文件列表（用 map 记录每个文件的 ModTime）
- 真正的高效监控：`fsnotify.NewWatcher()` 注册目录，事件通过 channel 推送

---

### 17. 权限变更监控

```go
permFile := filepath.Join(testDir, "perm_test.txt")
os.WriteFile(permFile, []byte("Permission test"), 0644)

initialStat, _ := os.Stat(permFile)
fmt.Printf("Initial permissions: %s\n", initialStat.Mode())

newPerm := os.FileMode(0755)
os.Chmod(permFile, newPerm)
fmt.Printf("Changed permissions to: %s\n", newPerm)

currentStat, _ := os.Stat(permFile)
fmt.Printf("Current permissions: %s\n", currentStat.Mode())
```

**执行结果**：

```
=== File Permission Monitoring ===
Initial permissions: -rw-rw-rw-
Changed permissions to: -rwxr-xr-x
Current permissions: -rw-rw-rw-        ← Windows 忽略，仍是原权限
```

**要点**：
- 同样的代码在 **Linux** 上能正常改权限
- 在 **Windows** 上 `os.Chmod` 对普通文件无效（只对"只读"位有效）
- 跨平台代码不要依赖 `Chmod` 做权限控制，用 ACL 或业务层验证

---

## 关键对比

### 文件读写方式对比

| 方式 | 函数 | 适用场景 | 内存占用 |
|------|------|---------|---------|
| 一次性读写 | `os.ReadFile` / `os.WriteFile` | 小文件 | 全文件大小 |
| 按行读 | `bufio.Scanner` | 文本文件、日志 | 一行 |
| 缓冲读写 | `bufio.Reader` / `bufio.Writer` | 高频小读写 | 缓冲区大小 |
| 流式复制 | `io.Copy(dst, src)` | 大文件复制 | 32KB |

### 路径操作对比

| 函数 | 用途 | 示例 |
|------|------|------|
| `filepath.Join` | 拼接路径 | `Join("a","b")` → `a/b` |
| `filepath.Dir` | 取目录 | `Dir("/a/b.txt")` → `/a` |
| `filepath.Base` | 取文件名 | `Base("/a/b.txt")` → `b.txt` |
| `filepath.Ext` | 取扩展名 | `Ext("/a/b.txt")` → `.txt` |
| `filepath.Abs` | 绝对路径 | `Abs(".")` → `/work/dir` |
| `filepath.Rel` | 相对路径 | `Rel("/a","/a/b")` → `b` |

### 文件监控方式对比

| 方式 | 延迟 | 依赖 | 跨平台 |
|------|------|------|--------|
| 轮询 `os.Stat` | 高（依赖间隔） | 无 | 是 |
| `fsnotify` 库 | 低（事件驱动） | 第三方 | 是 |
| `syscall` 原生 | 最低 | 平台 API | 否 |

### 常用 FileMode 速查

| 八进制 | 符号 | 含义 |
|--------|------|------|
| 0755 | `-rwxr-xr-x` | 可执行文件、目录 |
| 0644 | `-rw-r--r--` | 普通文件 |
| 0600 | `-rw-------` | 私密文件（仅 owner 可读写） |
| 0400 | `-r--------` | 只读文件 |
| 0777 | `-rwxrwxrwx` | 完全开放（不安全） |

---

## 完整可运行代码

### file_operations.go

```go
// file_operations.go - SOLUTION
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("=== Basic File Writing ===")

	filename := "test.txt"
	content := "Hello, Go file operations!\nThis is line 2.\nThis is line 3."

	err := os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		fmt.Printf("Write error: %v\n", err)
		return
	}
	fmt.Printf("Successfully wrote to %s\n", filename)

	fmt.Println("\n=== Basic File Reading ===")

	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Printf("Read error: %v\n", err)
		return
	}
	fmt.Printf("File content:\n%s\n", data)

	fmt.Println("\n=== File Info ===")

	info, err := os.Stat(filename)
	if err != nil {
		fmt.Printf("Stat error: %v\n", err)
	} else {
		fmt.Printf("Name: %s\n", info.Name())
		fmt.Printf("Size: %d bytes\n", info.Size())
		fmt.Printf("Mode: %s\n", info.Mode())
		fmt.Printf("ModTime: %s\n", info.ModTime())
		fmt.Printf("IsDir: %t\n", info.IsDir())
	}

	fmt.Println("\n=== Line-by-Line Reading ===")

	file, err := os.Open(filename)
	if err != nil {
		fmt.Printf("Open error: %v\n", err)
		return
	}

	scanner := bufio.NewScanner(file)
	lineNum := 1
	fmt.Println("Reading line by line:")
	for scanner.Scan() {
		fmt.Printf("Line %d: %s\n", lineNum, scanner.Text())
		lineNum++
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("Scan error: %v\n", err)
	}
	file.Close()

	fmt.Println("\n=== Buffered Writing ===")

	bufferedFile := "buffered.txt"
	file, err = os.Create(bufferedFile)
	if err != nil {
		fmt.Printf("Create error: %v\n", err)
		return
	}

	writer := bufio.NewWriter(file)
	lines := []string{"First buffered line", "Second buffered line", "Third buffered line"}
	for _, line := range lines {
		writer.WriteString(line + "\n")
	}
	writer.Flush()
	file.Close()
	fmt.Printf("Successfully wrote buffered content to %s\n", bufferedFile)

	fmt.Println("\n=== File Copying ===")

	if err := copyFile("test.txt", "copy.txt"); err != nil {
		fmt.Printf("Copy error: %v\n", err)
	} else {
		fmt.Println("Successfully copied test.txt to copy.txt")
	}

	fmt.Println("\n=== Directory Operations ===")

	if err := os.Mkdir("testdir", 0755); err != nil {
		fmt.Printf("Mkdir error: %v\n", err)
	} else {
		fmt.Println("Created directory: testdir")
	}

	entries, _ := os.ReadDir(".")
	fmt.Println("Directory contents:")
	for _, entry := range entries {
		fmt.Printf("  %s (dir: %t)\n", entry.Name(), entry.IsDir())
	}

	fmt.Println("\n=== Path Operations ===")

	fullPath := "/home/user/documents/file.txt"
	fmt.Printf("Dir: %s\n", filepath.Dir(fullPath))
	fmt.Printf("Base: %s\n", filepath.Base(fullPath))
	fmt.Printf("Ext: %s\n", filepath.Ext(fullPath))
	fmt.Printf("Joined: %s\n", filepath.Join("testdir", "subdir", "file.txt"))
	abs, _ := filepath.Abs(".")
	fmt.Printf("Absolute: %s\n", abs)

	fmt.Println("\n=== Cleanup ===")

	for _, f := range []string{"test.txt", "buffered.txt", "copy.txt", "testdir"} {
		if err := os.RemoveAll(f); err != nil {
			fmt.Printf("Remove %s error: %v\n", f, err)
		} else {
			fmt.Printf("Removed: %s\n", f)
		}
	}
}

func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}
```

### file_permissions.go

```go
// file_permissions.go - SOLUTION
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("=== File Permissions and Metadata ===")

	testFile := "test_permissions.txt"
	testDir := "test_directory"

	os.WriteFile(testFile, []byte("Test content for permissions"), 0644)
	defer os.Remove(testFile)

	os.Mkdir(testDir, 0755)
	defer os.RemoveAll(testDir)

	fmt.Println("\n=== File Information ===")

	fileInfo, err := os.Stat(testFile)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Name: %s\n", fileInfo.Name())
	fmt.Printf("Size: %d bytes\n", fileInfo.Size())
	fmt.Printf("Mode: %s (%o)\n", fileInfo.Mode(), fileInfo.Mode())
	fmt.Printf("Modified: %s\n", fileInfo.ModTime())
	fmt.Printf("IsDir: %t\n", fileInfo.IsDir())

	fmt.Println("\n=== Permission Checks ===")

	mode := fileInfo.Mode()
	fmt.Printf("Permissions: %s\n", mode.Perm())
	fmt.Printf("Owner can read: %t\n", mode&0400 != 0)
	fmt.Printf("Owner can write: %t\n", mode&0200 != 0)
	fmt.Printf("Owner can execute: %t\n", mode&0100 != 0)

	fmt.Println("\n=== Changing Permissions ===")

	newMode := os.FileMode(0600)
	if err := os.Chmod(testFile, newMode); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fileInfo, _ = os.Stat(testFile)
	fmt.Printf("New permissions: %s (%o)\n", fileInfo.Mode().Perm(), fileInfo.Mode().Perm())

	fmt.Println("\n=== File System Information ===")

	printSyscallStat(testFile)

	fmt.Println("\n=== Directory Walking with Permissions ===")

	nestedDir := filepath.Join(testDir, "subdir", "nested")
	os.MkdirAll(nestedDir, 0755)

	files := map[string]os.FileMode{
		filepath.Join(testDir, "public.txt"):      0644,
		filepath.Join(testDir, "private.txt"):      0600,
		filepath.Join(testDir, "executable.sh"):  0755,
		filepath.Join(nestedDir, "secret.txt"):    0400,
	}

	for filePath, mode := range files {
		os.MkdirAll(filepath.Dir(filePath), 0755)
		os.WriteFile(filePath, []byte("content"), mode)
	}

	fmt.Printf("Walking directory: %s\n", testDir)
	filepath.Walk(testDir, walkFunc)

	fmt.Println("\n=== Access Checks ===")

	testFiles := []string{
		testFile,
		filepath.Join(testDir, "public.txt"),
		filepath.Join(testDir, "nonexistent.txt"),
	}

	for _, file := range testFiles {
		fmt.Printf("File: %s\n", file)
		_, err := os.Stat(file)
		fmt.Printf("  Exists: %t\n", err == nil)
		if err == nil {
			f, err := os.Open(file)
			fmt.Printf("  Readable: %t\n", err == nil)
			if f != nil {
				f.Close()
			}
		}
	}

	fmt.Println("\n=== Temporary Files ===")

	tempFile, err := os.CreateTemp("", "perm_test_*.txt")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	os.Chmod(tempFile.Name(), 0600)
	tempFile.WriteString("Temporary file with custom permissions")
	tempInfo, _ := tempFile.Stat()
	fmt.Printf("Temp file: %s\n", tempFile.Name())
	fmt.Printf("Permissions: %s (%o)\n", tempInfo.Mode().Perm(), tempInfo.Mode().Perm())

	fmt.Println("\n=== Cleanup Complete ===")
}

func walkFunc(path string, info fs.FileInfo, err error) error {
	if err != nil {
		return err
	}
	relPath, _ := filepath.Rel(".", path)
	fileType := "FILE"
	if info.IsDir() {
		fileType = "DIR "
	}
	fmt.Printf("  %s %s %s (%o)\n", fileType, info.Mode().Perm(), relPath, info.Mode().Perm())
	return nil
}
```

### file_stat_unix.go （Unix 专用，构建标签）

```go
//go:build !windows

package main

import (
	"fmt"
	"syscall"
	"time"
)

// printSyscallStat prints low-level file system information using syscall.
func printSyscallStat(path string) {
	var stat syscall.Stat_t
	err := syscall.Stat(path, &stat)
	if err != nil {
		fmt.Printf("Error getting syscall stat: %v\n", err)
		return
	}
	fmt.Printf("Inode: %d\n", stat.Ino)
	fmt.Printf("Device: %d\n", stat.Dev)
	fmt.Printf("Links: %d\n", stat.Nlink)
	fmt.Printf("UID: %d\n", stat.Uid)
	fmt.Printf("GID: %d\n", stat.Gid)
	fmt.Printf("Size: %d\n", stat.Size)
	fmt.Printf("Access time: %s\n", time.Unix(stat.Atim.Sec, stat.Atim.Nsec))
	fmt.Printf("Modify time: %s\n", time.Unix(stat.Mtim.Sec, stat.Mtim.Nsec))
	fmt.Printf("Change time: %s\n", time.Unix(stat.Ctim.Sec, stat.Ctim.Nsec))
}
```

### file_stat_windows.go （Windows 专用，构建标签）

```go
//go:build windows

package main

import (
	"fmt"
	"os"
)

// printSyscallStat is a Windows fallback — Unix-specific syscall.Stat_t is unavailable.
func printSyscallStat(path string) {
	info, err := os.Stat(path)
	if err != nil {
		fmt.Printf("Error getting stat: %v\n", err)
		return
	}
	fmt.Printf("Name: %s\n", info.Name())
	fmt.Printf("Size: %d\n", info.Size())
	fmt.Printf("Mode: %s\n", info.Mode())
	fmt.Printf("ModTime: %s\n", info.ModTime())
	fmt.Println("Note: Inode/UID/GID are Unix-specific, not available on Windows.")
}
```

### file_watching.go

```go
// file_watching.go - SOLUTION
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	fmt.Println("=== File System Monitoring ===")

	testDir := "test_watch"
	testFile := filepath.Join(testDir, "watched_file.txt")

	os.MkdirAll(testDir, 0755)

	initialContent := "Initial content\nCreated at: " + time.Now().Format(time.RFC3339)
	os.WriteFile(testFile, []byte(initialContent), 0644)

	fmt.Println("\n=== File Stat Monitoring ===")

	initialStat, _ := os.Stat(testFile)
	fmt.Printf("Initial size: %d bytes\n", initialStat.Size())
	fmt.Printf("Initial ModTime: %s\n", initialStat.ModTime().Format(time.RFC3339))

	fmt.Println("\nStarting file monitoring (polling method)...")

	// 后台 goroutine 模拟文件变更
	go func() {
		time.Sleep(2 * time.Second)
		f, _ := os.OpenFile(testFile, os.O_APPEND|os.O_WRONLY, 0644)
		f.WriteString("\nModified at: " + time.Now().Format(time.RFC3339))
		f.Close()
		fmt.Println("File modified programmatically")
	}()

	// 轮询检测 ModTime 变化
	lastModTime := initialStat.ModTime()
	for pollCount := 0; pollCount < 20; pollCount++ {
		time.Sleep(500 * time.Millisecond)

		currentStat, err := os.Stat(testFile)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Printf("Poll %d: File deleted!\n", pollCount+1)
				break
			}
			continue
		}

		if currentStat.ModTime().After(lastModTime) {
			fmt.Printf("Poll %d: File modified!\n", pollCount+1)
			fmt.Printf("  New size: %d bytes\n", currentStat.Size())
			lastModTime = currentStat.ModTime()
		}
	}

	fmt.Println("\n=== Directory Monitoring ===")

	initialFiles, _ := os.ReadDir(testDir)
	lastFileCount := len(initialFiles)

	go func() {
		for i := 1; i <= 3; i++ {
			time.Sleep(1 * time.Second)
			filename := filepath.Join(testDir, fmt.Sprintf("file_%d.txt", i))
			os.WriteFile(filename, []byte("content"), 0644)
			fmt.Printf("Created: %s\n", filename)
		}
		time.Sleep(2 * time.Second)
		os.Remove(filepath.Join(testDir, "file_1.txt"))
		fmt.Println("Removed: file_1.txt")
	}()

	for dirPollCount := 0; dirPollCount < 15; dirPollCount++ {
		time.Sleep(500 * time.Millisecond)

		currentFiles, _ := os.ReadDir(testDir)
		currentFileCount := len(currentFiles)
		if currentFileCount != lastFileCount {
			fmt.Printf("Directory poll %d: File count changed from %d to %d\n",
				dirPollCount+1, lastFileCount, currentFileCount)
			lastFileCount = currentFileCount
		}
	}

	fmt.Println("\n=== File Permission Monitoring ===")

	permFile := filepath.Join(testDir, "perm_test.txt")
	os.WriteFile(permFile, []byte("Permission test"), 0644)

	stat1, _ := os.Stat(permFile)
	fmt.Printf("Initial permissions: %s\n", stat1.Mode())

	os.Chmod(permFile, 0755)
	stat2, _ := os.Stat(permFile)
	fmt.Printf("Current permissions: %s\n", stat2.Mode())

	fmt.Println("\n=== Cleanup ===")
	os.RemoveAll(testDir)
	fmt.Println("File monitoring demo completed!")
}
```

---

## 运行方式

```bash
cd solutions/17_files

# 基础文件操作（写/读/复制/目录/路径）
go run file_operations.go

# 文件权限与元数据（需两个文件：主程序 + 平台专属辅助）
go run file_permissions.go file_stat_windows.go    # Windows
go run file_permissions.go file_stat_unix.go        # Linux/macOS

# 文件系统监控（轮询方式）
go run file_watching.go
```

> **注意 1**：原始 `file_permissions.go` 中 `syscall.Stat_t` 是 Unix 专属类型，在 Windows 上编译失败。已用构建标签拆分为 `file_stat_unix.go` / `file_stat_windows.go`，运行时需带上对应平台的辅助文件。
>
> **注意 2**：原始 `file_operations.go` 中用 `defer file.Close()` 导致文件句柄延迟到 `main` 退出才关闭，Windows 无法删除被占用的文件（cleanup 失败）。已改为用完后立即显式 `Close()`。
>
> **注意 3**：Windows 上 `os.Chmod` 对普通文件几乎无效（仅切换只读位），文档中相应测试结果会显示权限未变化——这是平台差异，非 bug。

---

## 核心要点回顾

1. **`os.WriteFile` / `os.ReadFile`** 是 Go 1.16+ 的快捷 API，适合小文件；大文件用流式 I/O。
2. **`bufio.Scanner` 按行读** 完成后**必须检查 `scanner.Err()`**，否则会漏掉 I/O 错误。
3. **`bufio.Writer` 必须调用 `Flush()`**——缓冲区数据不会自动落盘，`Close` 前要先 Flush。
4. **`io.Copy(dst, src)`** 是文件复制最高效的方式，内部 32KB 缓冲循环读写。
5. **`defer file.Close()` 会推迟到函数返回**——长生命周期函数不要 defer，应显式关闭。
6. **Windows 不允许删除被进程占用的文件**，Unix 可以（inode 引用计数）。
7. **永远用 `filepath.Join` 拼路径**，自动处理平台分隔符；不要用 `+` 或字符串拼接。
8. **`os.ReadDir`** (Go 1.16+) 比 `ioutil.ReadDir` 高效——只读 `DirEntry` 不打开文件。
9. **`os.MkdirAll` 幂等**，目录已存在不报错；`os.Mkdir` 已存在会报错。
10. **权限位用八进制**：`0644`（普通文件）、`0755`（可执行/目录）、`0600`（私密）。
11. **`mode.Perm()` 只返回权限位**，`mode.String()` 返回完整符号（含类型标识如 `d`）。
12. **Windows 上 `os.Chmod` 几乎无效**——只切换只读位，Unix 权限位被忽略。
13. **`filepath.Walk` 递归遍历目录树**，深度优先；Go 1.16+ 推荐 `filepath.WalkDir` 更快。
14. **Go 没有 `os.Exists`**——用 `os.Stat` + `os.IsNotExist(err)` 模拟。
15. **`syscall.Stat_t` 是平台专属**——Windows 上不存在，跨平台代码用 `//go:build` 标签拆分。
16. **轮询监控**简单但有延迟，生产环境用 `fsnotify` 库基于 OS 原生事件通知（inotify/ReadDirectoryChangesW）。
17. **`os.CreateTemp(dir, pattern)`** 创建临时文件，必须自己删除——Go 不自动清理。
