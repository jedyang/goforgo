# 3.3 Go break 与 continue 学习笔记

## 1. break — 退出当前循环

`break` 立即终止当前循环，不再继续迭代：

```go
package main

import "fmt"

func main() {
    numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

    // 用 break 找到第一个大于 5 的数
    fmt.Println("Finding first number > 5:")
    for _, num := range numbers {
        if num > 5 {
            fmt.Printf("Found number greater than 5: %d\n", num)
            break
        }
    }
}
```

执行结果：

```
Finding first number > 5:
Found number greater than 5: 6
```

**要点**：
- `break` 找到 6 后立即退出循环，7、8、9、10 不再检查
- `break` 只退出**当前层**循环，嵌套循环中只退出内层
- 适合"找到即停"的场景：搜索、查找第一个匹配项

---

## 2. continue — 跳过当前迭代

`continue` 跳过本次迭代的剩余代码，直接进入下一次迭代：

```go
package main

import "fmt"

func main() {
    numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

    // 用 continue 只输出偶数
    fmt.Println("Even numbers only:")
    for _, num := range numbers {
        if num%2 == 1 { // 奇数就跳过
            continue
        }
        fmt.Println(num)
    }
}
```

执行结果：

```
Even numbers only:
2
4
6
8
10
```

**要点**：
- `num%2 == 1` 判断奇数，奇数时 `continue` 跳过 `fmt.Println(num)`
- `continue` 不退出循环，只是跳过本次，循环继续到下一个元素
- 常用于"过滤"场景：只处理满足条件的元素，跳过不满足的

---

## 3. 标签 break — 退出多层嵌套循环

普通 `break` 只退出当前层循环，标签 `break` 可以退出指定外层循环：

```go
package main

import "fmt"

func main() {
    // 标签 break：当乘积 >= 4 时退出两层循环
    fmt.Println("Nested loops with labeled break:")
OuterLoop:
    for i := 1; i <= 3; i++ {
        for j := 1; j <= 3; j++ {
            product := i * j
            fmt.Printf("%d * %d = %d\n", i, j, product)
            if product >= 4 {
                fmt.Println("Product >= 4, breaking out of both loops")
                break OuterLoop
            }
        }
    }
}
```

执行结果：

```
Nested loops with labeled break:
1 * 1 = 1
1 * 2 = 2
1 * 3 = 3
2 * 1 = 2
2 * 2 = 4
Product >= 4, breaking out of both loops
```

**要点**：
- `OuterLoop:` 是标签定义，放在循环前面
- `break OuterLoop` 同时退出内层和外层循环，程序继续执行循环之后的代码
- 对比：如果写普通 `break`，只退出内层 `j` 循环，外层 `i` 循环还会继续（i=3 还会执行）
- 标签 break 的实际输出：2*2=4 时直接退出两层循环，没有输出 2*3=3 和 i=3 的任何组合

---

## 4. 标签 continue — 跳到外层循环的下一次迭代

标签 `continue` 不是跳过内层当前迭代，而是直接跳到外层循环的下一次迭代：

```go
package main

import "fmt"

func main() {
    // 标签 continue：当 i == j 时跳到外层下一次迭代
    fmt.Println("Nested loops with labeled continue:")
NextI:
    for i := 1; i <= 3; i++ {
        for j := 1; j <= 3; j++ {
            if i == j {
                fmt.Printf("Skipping i=%d, j=%d (equal values)\n", i, j)
                continue NextI
            }
            fmt.Printf("i=%d, j=%d\n", i, j)
        }
    }
}
```

执行结果：

```
Nested loops with labeled continue:
Skipping i=1, j=1 (equal values)
i=2, j=1
Skipping i=2, j=2 (equal values)
i=3, j=1
i=3, j=2
Skipping i=3, j=3 (equal values)
```

