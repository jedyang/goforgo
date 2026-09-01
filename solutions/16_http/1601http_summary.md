# 16. Go HTTP 编程 (HTTP Programming)

> Go 标准库 `net/http` 提供了完整的 HTTP 客户端和服务端能力，无需任何第三方框架。本节覆盖三个核心场景：HTTP 客户端（GET/POST/并发请求）、HTTP 服务器（路由/JSON API）、中间件模式（日志/认证/CORS/链式组合）。

---

## 知识点总览

| # | 知识点 | 核心机制 |
|---|--------|---------|
| 1 | `http.Get` — 基础 GET 请求 | 快捷函数，返回 `*http.Response` |
| 2 | 响应体读取与关闭 | `io.ReadAll(resp.Body)` + `defer resp.Body.Close()` |
| 3 | `http.Post` — POST JSON | 发送 JSON 请求体 |
| 4 | 自定义 `http.Client` | 超时控制、连接池复用 |
| 5 | `http.NewRequest` — 定制请求 | 自定义 Header、Method、Body |
| 6 | 并发 HTTP 请求 | goroutine + channel + select 超时 |
| 7 | `http.ServeMux` — 路由 | 模式匹配注册 handler |
| 8 | Handler 与 HandlerFunc | `http.Handler` 接口 + 函数适配器 |
| 9 | JSON API 响应封装 | `writeJSON` / `writeError` 辅助函数 |
| 10 | 路径参数提取 | `strings.TrimPrefix` + `strconv.Atoi` |
| 11 | `http.Server` 超时配置 | ReadTimeout / WriteTimeout / IdleTimeout |
| 12 | 静态文件服务 | `http.FileServer` + `http.StripPrefix` |
| 13 | 中间件模式 | `func(http.Handler) http.Handler` 签名 |
| 14 | 认证中间件 | 解析 `Authorization` Bearer token |
| 15 | CORS 中间件 | 预检 OPTIONS 请求处理 |
| 16 | 中间件链式组合 | `chainMiddleware` 反序包装 |

---

## 一、HTTP 客户端 — http_client.go

### 1. 基础 GET 请求 + JSON 解码

```go
type Post struct {
    UserID int    `json:"userId"`
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Body   string `json:"body"`
}

// GET 请求
resp, err := http.Get("https://jsonplaceholder.typicode.com/posts/1")
if err != nil {
    return
}
defer resp.Body.Close()               // ⚠️ 必须关闭，否则连接泄漏

body, err := io.ReadAll(resp.Body)    // 读取完整响应体

// 解码 JSON
var post Post
json.Unmarshal(body, &post)
fmt.Printf("Post: %+v\n", post)
```

**执行结果**：

```
=== Basic GET Request ===
Status: 200 OK
Response: {...JSON 数据...}
Post: {UserID:1 ID:1 Title:sunt aut facere repellat provident occaecati excepturi optio reprehenderit Body:quia et suscipit...}
```

**要点**：
- `http.Get(url)` 是 `http.DefaultClient.Get()` 的快捷方式
- **`defer resp.Body.Close()` 必写**——即使不读 body 也要关闭，否则底层 TCP 连接无法复用
- `resp.Status` 是字符串 `"200 OK"`，`resp.StatusCode` 是 int `200`

---

### 2. POST 请求发送 JSON

```go
newPost := Post{UserID: 1, Title: "My New Post", Body: "This is the content..."}

jsonData, _ := json.Marshal(newPost)

// POST：URL、Content-Type、请求体 Reader
resp, err := http.Post(
    "https://jsonplaceholder.typicode.com/posts",
    "application/json",
    bytes.NewBuffer(jsonData),        // []byte → io.Reader
)
defer resp.Body.Close()
```

**执行结果**：

```
=== POST Request with JSON ===
POST Status: 201 Created
POST Response: {
  "userId": 1,
  "id": 101,
  "title": "My New Post",
  "body": "This is the content of my new post."
}
```

**要点**：
- `bytes.NewBuffer(jsonData)` 将 `[]byte` 转为 `io.Reader`
- 服务器返回 `201 Created` 表示资源创建成功
- jsonplaceholder.typicode.com 是免费测试 API，返回模拟数据

