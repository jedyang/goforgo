# 设计模式 Go 实现 — design_patterns.go

> 经典设计模式解决"如何组织代码"。Go 用接口和组合而非继承，实现更简洁。

---

## 知识点总览

| # | 模式 | Go 实现要点 |
|---|------|------------|
| 1 | Singleton | `sync.Once.Do` 保证只初始化一次 |
| 2 | Factory | 函数返回接口类型，按参数 switch 分发 |
| 3 | Observer | `Subject` 持 `[]Observer`，`Notify` 遍历调用 `Update` |
| 4 | Strategy | 接口 + 嵌入字段，运行时切换实现 |
| 5 | Decorator | 嵌入原接口 + 包装新方法 |
| 6 | Command | 把动作封装为对象，支持 `Execute` / `Undo` |

---

## 1. Singleton — `sync.Once`

```go
type Logger struct{}

var (
    loggerInstance *Logger
    loggerOnce     sync.Once
)

func GetLogger() *Logger {
    loggerOnce.Do(func() {                        // ← 只执行一次，多 goroutine 安全
        loggerInstance = &Logger{}
    })
    return loggerInstance
}

func (l *Logger) Log(message string) {
    fmt.Printf("[LOG] %s: %s\n", time.Now().Format("15:04:05"), message)
}
```

**执行结果**：

```
=== Singleton Pattern ===
[LOG] 16:57:01: First message
[LOG] 16:57:01: Second message
Same instance: true                            ← 两次 GetLogger 返回同一指针
```

**要点**：
- `sync.Once.Do(f)` 保证 `f` 在**整个进程生命周期内只执行一次**——即使并发调用
- 比 `var instance = &Logger{}` 的"包级初始化"更灵活：可延迟到首次使用
- **Go 推荐做法**：能用包级变量就用包级变量；需要懒加载或带初始化逻辑才用 `sync.Once`
- **不推荐**：`var mu sync.Mutex; if instance == nil { mu.Lock(); ... }` 双重检查——容易写错

---

## 2. Factory — 函数返回接口

```go
type Animal interface {
    MakeSound() string
    GetType() string
}

type Dog struct{ Name string }
func (d Dog) MakeSound() string { return "Woof!" }
func (d Dog) GetType() string  { return "Dog" }

type Cat struct{ Name string }
func (c Cat) MakeSound() string { return "Meow!" }
func (c Cat) GetType() string  { return "Cat" }

func CreateAnimal(animalType, name string) Animal {
    switch animalType {
    case "dog":
        return Dog{Name: name}
    case "cat":
        return Cat{Name: name}
    default:
        return nil                              // ← 未知类型返回 nil
    }
}
```

**执行结果**：

```
=== Factory Pattern ===
Creating animals:
Created Dog named Buddy: Woof!
Created Cat named Whiskers: Meow!
Created Dog named Rex: Woof!
Unknown animal type: bird                       ← 优雅处理未知类型
```

**要点**：
- Go **没有构造函数关键字**——用 `NewXxx` / `CreateXxx` 命名的工厂函数代替
- 返回**接口类型**而非具体类型——调用方只依赖抽象，易于替换实现
- 返回 `nil` 表示无法创建——调用方必须判空
- 比 Java 的"工厂方法 + 抽象工厂"轻量得多，本质就是函数 + switch

---

## 3. Observer — 订阅/通知

```go
type Observer interface {
    Update(message string)
}

type Subject interface {
    Subscribe(observer Observer)
    Unsubscribe(observer Observer)
    Notify(message string)
}

type NewsAgency struct {
    observers []Observer
}

func (na *NewsAgency) Subscribe(observer Observer) {
    na.observers = append(na.observers, observer)
}

func (na *NewsAgency) Unsubscribe(observer Observer) {
    for i, obs := range na.observers {
        if obs == observer {
            // 切片删除元素的惯用法
            na.observers = append(na.observers[:i], na.observers[i+1:]...)
            break
        }
    }
}

func (na *NewsAgency) Notify(message string) {
    for _, observer := range na.observers {
        observer.Update(message)               // ← 多态调用
    }
}
```

**执行结果**：