**要点**：
- `continue NextI` 跳到外层 `i` 循环的下一次迭代，内层 `j` 循环剩余的迭代全部跳过
- 对比普通 `continue`：如果只写 `continue`，跳过的是内层 `j` 的当前迭代，`j` 还会继续递增
- 输出分析：
  - i=1, j=1：i==j，跳到 i=2（j=2、j=3 不会执行）
  - i=2, j=1：正常输出；i=2, j=2：跳到 i=3（j=3 不会执行）
  - i=3, j=1：正常输出；i=3, j=2：正常输出；i=3, j=3：跳到 i=4（循环结束）
- 所以缺少了 i=1,j=2、i=1,j=3、i=2,j=3 这些组合

---

## 5. break 与 continue 配合使用 — 质数筛选

在嵌套循环中，`break` 退出内层、`continue` 跳过外层，两者配合完成复杂逻辑：

```go
package main

import "fmt"

func main() {
    // 质数筛选：break 退出内层循环，continue 跳过非质数
    fmt.Println("Prime numbers from 2 to 20:")
    for candidate := 2; candidate <= 20; candidate++ {
        isPrime := true
        for divisor := 2; divisor*divisor <= candidate; divisor++ {
            if candidate%divisor == 0 {
                isPrime = false
                break // 不是质数，退出内层循环
            }
        }
        if !isPrime {
            continue // 跳过非质数
        }
        fmt.Println(candidate)
    }
}
```

执行结果：

```
Prime numbers from 2 to 20:
2
3
5
7
11
13
17
19
```

**要点**：
- 外层循环遍历候选数 2~20，内层循环检查是否有因子
- `break`：找到因子后立即退出内层循环，不需要继续检查更多因子（已确定不是质数）
- `continue`：`isPrime == false` 时跳过 `fmt.Println`，不输出非质数
- `divisor*divisor <= candidate` 是优化：只需要检查到 sqrt(candidate)，不需要检查到 candidate-1
- 两层循环各自控制不同维度：内层用 break 提前退出，外层用 continue 过滤结果

---

## 6. break 与 continue 实战 — 猜数字游戏

综合运用 `break` 和 `continue` 实现游戏逻辑：

```go
package main

import "fmt"

func main() {
    // 猜数字游戏：猜对用 break 退出，猜错用 continue 跳过后续处理
    fmt.Println("Guessing game simulation:")
    secretNumber := 7
    guesses := []int{3, 7, 5, 9, 7, 2}

    for i, guess := range guesses {
        fmt.Printf("Guess %d: %d", i+1, guess)
        if guess == secretNumber {
            fmt.Println(" - Correct! You win!")
            break
        }
        fmt.Println(" - Wrong, try again")
        continue // 跳过后续处理（此处 continue 是示范用途）
    }
}
```

执行结果：

```
Guessing game simulation:
Guess 1: 3 - Wrong, try again
Guess 2: 7 - Correct! You win!
```

**要点**：
- 猜对（guess==7）时输出 "Correct!" 并 `break` 退出循环，后续猜测不再执行
- 猜错时输出 "Wrong, try again" 并 `continue` 跳过后续代码
- 注意：第2次猜测就猜对了，后面的 5、9、7、2 不会被处理
- 此处的 `continue` 在功能上等于循环自然结束（因为后面没有更多代码），但展示了 continue 的用法模式

---

## 知识点总结

| 知识点 | 关键概念 |
|---|---|
| break | 立即退出当前层循环，适合"找到即停"场景 |
| continue | 跳过本次迭代剩余代码，适合"过滤"场景 |
| 标签 break | `break LabelName` 退出指定外层循环，适合多层嵌套 |
| 标签 continue | `continue LabelName` 跳到外层下一次迭代，内层剩余迭代全部跳过 |
| break+continue 配合 | 内层 break 提前退出，外层 continue 过滤结果 |
| 实战应用 | 搜索用 break，筛选用 continue，嵌套用标签 break/continue |
