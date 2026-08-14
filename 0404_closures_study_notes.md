# 4.4 Go 闭包学习笔记

## 1. 闭包基本概念 — 函数捕获外部变量

闭包是一个函数，它"记住"了定义时的外部变量，即使外部函数已经返回，闭包仍能访问和修改这些变量：

```go
package main

import "fmt"

// makeCounter 返回一个闭包函数
// 闭包捕获并持有 count 变量
func makeCounter() func() int {
    count := 0            // 外部变量，被闭包捕获
    return func() int {   // 返回的匿名函数（闭包）
        count++           // 闭包修改捕获的变量
        return count      // 闭包读取捕获的变量
    }
}

func main() {
    counter1 := makeCounter()

    fmt.Println("Counter1 call 1:", counter1()) // count: 0 → 1
    fmt.Println("Counter1 call 2:", counter1()) // count: 1 → 2
    fmt.Println("Counter1 call 3:", counter1()) // count: 2 → 3
}
```

执行结果：

```
Counter1 call 1: 1
Counter1 call 2: 2
Counter1 call 3: 3
```

**要点**：
- `makeCounter()` 执行完毕后返回，但 `count` 变量并没有消失——闭包持有它的引用
- 每次调用 `counter1()` 时，闭包访问同一个 `count` 变量：0 → 1 → 2 → 3
- 闭包 = 函数 + 它引用的外部变量。变量被"封闭"在函数中，所以叫闭包（closure）
- `func() int { count++; return count }` 是匿名函数，它引用了外部的 `count`，构成了闭包
- 返回类型 `func() int` — 表示返回一个"无参数、返回 int"的函数

---

## 2. 闭包的状态独立 — 每次调用工厂函数创建独立状态

每次调用 `makeCounter()` 都创建一个新的 `count` 变量，各闭包持有独立的状态：

```go
package main

import "fmt"

func makeCounter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

func main() {
    counter1 := makeCounter()
    counter2 := makeCounter() // 第二次调用，创建新的 count

    fmt.Println("Counter1 call 1:", counter1()) // counter1 的 count: 0 → 1
    fmt.Println("Counter1 call 2:", counter1()) // counter1 的 count: 1 → 2
    fmt.Println("Counter1 call 3:", counter1()) // counter1 的 count: 2 → 3

    fmt.Println("Counter2 call 1:", counter2()) // counter2 的 count: 0 → 1（独立状态）
    fmt.Println("Counter2 call 2:", counter2()) // counter2 的 count: 1 → 2
}
```

执行结果：

```
Counter1 call 1: 1
Counter1 call 2: 2
Counter1 call 3: 3
Counter2 call 1: 1
Counter2 call 2: 2
```

**要点**：
- `counter1` 和 `counter2` 是两次 `makeCounter()` 调用产生的闭包，各自持有独立的 `count`
- `counter1` 调用 3 次：1 → 2 → 3
- `counter2` 调用 2 次：1 → 2（不受 counter1 影响，从 0 开始独立计数）
- 这就是"工厂函数"模式：`makeCounter` 是工厂，每次调用生产一个带独立状态的闭包
- 闭包捕获的是变量的**引用**（不是值的拷贝），所以多个闭包共享同一个变量时修改互相影响，但不同 makeCounter 调用产生的变量是独立的

---

## 3. 闭包捕获参数 — 函数工厂模式

闭包可以捕获外部函数的参数，生成不同行为的函数：

```go
package main

import "fmt"

// makeMultiplier 返回一个闭包，闭包捕获了 factor 参数
func makeMultiplier(factor int) func(int) int {
    return func(x int) int {
        return x * factor // factor 被闭包捕获，x 是闭包自己的参数
    }
}

func main() {
    multiply3 := makeMultiplier(3) // factor=3 被捕获
    multiply7 := makeMultiplier(7) // factor=7 被捕获

    fmt.Println("3 * 5 =", multiply3(5))   // 5 * 3 = 15
    fmt.Println("3 * 10 =", multiply3(10))  // 10 * 3 = 30

    fmt.Println("7 * 4 =", multiply7(4))    // 4 * 7 = 28
    fmt.Println("7 * 6 =", multiply7(6))    // 6 * 7 = 42
}
```

执行结果：

```
3 * 5 = 15
3 * 10 = 30
7 * 4 = 28
7 * 6 = 42
```

**要点**：
- `makeMultiplier(3)` 传入 `factor=3`，返回的闭包"记住"了 factor=3
- 闭包 `multiply3` 每次调用都用 `x * 3` 计算：5*3=15, 10*3=30
- 闭包 `multiply7` 每次调用都用 `x * 7` 计算：4*7=28, 6*7=42
- 这是**函数工厂模式**：用一个函数生成一系列行为不同但结构相似的函数
- `factor` 是捕获的变量（闭包定义时就确定），`x` 是闭包自己的参数（每次调用时传入）
- 对比：普通函数 `func multiply(x, factor int) int` 每次都要传两个参数；闭包把 factor"固化"了，只需传 x

---

## 知识点总结

| 知识点 | 关键概念 |
|---|---|
| 闭包基本概念 | 函数 + 捕获的外部变量，外部函数返回后变量仍存活 |
| 闭包状态独立 | 每次调用工厂函数创建新变量，各闭包持有独立状态 |
| 闭包捕获参数 | 外部函数的参数被闭包捕获，生成行为不同的函数（函数工厂） |
| 返回函数类型 | `func() int`、`func(int) int` — 返回类型的函数签名 |
| 捕获引用而非值 | 闭包持有变量的引用，修改会影响同源闭包；不同工厂调用产生独立变量 |
