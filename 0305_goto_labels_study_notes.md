# 3.5 Go goto 与标签学习笔记

## 1. goto 基本用法 — 跳跃执行

`goto` 可以无条件跳转到同一函数内的标签位置，跳过中间的代码：

```go
package main

import "fmt"

func main() {
    // goto 跳跃：跳过中间代码
    fmt.Println("Start")
    goto skip
    fmt.Println("This should be skipped")
skip:
    fmt.Println("End")
}
```

执行结果：

```
Start
End
```

**要点**：
- `goto skip` 使程序直接跳转到 `skip:` 标签处，`"This should be skipped"` 这行永远不会执行
- 标签定义格式：`labelName:`（标签名后加冒号），标签本身不执行任何操作
- `goto` 只能跳转到同一函数内的标签，不能跨函数跳转
- `goto` 不能跳过变量声明（Go 规范禁止 goto 跳到变量声明之后的位置，如果该变量在 goto 之前尚未声明）

---

## 2. goto 模拟循环（不推荐，仅作教学演示）

`goto` 可以模拟循环行为，但实际编程中应使用 `for` 循环：

```go
package main

import "fmt"

func main() {
    // goto 模拟循环
    fmt.Println("Goto loop:")
    counter := 0
loop:
    fmt.Println(counter)
    counter++
    if counter < 3 {
        goto loop
    }
    fmt.Println("Done with goto loop")
}
```

执行结果：

```
Goto loop:
0
1
2
Done with goto loop
```

**要点**：
- `goto loop` 跳回到 `loop:` 标签处，配合 `if counter < 3` 条件形成循环效果
- 输出 0、1、2，当 counter=3 时条件不满足，不再 goto，继续执行后续代码
- 这种写法**不推荐**，应该用 `for` 循环替代：
  ```go
  for counter := 0; counter < 3; counter++ {
      fmt.Println(counter)
  }
  ```
- `for` 循环更清晰、更安全，Go 社区强烈建议避免用 goto 模拟循环

---

## 3. goto 用于错误处理/重试模式

`goto` 配合条件判断可以实现重试逻辑：

```go
package main

import "fmt"

func main() {
    // goto 重试模式
    fmt.Println("Error handling with goto:")
    success := false
    attempt := 1
retry:
    fmt.Println("Attempt:", attempt)
    if attempt < 3 && !success {
        if attempt == 2 {
            success = true
        }
        attempt++
        goto retry
    }
    if success {
        fmt.Println("Operation succeeded!")
    } else {
        fmt.Println("Operation failed after 3 attempts")
    }
}
```

执行结果：

```
Error handling with goto:
Attempt: 1
Attempt: 2
Attempt: 3
Operation succeeded!
```

**要点**：
- `retry:` 标签作为重试入口，`goto retry` 实现回到重试点
- 逻辑流程：
  - 第1次尝试：attempt=1，不成功，attempt++ → goto retry
  - 第2次尝试：attempt=2，设置 success=true，attempt++ → goto retry
  - 第3次尝试：attempt=3，条件 `attempt < 3 && !success` 为 false（attempt=3），不再 goto
  - 最终 success=true，输出 "Operation succeeded!"
- 这种重试模式在 C 语言中很常见，但在 Go 中更推荐用 `for` 循环实现：
  ```go
  for attempt := 1; attempt <= 3; attempt++ {
      fmt.Println("Attempt:", attempt)
      // 尝试操作...
      if success { break }
  }
  ```

---

## 4. goto 用于清理模式（cleanup pattern）

`goto` 最实用的场景：在错误发生时跳到清理代码段，确保资源释放：

```go
package main

import "fmt"

func main() {
    // goto 清理模式
    fmt.Println("Cleanup pattern with goto:")
    file := "data.txt"
    processed := false

    fmt.Println("Opening file:", file)
    if file != "data.txt" {
        goto cleanup
    }
    fmt.Println("Processing file...")
    processed = true

cleanup:
    fmt.Println("Cleaning up...")
    if processed {
        fmt.Println("File processed successfully")
    } else {
        fmt.Println("File processing was skipped")
    }
}
```

执行结果：

```
Cleanup pattern with goto:
Opening file: data.txt
Processing file...
Cleaning up...
File processed successfully
```

**要点**：
- 这是 goto 在 Go/C 中最被认可的用法：**统一清理资源**
- 逻辑流程：先打开资源 → 如果有问题 goto cleanup → 正常处理 → 无论成功失败都走到 cleanup
- `cleanup:` 标签处的代码总会执行，确保资源被释放（关闭文件、释放内存等）
- 本例中 `file == "data.txt"`，所以正常处理，processed=true，然后自然流入 cleanup
- 如果 `file != "data.txt"`，会 goto cleanup，processed=false，输出 "File processing was skipped"
- 在 Go 中，更推荐用 `defer` 实现清理，但 goto cleanup 模式在某些复杂场景仍有价值：
  ```go
  // 用 defer 替代：
  func processFile() {
      defer fmt.Println("Cleaning up...")  // 函数返回前自动执行
      // 正常处理逻辑...
  }
  ```

---

## 知识点总结

| 知识点 | 关键概念 |
|---|---|
| goto 基本用法 | `goto label` 无条件跳转到标签，跳过中间代码 |
| goto 模拟循环 | 可以模拟循环但不推荐，应使用 `for` |
| goto 重试模式 | `goto retry` 回到重试点，配合条件判断控制重试次数 |
| goto 清理模式 | `goto cleanup` 跳到资源清理代码段，是最被认可的 goto 用法 |
| 标签规则 | 标签只能在同一函数内使用，goto 不能跳过变量声明 |
| 推荐替代 | 循环用 `for`，重试用 `for`+`break`，清理用 `defer`，goto 应谨慎使用 |