---

### 3. 自定义 Client + 定制请求头

```go
// 带超时的客户端（DefaultClient 无超时，生产环境危险）
client := &http.Client{
    Timeout: 10 * time.Second,
}

// 构造请求（可定制 Method/Header/Body）
req, err := http.NewRequest("GET", "https://jsonplaceholder.typicode.com/posts", nil)
req.Header.Set("User-Agent", "GoForGo-Client/1.0")
req.Header.Set("Accept", "application/json")
req.Header.Set("Custom-Header", "CustomValue")

// 执行请求
resp, err := client.Do(req)
defer resp.Body.Close()

// 遍历响应头
for name, values := range resp.Header {
    for _, value := range values {
        fmt.Printf("  %s: %s\n", name, value)
    }
}
```

**执行结果**（节选）：

```
=== Custom HTTP Client ===
Custom client status: 200 OK
Response headers:
  Content-Type: application/json; charset=utf-8
  Server: cloudflare
  X-Powered-By: Express
  X-Ratelimit-Limit: 1000
  ...
```

**要点**：
- `http.DefaultClient` **没有超时**，会无限等待——生产必须自定义 `Timeout`
- `http.NewRequest(method, url, body)` — `body` 传 `nil` 表示无请求体
- `Header.Set(k, v)` 覆盖式设置；`Header.Add(k, v)` 追加式（可重复）
- 同一个 `client` 可复用，内部维护连接池

---

### 4. 并发请求 — goroutine + channel + select

```go
urls := []string{
    "https://jsonplaceholder.typicode.com/posts/1",
    "https://jsonplaceholder.typicode.com/posts/2",
    "https://jsonplaceholder.typicode.com/posts/3",
}

results := make(chan string, len(urls))    // 带缓冲 channel
errors := make(chan error, len(urls))

// 每个请求一个 goroutine
for i, url := range urls {
    go func(id int, url string) {
        resp, err := http.Get(url)
        if err != nil {
            errors <- fmt.Errorf("request %d failed: %v", id+1, err)
            return
        }
        defer resp.Body.Close()

        body, _ := io.ReadAll(resp.Body)
        var post Post
        json.Unmarshal(body, &post)
        results <- fmt.Sprintf("Post %d: %s", post.ID, post.Title)
    }(i, url)                              // ⚠️ 循环变量需作为参数传入
}

// 收集结果（select 处理成功/失败/超时三种情况）
for i := 0; i < len(urls); i++ {
    select {
    case result := <-results:
        fmt.Printf("Success: %s\n", result)
    case err := <-errors:
        fmt.Printf("Error: %v\n", err)
    case <-time.After(5 * time.Second):
        fmt.Println("Timeout waiting for response")
    }
}
```

**执行结果**：

```
=== Multiple Requests ===
Success: Post 3: ea molestias quasi exercitationem repellat qui ipsa sit aut
Success: Post 2: qui est esse
Success: Post 1: sunt aut facere repellat provident occaecati excepturi optio reprehenderit
```

**要点**：
- **结果顺序不确定**（Post 3 先返回）——并发天然无序
- channel 缓冲区大小 = 请求数，避免 goroutine 阻塞
- `select` 同时监听成功、失败、超时三条通道
- Go 1.22+ 循环变量每次迭代是新变量，`go func(id, url)` 传参在旧版本是必须的

---

## 二、HTTP 服务器 — http_server.go

### 5. 路由注册与服务器启动

```go
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

var users = []User{
    {ID: 1, Name: "Alice", Email: "alice@example.com"},
    {ID: 2, Name: "Bob", Email: "bob@example.com"},
    {ID: 3, Name: "Charlie", Email: "charlie@example.com"},
}

func main() {
    mux := http.NewServeMux()

    mux.Handle("/", loggingMiddleware(http.HandlerFunc(rootHandler)))
    mux.HandleFunc("/api/users", usersHandler)      // 精确匹配
    mux.HandleFunc("/api/users/", userHandler)      // 尾斜杠 = 前缀匹配
    mux.HandleFunc("/api/health", healthHandler)

    // 静态文件服务
    fileServer := http.FileServer(http.Dir("./static"))
    mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

    // 服务器配置（带超时）
    server := &http.Server{
        Addr:         ":8080",
        Handler:      mux,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }
    server.ListenAndServe()
}
```