```
=== Observer Pattern ===
NewsAgency: Publishing news - Breaking: Go 1.22 Released!
[CNN] Received news: Breaking: Go 1.22 Released!
[BBC] Received news: Breaking: Go 1.22 Released!
[Fox] Received news: Breaking: Go 1.22 Released!

Unsubscribing BBC...
NewsAgency: Publishing news - Update: New Go features announced
[CNN] Received news: Update: New Go features announced
[Fox] Received news: Update: New Go features announced              ← BBC 不再收到
```

**要点**：
- `Subject` 持 `[]Observer` 接口切片——松耦合，观察者只需实现 `Update`
- `Notify` 同步调用——若 Observer 慢会阻塞发布者；生产环境可改为 goroutine 或带缓冲 channel
- `Unsubscribe` 用 `append(slice[:i], slice[i+1:]...)` 删除——会**修改原切片顺序**
- **生产环境并发版本**需要 `sync.Mutex` 保护 `observers` 切片

---

## 4. Strategy — 接口 + 运行时切换

```go
type PaymentStrategy interface {
    Pay(amount float64) string
}

type CreditCard struct{ Number string }
func (cc CreditCard) Pay(amount float64) string {
    return fmt.Sprintf("Paid $%.2f using Credit Card ending in %s",
        amount, cc.Number[len(cc.Number)-4:])
}

type PayPal struct{ Email string }
func (pp PayPal) Pay(amount float64) string {
    return fmt.Sprintf("Paid $%.2f using PayPal account %s", amount, pp.Email)
}

type BitCoin struct{ Address string }
func (bc BitCoin) Pay(amount float64) string {
    return fmt.Sprintf("Paid $%.2f using Bitcoin to %s", amount, bc.Address[:8]+"...")
}

type ShoppingCart struct {
    paymentStrategy PaymentStrategy              // ← 持有策略接口
}

func (sc *ShoppingCart) SetPaymentStrategy(strategy PaymentStrategy) {
    sc.paymentStrategy = strategy                // ← 运行时切换
}

func (sc *ShoppingCart) Checkout(amount float64) {
    if sc.paymentStrategy != nil {
        fmt.Println(sc.paymentStrategy.Pay(amount))
    }
}
```

**执行结果**：

```
=== Strategy Pattern ===

Payment method 1:
Paid $99.99 using Credit Card ending in 3456

Payment method 2:
Paid $99.99 using PayPal account user@example.com

Payment method 3:
Paid $99.99 using Bitcoin to 1A2B3C4D...
```

**要点**：
- **策略模式 = 函数指针 + 接口**——Go 用接口天然实现，比 Java 简洁
- `ShoppingCart` 不依赖具体支付方式，**只依赖接口**
- **Go 风格变体**：直接传函数 `func(amount float64) string`，不需要接口——简单场景更地道
- 切换策略时无需重启对象，运行时改变行为

---

## 5. Decorator — 嵌入 + 包装

```go
type Coffee interface {
    Cost() float64
    Description() string
}

type SimpleCoffee struct{}
func (sc SimpleCoffee) Cost() float64        { return 2.0 }
func (sc SimpleCoffee) Description() string  { return "Simple Coffee" }

// 装饰器基类：嵌入 Coffee 接口字段
type CoffeeDecorator struct {
    coffee Coffee
}

type MilkDecorator struct {
    CoffeeDecorator                          // ← 嵌入基类，拿到 coffee 字段
}
func (md MilkDecorator) Cost() float64 {
    return md.coffee.Cost() + 0.5            // ← 包装原方法 + 新行为
}
func (md MilkDecorator) Description() string {
    return md.coffee.Description() + ", Milk"
}

type SugarDecorator struct {
    CoffeeDecorator
}
func (sd SugarDecorator) Cost() float64 {
    return sd.coffee.Cost() + 0.2
}
func (sd SugarDecorator) Description() string {
    return sd.coffee.Description() + ", Sugar"
}

// 嵌套使用
coffeeWithMilk := MilkDecorator{CoffeeDecorator{coffee: SimpleCoffee{}}}
coffeeWithMilkAndSugar := SugarDecorator{CoffeeDecorator{coffee: coffeeWithMilk}}
```

**执行结果**：

```
=== Decorator Pattern ===
Base: Simple Coffee - $2.00
With milk: Simple Coffee, Milk - $2.50
With milk and sugar: Simple Coffee, Milk, Sugar - $2.70
```

**要点**：
- 装饰器**实现同一接口** + **持有原接口字段**——递归包装
- Go 用结构体嵌入比 Java 的继承更灵活：能嵌套任意层
- **经典场景**：HTTP 中间件、日志装饰器、限流装饰器
- **Go 标准库示例**：`io.Reader` → `bufio.Reader` → `gzip.Reader` 链

