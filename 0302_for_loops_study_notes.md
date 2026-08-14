# Go for 循环学习笔记

## 1. 基本 for 循环 — Go 只有 for，没有 while/do-while

Go 只有一种循环结构 `for`，但可以通过不同写法实现 C 语言中 `for`、`while`、`do-while` 的所有功能。

经典三段式 `for`（初始化; 条件; 后置操作）：

```go
package main

import "fmt"

func main() {
    // 基本 for 循环：打印 1 到 5
    fmt.Println("Numbers 1 to 5:")
    for i := 1; i <= 5; i++ {
        fmt.Println(i)
    }
}
```

执行结果：

```
1
2
3
4
5
```

**要点**：
- `for i := 1; i <= 5; i++` 三段含义：初始化 → 条件判断 → 每次迭代后执行
- `i` 的作用域仅限循环体内，循环结束后 `i` 不可访问
- Go 的 `for` 不需要括号包裹条件（和 C 的 `for(i=1; i<=5; i++)` 不同）

---

## 2. for 循环步长控制

通过修改后置操作，可以控制循环步长：

```go
package main

import "fmt"

func main() {
    // 步长为 2，打印偶数 2 到 10
    fmt.Println("Even numbers 2 to 10:")
    for i := 2; i <= 10; i += 2 {
        fmt.Println(i)
    }
}
```

执行结果：

```
2
4
6
8
10
```

**要点**：
- `i += 2` 每次增加 2，实现步长控制
- Go 没有 `++i` 或 `i++` 作为表达式（只可作为语句），不支持 `i += 2` 写在条件内
- 步长可以是任意值：`i += 3`、`i *= 2`、`i /= 2` 等都可以

---

## 3. while 风格的 for 循环

省略初始化和后置操作，只保留条件，就变成了 while 循环：

```go
package main

import "fmt"

func main() {
    // while 风格：从 5 倒数到 1
    fmt.Println("Countdown from 5:")
    count := 5
    for count > 0 {
        fmt.Println(count)
        count--
    }
}
```

执行结果：

```
5
4
3
2
1
```

**要点**：
- `for count > 0` 等价于 C 的 `while (count > 0)`，Go 没有独立的 `while` 关键字
- `count` 在循环外声明，循环结束后 `count` 值为 0，仍可访问
- 注意 `count--` 必须在循环体内手动递减，否则会死循环

---

## 4. 无限循环与 break

省略所有三段（初始化、条件、后置），就是无限循环，配合 `break` 退出：

```go
package main

import "fmt"

func main() {
    // 无限循环：当 i >= 3 时 break 退出
    fmt.Println("Infinite loop with break:")
    i := 0
    for {
        fmt.Println("i is", i)
        i++
        if i >= 3 {
            break
        }
    }
}
```

执行结果：

```
i is 0
i is 1
i is 2
```

**要点**：
- `for {}` 是无限循环，等价于 C 的 `while(1)` 或 `for(;;)`
- `break` 立即退出当前循环
- 无限循环常见场景：服务器监听、事件循环、需要复杂退出条件时
- 循环体内必须最终有 `break`（或 `return`），否则程序永远不会结束

---

## 5. continue 跳过当前迭代

`continue` 跳过本次迭代的剩余代码，直接进入下一次迭代：

```go
package main

import "fmt"

func main() {
    // 打印 1 到 10，跳过 5
    fmt.Println("Numbers 1 to 10, skipping 5:")
    for i := 1; i <= 10; i++ {
        if i == 5 {
            continue
        }
        fmt.Println(i)
    }
}
```

执行结果：

```
1
2
3
4
6
7
8
9
10
```

**要点**：
- `continue` 跳过本次迭代，`i == 5` 时 `fmt.Println(i)` 不执行，但 `i++` 仍会执行
- 输出中没有 5，但 6 之后正常继续
- `continue` 只影响当前循环层，不影响外层循环

---

## 6. 嵌套 for 循环

for 循环可以嵌套使用，内层循环每次完整执行后外层才推进一步：

```go
package main

import "fmt"

func main() {
    // 3x3 乘法表
    fmt.Println("3x3 multiplication table:")
    for i := 1; i <= 3; i++ {
        for j := 1; j <= 3; j++ {
            fmt.Printf("%d x %d = %d\n", i, j, i*j)
        }
    }
}
```

执行结果：

```
1 x 1 = 1
1 x 2 = 2
1 x 3 = 3
2 x 1 = 2
2 x 2 = 4
2 x 3 = 6
3 x 1 = 3
3 x 2 = 6
3 x 3 = 9
```

**要点**：
- 外层 `i` 每推进一步，内层 `j` 从 1 到 3 完整遍历一遍
- `i` 和 `j` 的作用域各自限制在自己的循环层级
- 嵌套循环中 `break` 只退出当前层循环，不影响外层。如需退出外层，可使用标签（label）：
  ```go
  outer:
      for i := 1; i <= 3; i++ {
          for j := 1; j <= 3; j++ {
              if i*j == 6 {
                  break outer  // 退出外层循环
              }
          }
      }
  ```

---

## 知识点总结

| 知识点 | 关键概念 |
|---|---|
| 基本 for 循环 | `for init; condition; post {}` — Go 唯一的循环结构 |
| 步长控制 | `i += 2` 等修改后置操作，实现自定义步长 |
| while 风格 | `for condition {}` — 等价于 while，Go 没有 while 关键字 |
| 无限循环 | `for {}` — 等价于 while(1)，配合 break 退出 |
| break | 立即退出当前循环层 |
| continue | 跳过本次迭代剩余代码，进入下一次迭代 |
| 嵌套循环 | 外层每推一步，内层完整遍历；break 只退出当前层 |
| 标签 break | `break outer` 退出指定外层循环 |