**启动输出**：

```
=== HTTP Server with Routing ===
Server starting on :8080
Available endpoints:
  GET  /api/users     - List all users
  GET  /api/users/:id - Get user by ID
  POST /api/users     - Create new user
  GET  /api/health    - Health check
  GET  /static/       - Static files
```

**要点**：
- `mux.HandleFunc(pattern, handlerFunc)` — 注册路由
- **`/api/users` 精确匹配**；**`/api/users/` 带尾斜杠是前缀匹配**（匹配 `/api/users/1`、`/api/users/2` 等）
- Go 1.22+ 的 ServeMux 还支持 `GET /api/users` 方法限定和 `{id}` 路径参数
- `http.Server` 显式配置超时，防止慢速连接攻击（Slowloris）

---

### 6. RESTful handler — 方法分发

```go
func usersHandler(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        // GET /api/users → 返回所有用户
        writeJSON(w, http.StatusOK, users)

    case http.MethodPost:
        // POST /api/users → 创建用户
        var newUser User
        if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
            writeError(w, http.StatusBadRequest, "Invalid JSON body")
            return
        }
        newUser.ID = len(users) + 1
        users = append(users, newUser)
        writeJSON(w, http.StatusCreated, newUser)

    default:
        writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
    }
}
```

**测试结果**：

```bash
$ curl http://localhost:8080/api/users
[{"id":1,"name":"Alice","email":"alice@example.com"},
 {"id":2,"name":"Bob","email":"bob@example.com"},
 {"id":3,"name":"Charlie","email":"charlie@example.com"}]

$ curl -X POST -H "Content-Type: application/json" \
    -d '{"name":"Dave","email":"dave@example.com"}' \
    http://localhost:8080/api/users
{"id":4,"name":"Dave","email":"dave@example.com"}

$ curl -X PUT http://localhost:8080/api/users
{"error":"Method not allowed"}
```

**要点**：
- **一个路径、多个方法**在同一 handler 中用 `switch r.Method` 分发
- `json.NewDecoder(r.Body).Decode(&v)` — 流式解码请求体（无需先 `io.ReadAll`）
- 状态码：`200 OK`（查询）、`201 Created`（创建）、`400 Bad Request`（请求错误）、`405 Method Not Allowed`

---

### 7. 路径参数提取

```go
func userHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
        return
    }

    // /api/users/1 → 提取 "1"
    path := strings.TrimPrefix(r.URL.Path, "/api/users/")
    id, err := strconv.Atoi(path)           // 字符串 → int
    if err != nil {
        writeError(w, http.StatusBadRequest, "Invalid user ID")
        return
    }

    // 查找用户
    for _, user := range users {
        if user.ID == id {
            writeJSON(w, http.StatusOK, user)
            return
        }
    }
    writeError(w, http.StatusNotFound, "User not found")   // 404
}
```

**测试结果**：

```bash
$ curl http://localhost:8080/api/users/1
{"id":1,"name":"Alice","email":"alice@example.com"}

$ curl http://localhost:8080/api/users/99
{"error":"User not found"}
```

**要点**：
- 传统方式用 `strings.TrimPrefix` 手动提取路径段
- Go 1.22+ 可用 `mux.HandleFunc("GET /api/users/{id}", handler)` + `r.PathValue("id")`，更简洁
- 错误状态码分层：格式错误 → 400，资源不存在 → 404

---

### 8. JSON 响应辅助函数

```go
// 统一 JSON 响应
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)                       // 先写状态码
    json.NewEncoder(w).Encode(data)            // 再写 body
}

// 统一错误响应
func writeError(w http.ResponseWriter, status int, message string) {
    errorResponse := map[string]string{"error": message}
    writeJSON(w, status, errorResponse)
}
```