---

## 6. Command — 动作封装为对象

```go
type Command interface {
    Execute()
    Undo()
}

type Light struct {
    Location string
    IsOn     bool
}

func (l *Light) TurnOn()  { l.IsOn = true;  fmt.Printf("%s light is ON\n", l.Location) }
func (l *Light) TurnOff() { l.IsOn = false; fmt.Printf("%s light is OFF\n", l.Location) }

// 具体命令：开灯
type LightOnCommand struct {
    light *Light
}
func (loc *LightOnCommand) Execute() { loc.light.TurnOn() }
func (loc *LightOnCommand) Undo()    { loc.light.TurnOff() }   // ← 开灯的 undo 是关灯

// 具体命令：关灯
type LightOffCommand struct {
    light *Light
}
func (lfc *LightOffCommand) Execute() { lfc.light.TurnOff() }
func (lfc *LightOffCommand) Undo()    { lfc.light.TurnOn() }

// 调用者：遥控器
type RemoteControl struct {
    commands    []Command
    lastCommand Command                              // ← 用于 undo
}

func (rc *RemoteControl) PressButton(slot int) {
    if slot < len(rc.commands) && rc.commands[slot] != nil {
        rc.commands[slot].Execute()
        rc.lastCommand = rc.commands[slot]
    }
}

func (rc *RemoteControl) PressUndo() {
    if rc.lastCommand != nil {
        rc.lastCommand.Undo()
        rc.lastCommand = nil                          // ← undo 后清空，防止重复 undo
    }
}
```

**执行结果**：

```
=== Command Pattern ===
Testing remote control:
Living Room light is ON
Kitchen light is ON
Living Room light is OFF

Testing undo:
Living Room light is ON                              ← undo "关灯" = 开灯
```

**要点**：
- **把动作封装成对象** → 可排队、记录、撤销——事务系统、宏命令的基础
- `Undo` 通常调用"反操作"——开 ↔ 关、加 ↔ 减
- 只记录最近一条命令；要支持多步 undo 需用栈
- **Go 风格变体**：直接用 `func()` 闭包更简洁，但失去统一接口

---

## 设计模式 Go 实现对照

| 模式 | Go 习惯实现 | 不推荐 |
|------|------------|--------|
| Singleton | `sync.Once` 或包级变量 | 双重检查锁 |
| Factory | 函数返回接口 | "工厂类" |
| Observer | 切片 + 接口 + `Notify` 循环 | `java.util.Observable` 类 |
| Strategy | 接口 / 函数类型 | 抽象类继承链 |
| Decorator | 嵌入接口字段 + 包装 | 多层继承 |
| Command | `func()` 闭包或接口 | 复杂类层次 |

---

## 完整可运行代码