**要点**：
- **顺序关键**：必须先 `WriteHeader(status)` 再写 body；一旦写了 body，状态码自动变为 200
- `json.NewEncoder(w)` 直接编码到 ResponseWriter，无需中间 `[]byte`
- 统一的错误格式 `{"error": "..."}` 便于前端处理

---

### 9. 健康检查接口

```go
func healthHandler(w http.ResponseWriter, r *http.Request) {
    health := map[string]interface{}{
        "status":    "healthy",
        "timestamp": time.Now().Unix(),
        "uptime":    time.Since(startTime).Seconds(),
    }
    writeJSON(w, http.StatusOK, health)
}
```

**测试结果**：

```bash
$ curl http://localhost:8080/api/health
{"status":"healthy","timestamp":1788248318,"uptime":16.3860655}
```

**要点**：
- 健康检查是微服务标配，供 Kubernetes/Docker 探活
- `time.Since(startTime)` 计算服务运行时长

---

## 三、中间件 — http_middleware.go

### 10. 中间件模式 — 核心签名

```go
// 中间件 = 接收 handler，返回包装后的 handler
func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        fmt.Printf("[%s] %s %s", time.Now().Format("15:04:05"), r.Method, r.URL.Path)

        next.ServeHTTP(w, r)                  // 调用下一个 handler

        fmt.Printf(" - %v\n", time.Since(start))  // 后置逻辑
    })
}
```

**服务器日志输出**：

```
[15:40:12] GET / - 14.2901ms
[15:40:13] GET /api/ - 0s
[15:40:13] GET /protected - 0s
```

**要点**：
- **中间件三要素**：前置逻辑 → `next.ServeHTTP(w, r)` → 后置逻辑
- `http.HandlerFunc(func...)` 将普通函数转为 `http.Handler`
- 中间件可在 `next.ServeHTTP` 前**拦截请求**（如认证失败直接返回，不调用 next）

---

### 11. 认证中间件 — Bearer Token

```go
func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            http.Error(w, "Authorization header required", http.StatusUnauthorized)
            return                                  // ⚠️ 不调用 next，请求被拦截
        }

        if !strings.HasPrefix(authHeader, "Bearer ") {
            http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
            return
        }

        token := strings.TrimPrefix(authHeader, "Bearer ")
        if token != "valid-token" {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }

        next.ServeHTTP(w, r)                        // 认证通过，放行
    })
}
```

**测试结果**：

```bash
$ curl http://localhost:8080/protected
Authorization header required                        # 401

$ curl -H "Authorization: Bearer wrong" http://localhost:8080/protected
Invalid token                                       # 401

$ curl -H "Authorization: Bearer valid-token" http://localhost:8080/protected
This is a protected resource!                        # 200 ✅
```

**要点**：
- `http.Error(w, msg, code)` 快捷发送错误文本响应
- **拦截模式**：校验失败直接 `return`，不调用 `next.ServeHTTP`
- 实际项目 token 应校验 JWT 签名或查数据库，这里演示流程

---

### 12. CORS 中间件 — 预检请求

```go
func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // 设置 CORS 响应头
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

        // 预检请求直接返回 200，不进入业务 handler
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }

        next.ServeHTTP(w, r)
    })
}
```

**测试结果**（OPTIONS 预检）：

```
HTTP/1.1 200 OK
Access-Control-Allow-Origin: *
Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS
Access-Control-Allow-Headers: Content-Type, Authorization
```

**要点**：
- 浏览器跨域请求复杂方法（POST/PUT/DELETE 或带自定义头）会先发 **OPTIONS 预检**
- 预检必须返回 CORS 允许头，否则浏览器拦截真实请求
- `OPTIONS` 请求不进入业务逻辑，直接 `WriteHeader(200)` 返回

---

### 13. 中间件链式组合

```go
// 反序遍历包装：最先传入的最后执行
func chainMiddleware(handler http.Handler, middleware ...func(http.Handler) http.Handler) http.Handler {
    for i := len(middleware) - 1; i >= 0; i-- {
        handler = middleware[i](handler)
    }
    return handler
}

// 使用：
router := createRouter()

// 公开路由：CORS → Logging → handler
publicHandler := chainMiddleware(router,
    corsMiddleware,
    loggingMiddleware,
)

// 受保护路由：CORS → Logging → Auth → handler
protectedHandler := chainMiddleware(protectedMux,
    corsMiddleware,
    loggingMiddleware,
    authMiddleware,
)

// 主路由：按路径前缀分发到不同中间件链
mainHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    if strings.HasPrefix(r.URL.Path, "/protected") {
        protectedHandler.ServeHTTP(w, r)
        return
    }
    publicHandler.ServeHTTP(w, r)
})

server := &http.Server{
    Addr:           ":8080",
    Handler:        mainHandler,
    ReadTimeout:    10 * time.Second,
    WriteTimeout:   10 * time.Second,
    MaxHeaderBytes: 1 << 20,          // 1 MB，防止超大头攻击
}
log.Fatal(server.ListenAndServe())
```

**要点**：
- **包装顺序**：`chain(h, A, B, C)` 的执行顺序是 `A → B → C → handler`
- 反序遍历是因为每次 `middleware[i](handler)` 都把 handler 包一层，最先包的在最外层
- **不同路由组可用不同中间件链**——`/protected` 多了 authMiddleware
- `log.Fatal(server.ListenAndServe())` — 服务器异常退出时终止程序

---

## 关键对比

### 客户端 API 对比

| 方式 | 适用场景 | 灵活性 |
|------|---------|--------|
| `http.Get(url)` | 简单 GET | 低（无法设 Header/超时） |
| `http.Post(url, ct, body)` | 简单 POST | 低 |
| `client.Do(req)` | 生产环境 | 高（完全可控） |

### 服务器 Handler 注册方式

| 方式 | 签名 | 用途 |
|------|------|------|
| `mux.HandleFunc(pattern, fn)` | `func(w, r)` | 注册普通函数 |
| `mux.Handle(pattern, handler)` | `http.Handler` | 注册接口实现（如中间件包装后的） |

### 中间件执行顺序

```
chainMiddleware(handler, cors, logging, auth)

请求 → cors → logging → auth → handler → auth → logging → cors → 响应
        ↓       ↓        ↓                    (洋葱模型)
      设置头   记录开始  校验token
```

### 常用 HTTP 状态码

| 状态码 | 常量 | 场景 |
|-------|------|------|
| 200 | `http.StatusOK` | 查询成功 |
| 201 | `http.StatusCreated` | 资源创建成功 |
| 400 | `http.StatusBadRequest` | 请求格式错误 |
| 401 | `http.StatusUnauthorized` | 未认证 |
| 404 | `http.StatusNotFound` | 资源不存在 |
| 405 | `http.StatusMethodNotAllowed` | 方法不支持 |
| 500 | `http.StatusInternalServerError` | 服务器内部错误 |

---

## 完整可运行代码

### http_client.go