```go
// design_patterns.go - SOLUTION
// Learn common design patterns implementation in Go

package main

import (
	"fmt"
	"sync"
	"time"
)

// === Singleton Pattern ===
type Logger struct{}

var (
	loggerInstance *Logger
	loggerOnce     sync.Once
)

func GetLogger() *Logger {
	loggerOnce.Do(func() { loggerInstance = &Logger{} })
	return loggerInstance
}

func (l *Logger) Log(message string) {
	fmt.Printf("[LOG] %s: %s\n", time.Now().Format("15:04:05"), message)
}

// === Factory Pattern ===
type Animal interface {
	MakeSound() string
	GetType() string
}

type Dog struct{ Name string }
func (d Dog) MakeSound() string { return "Woof!" }
func (d Dog) GetType() string   { return "Dog" }

type Cat struct{ Name string }
func (c Cat) MakeSound() string { return "Meow!" }
func (c Cat) GetType() string   { return "Cat" }

func CreateAnimal(animalType, name string) Animal {
	switch animalType {
	case "dog": return Dog{Name: name}
	case "cat": return Cat{Name: name}
	default:    return nil
	}
}

// === Observer Pattern ===
type Observer interface { Update(message string) }
type Subject interface {
	Subscribe(observer Observer)
	Unsubscribe(observer Observer)
	Notify(message string)
}

type NewsAgency struct{ observers []Observer }

func (na *NewsAgency) Subscribe(observer Observer) {
	na.observers = append(na.observers, observer)
}
func (na *NewsAgency) Unsubscribe(observer Observer) {
	for i, obs := range na.observers {
		if obs == observer {
			na.observers = append(na.observers[:i], na.observers[i+1:]...)
			break
		}
	}
}
func (na *NewsAgency) Notify(message string) {
	for _, observer := range na.observers { observer.Update(message) }
}
func (na *NewsAgency) PublishNews(news string) {
	fmt.Printf("NewsAgency: Publishing news - %s\n", news)
	na.Notify(news)
}

type NewsChannel struct{ Name string }
func (nc *NewsChannel) Update(message string) {
	fmt.Printf("[%s] Received news: %s\n", nc.Name, message)
}

// === Strategy Pattern ===
type PaymentStrategy interface { Pay(amount float64) string }

type CreditCard struct{ Number string }
func (cc CreditCard) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using Credit Card ending in %s",
		amount, cc.Number[len(cc.Number)-4:])
}

type PayPal struct{ Email string }
func (pp PayPal) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using PayPal account %s", amount, pp.Email)
}

type BitCoin struct{ Address string }
func (bc BitCoin) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using Bitcoin to %s", amount, bc.Address[:8]+"...")
}

type ShoppingCart struct{ paymentStrategy PaymentStrategy }
func (sc *ShoppingCart) SetPaymentStrategy(strategy PaymentStrategy) {
	sc.paymentStrategy = strategy
}
func (sc *ShoppingCart) Checkout(amount float64) {
	if sc.paymentStrategy != nil {
		fmt.Println(sc.paymentStrategy.Pay(amount))
	} else {
		fmt.Println("No payment method selected")
	}
}

// === Decorator Pattern ===
type Coffee interface {
	Cost() float64
	Description() string
}

type SimpleCoffee struct{}
func (sc SimpleCoffee) Cost() float64       { return 2.0 }
func (sc SimpleCoffee) Description() string { return "Simple Coffee" }

type CoffeeDecorator struct{ coffee Coffee }

type MilkDecorator struct{ CoffeeDecorator }
func (md MilkDecorator) Cost() float64       { return md.coffee.Cost() + 0.5 }
func (md MilkDecorator) Description() string { return md.coffee.Description() + ", Milk" }

type SugarDecorator struct{ CoffeeDecorator }
func (sd SugarDecorator) Cost() float64       { return sd.coffee.Cost() + 0.2 }
func (sd SugarDecorator) Description() string { return sd.coffee.Description() + ", Sugar" }

// === Command Pattern ===
type Command interface {
	Execute()
	Undo()
}

type Light struct {
	Location string
	IsOn     bool
}

func (l *Light) TurnOn()  { l.IsOn = true;  fmt.Printf("%s light is ON\n", l.Location) }
func (l *Light) TurnOff() { l.IsOn = false; fmt.Printf("%s light is OFF\n", l.Location) }

type LightOnCommand struct{ light *Light }
func (loc *LightOnCommand) Execute() { loc.light.TurnOn() }
func (loc *LightOnCommand) Undo()    { loc.light.TurnOff() }

type LightOffCommand struct{ light *Light }
func (lfc *LightOffCommand) Execute() { lfc.light.TurnOff() }
func (lfc *LightOffCommand) Undo()    { lfc.light.TurnOn() }

type RemoteControl struct {
	commands    []Command
	lastCommand Command
}

func (rc *RemoteControl) SetCommand(slot int, command Command) {
	if slot >= len(rc.commands) {
		for len(rc.commands) <= slot {
			rc.commands = append(rc.commands, nil)
		}
	}
	rc.commands[slot] = command
}

func (rc *RemoteControl) PressButton(slot int) {
	if slot < len(rc.commands) && rc.commands[slot] != nil {
		rc.commands[slot].Execute()
		rc.lastCommand = rc.commands[slot]
	}
}

func (rc *RemoteControl) PressUndo() {
	if rc.lastCommand != nil {
		rc.lastCommand.Undo()
		rc.lastCommand = nil
	}
}

func main() {
	fmt.Println("=== Design Patterns in Go ===")

	fmt.Println("\n=== Singleton Pattern ===")
	logger1 := GetLogger()
	logger2 := GetLogger()
	logger1.Log("First message")
	logger2.Log("Second message")
	fmt.Printf("Same instance: %t\n", logger1 == logger2)

	fmt.Println("\n=== Factory Pattern ===")
	animals := []struct {
		animalType string
		name       string
	}{
		{"dog", "Buddy"},
		{"cat", "Whiskers"},
		{"dog", "Rex"},
		{"bird", "Tweety"},
	}
	fmt.Println("Creating animals:")
	for _, spec := range animals {
		animal := CreateAnimal(spec.animalType, spec.name)
		if animal != nil {
			fmt.Printf("Created %s named %s: %s\n",
				animal.GetType(), spec.name, animal.MakeSound())
		} else {
			fmt.Printf("Unknown animal type: %s\n", spec.animalType)
		}
	}

	fmt.Println("\n=== Observer Pattern ===")
	newsAgency := &NewsAgency{}
	cnn := &NewsChannel{Name: "CNN"}
	bbc := &NewsChannel{Name: "BBC"}
	fox := &NewsChannel{Name: "Fox"}
	newsAgency.Subscribe(cnn)
	newsAgency.Subscribe(bbc)
	newsAgency.Subscribe(fox)
	newsAgency.PublishNews("Breaking: Go 1.22 Released!")
	fmt.Println("\nUnsubscribing BBC...")
	newsAgency.Unsubscribe(bbc)
	newsAgency.PublishNews("Update: New Go features announced")

	fmt.Println("\n=== Strategy Pattern ===")
	cart := &ShoppingCart{}
	paymentMethods := []PaymentStrategy{
		CreditCard{Number: "1234-5678-9012-3456"},
		PayPal{Email: "user@example.com"},
		BitCoin{Address: "1A2B3C4D5E6F7G8H9I0J"},
	}
	amount := 99.99
	for i, method := range paymentMethods {
		fmt.Printf("\nPayment method %d:\n", i+1)
		cart.SetPaymentStrategy(method)
		cart.Checkout(amount)
	}

	fmt.Println("\n=== Decorator Pattern ===")
	coffee := SimpleCoffee{}
	fmt.Printf("Base: %s - $%.2f\n", coffee.Description(), coffee.Cost())
	coffeeWithMilk := MilkDecorator{CoffeeDecorator{coffee: coffee}}
	fmt.Printf("With milk: %s - $%.2f\n", coffeeWithMilk.Description(), coffeeWithMilk.Cost())
	coffeeWithMilkAndSugar := SugarDecorator{CoffeeDecorator{coffee: coffeeWithMilk}}
	fmt.Printf("With milk and sugar: %s - $%.2f\n",
		coffeeWithMilkAndSugar.Description(), coffeeWithMilkAndSugar.Cost())

	fmt.Println("\n=== Command Pattern ===")
	livingRoomLight := &Light{Location: "Living Room", IsOn: false}
	kitchenLight := &Light{Location: "Kitchen", IsOn: false}
	livingRoomLightOn := &LightOnCommand{light: livingRoomLight}
	livingRoomLightOff := &LightOffCommand{light: livingRoomLight}
	kitchenLightOn := &LightOnCommand{light: kitchenLight}
	remote := &RemoteControl{}
	remote.SetCommand(0, livingRoomLightOn)
	remote.SetCommand(1, livingRoomLightOff)
	remote.SetCommand(2, kitchenLightOn)
	fmt.Println("Testing remote control:")
	remote.PressButton(0)
	remote.PressButton(2)
	remote.PressButton(1)
	fmt.Println("\nTesting undo:")
	remote.PressUndo()
	remote.PressUndo()
}
```

---

## 运行方式

```bash
cd solutions/20_advanced
go run design_patterns.go
```

---

## 核心要点回顾

1. **Singleton 用 `sync.Once`**——比双重检查锁安全、比包级变量灵活（支持懒加载）
2. **Factory 是函数返回接口**——Go 没有关键字，工厂函数 + switch 分发即可
3. **Observer 的 `Notify` 同步调用**——慢观察者会阻塞发布者，生产环境用 channel 或 goroutine
4. **Strategy = 接口或函数类型**——简单场景直接传 `func` 更地道，复杂场景用接口
5. **Decorator = 嵌入接口字段 + 包装**——HTTP 中间件、`io.Reader` 链都用这个模式
6. **Command 把动作封装成对象**——支持排队、撤销、记录；Go 也可用闭包 `func()` 替代
7. **设计模式不是银弹**——Go 鼓励组合优于继承，简单场景别套模式