```go
// http_client.go - SOLUTION
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Post struct {
	UserID int    `json:"userId"`
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func main() {
	fmt.Println("=== Basic GET Request ===")

	resp, err := http.Get("https://jsonplaceholder.typicode.com/posts/1")
	if err != nil {
		fmt.Printf("GET error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Status: %s\n", resp.Status)

	var post Post
	json.Unmarshal(body, &post)
	fmt.Printf("Post: %+v\n", post)

	fmt.Println("\n=== POST Request with JSON ===")

	newPost := Post{UserID: 1, Title: "My New Post", Body: "This is the content of my new post."}
	jsonData, _ := json.Marshal(newPost)

	resp, err = http.Post("https://jsonplaceholder.typicode.com/posts",
		"application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("POST error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ = io.ReadAll(resp.Body)
	fmt.Printf("POST Status: %s\n", resp.Status)
	fmt.Printf("POST Response: %s\n", body)

	fmt.Println("\n=== Custom HTTP Client ===")

	client := &http.Client{Timeout: 10 * time.Second}

	req, _ := http.NewRequest("GET", "https://jsonplaceholder.typicode.com/posts", nil)
	req.Header.Set("User-Agent", "GoForGo-Client/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err = client.Do(req)
	if err != nil {
		fmt.Printf("Custom client error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("Custom client status: %s\n", resp.Status)
	fmt.Println("Response headers:")
	for name, values := range resp.Header {
		for _, value := range values {
			fmt.Printf("  %s: %s\n", name, value)
		}
	}

	fmt.Println("\n=== Multiple Requests ===")

	urls := []string{
		"https://jsonplaceholder.typicode.com/posts/1",
		"https://jsonplaceholder.typicode.com/posts/2",
		"https://jsonplaceholder.typicode.com/posts/3",
	}

	results := make(chan string, len(urls))
	errors := make(chan error, len(urls))

	for i, url := range urls {
		go func(id int, url string) {
			resp, err := http.Get(url)
			if err != nil {
				errors <- fmt.Errorf("request %d failed: %v", id+1, err)
				return
			}
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				errors <- fmt.Errorf("read %d failed: %v", id+1, err)
				return
			}

			var post Post
			if err := json.Unmarshal(body, &post); err != nil {
				errors <- fmt.Errorf("decode %d failed: %v", id+1, err)
				return
			}
			results <- fmt.Sprintf("Post %d: %s", post.ID, post.Title)
		}(i, url)
	}

	for i := 0; i < len(urls); i++ {
		select {
		case result := <-results:
			fmt.Printf("Success: %s\n", result)
		case err := <-errors:
			fmt.Printf("Error: %v\n", err)
		case <-time.After(5 * time.Second):
			fmt.Println("Timeout waiting for response")
		}
	}
}
```

### http_server.go

```go
// http_server.go - SOLUTION
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var users = []User{
	{ID: 1, Name: "Alice", Email: "alice@example.com"},
	{ID: 2, Name: "Bob", Email: "bob@example.com"},
	{ID: 3, Name: "Charlie", Email: "charlie@example.com"},
}

var startTime = time.Now()

func main() {
	fmt.Println("=== HTTP Server with Routing ===")

	mux := http.NewServeMux()

	mux.Handle("/", loggingMiddleware(http.HandlerFunc(rootHandler)))
	mux.HandleFunc("/api/users", usersHandler)
	mux.HandleFunc("/api/users/", userHandler)
	mux.HandleFunc("/api/health", healthHandler)

	fileServer := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	fmt.Println("Server starting on :8080")

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	err := server.ListenAndServe()
	if err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("Started %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		log.Printf("Completed %s %s in %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"message": "Welcome to the Go HTTP Server API",
		"version": "1.0.0",
	}
	writeJSON(w, http.StatusOK, response)
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, users)
	case http.MethodPost:
		var newUser User
		if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON body")
			return
		}
		newUser.ID = len(users) + 1
		users = append(users, newUser)
		writeJSON(w, http.StatusCreated, newUser)
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func userHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.Atoi(path)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	for _, user := range users {
		if user.ID == id {
			writeJSON(w, http.StatusOK, user)
			return
		}
	}
	writeError(w, http.StatusNotFound, "User not found")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"uptime":    time.Since(startTime).Seconds(),
	}
	writeJSON(w, http.StatusOK, health)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	errorResponse := map[string]string{"error": message}
	writeJSON(w, status, errorResponse)
}
```

### http_middleware.go

```go
// http_middleware.go - SOLUTION
package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		fmt.Printf("[%s] %s %s", time.Now().Format("15:04:05"), r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		fmt.Printf(" - %v\n", time.Since(start))
	})
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
			return
		}
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token != "valid-token" {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the home page!\n")
}

func protectedHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "This is a protected resource!\n")
}

func apiHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message": "API endpoint", "method": "%s"}`, r.Method)
}

func createRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/api/", apiHandler)
	mux.HandleFunc("/protected", protectedHandler)
	return mux
}

func chainMiddleware(handler http.Handler, middleware ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middleware) - 1; i >= 0; i-- {
		handler = middleware[i](handler)
	}
	return handler
}

func main() {
	fmt.Println("Setting up HTTP server with middleware...")

	router := createRouter()

	publicHandler := chainMiddleware(router,
		corsMiddleware,
		loggingMiddleware,
	)

	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/protected", protectedHandler)

	protectedHandler := chainMiddleware(protectedMux,
		corsMiddleware,
		loggingMiddleware,
		authMiddleware,
	)

	mainHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/protected") {
			protectedHandler.ServeHTTP(w, r)
			return
		}
		publicHandler.ServeHTTP(w, r)
	})

	fmt.Println("Server starting on :8080")

	server := &http.Server{
		Addr:           ":8080",
		Handler:        mainHandler,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	log.Fatal(server.ListenAndServe())
}
```

---

## 运行方式

### http_client.go（一次性运行，访问外网 API）

```bash
cd solutions/16_http
go run http_client.go
```

> 需要网络连接，访问 jsonplaceholder.typicode.com 测试 API。

### http_server.go（启动后用 curl 测试）

```bash
# 终端 1：启动服务器
cd solutions/16_http
go run http_server.go

# 终端 2：测试各端点
curl http://localhost:8080/                                    # 欢迎信息
curl http://localhost:8080/api/users                           # 用户列表
curl http://localhost:8080/api/users/1                         # 单个用户
curl http://localhost:8080/api/health                          # 健康检查
curl -X POST -H "Content-Type: application/json" \
     -d '{"name":"Dave","email":"dave@example.com"}' \
     http://localhost:8080/api/users                           # 创建用户
curl -X PUT http://localhost:8080/api/users                    # 405 Method not allowed
```

### http_middleware.go（启动后用 curl 测试认证）

```bash
# 终端 1：启动服务器
cd solutions/16_http
go run http_middleware.go

# 终端 2：测试中间件
curl http://localhost:8080/                                                    # 公开页面
curl http://localhost:8080/api/                                                # 公开 API
curl http://localhost:8080/protected                                           # 401 缺少认证头
curl -H "Authorization: Bearer wrong" http://localhost:8080/protected           # 401 token 错误
curl -H "Authorization: Bearer valid-token" http://localhost:8080/protected     # ✅ 受保护资源
curl -i -X OPTIONS http://localhost:8080/api/                                   # CORS 预检响应头
```

> **注意**：`http_server.go` 和 `http_middleware.go` 都监听 8080 端口，**不能同时运行**，测试完一个 Ctrl+C 停止后再运行另一个。

---

## 核心要点回顾

1. **`defer resp.Body.Close()` 必须写**——客户端每次请求后关闭 body，否则 TCP 连接泄漏。
2. **`http.DefaultClient` 无超时**，生产环境必须 `&http.Client{Timeout: 10 * time.Second}`。
3. **`http.NewRequest` + `client.Do`** 是最灵活的方式，可定制 Method/Header/Body。
4. **并发请求**用 goroutine + 带缓冲 channel，`select` 处理成功/失败/超时三种分支。
5. **`/path` 精确匹配，`/path/` 带尾斜杠是前缀匹配**——ServeMux 的路由规则。
6. **`switch r.Method`** 在单个 handler 内实现 RESTful 方法分发。
7. **`json.NewDecoder(r.Body).Decode(&v)`** 流式解码请求体，无需先读入内存。
8. **先 `WriteHeader` 再写 body**——一旦写 body，状态码固定为 200。
9. **中间件签名 `func(http.Handler) http.Handler`**，前置逻辑 → next → 后置逻辑（洋葱模型）。
10. **拦截请求**：校验失败直接 `http.Error` + `return`，不调用 `next.ServeHTTP`。
11. **CORS 预检 OPTIONS** 必须返回允许头，否则浏览器拦截真实请求。
12. **`chainMiddleware(h, A, B, C)`** 执行顺序为 A→B→C→handler，反序包装是关键。
13. **不同路由组可挂不同中间件链**——`/protected` 比 `/` 多一层 auth。
14. **`http.Server` 显式配置超时**（Read/Write/Idle），防御慢速连接攻击。
