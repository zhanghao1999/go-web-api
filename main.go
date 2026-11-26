package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// Todo 是这个小 API 的核心数据结构。
// json 标签决定了它在 JSON 里叫什么名字。
type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// 用内存保存数据，入门阶段先不用数据库。
// sync.Mutex 保证并发请求不会同时改坏数据。
var (
	todos  = []Todo{{ID: 1, Title: "跑通第一个 Go Web API", Done: false}}
	nextID = 2
	mu     sync.Mutex
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// 编码失败就记日志，入门项目里先这样处理就够了。
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode json failed: %v", err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Gopher"
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Hello, " + name})
}

func listTodosHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	writeJSON(w, http.StatusOK, todos)
}

func createTodoHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title string `json:"title"`
	}
	// 读请求体 JSON，格式不对就返回 400。
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
		return
	}

	mu.Lock()
	defer mu.Unlock()
	todo := Todo{ID: nextID, Title: input.Title, Done: false}
	nextID++
	todos = append(todos, todo)
	writeJSON(w, http.StatusCreated, todo)
}

func getTodoHandler(w http.ResponseWriter, r *http.Request) {
	// Go 1.22 的 ServeMux 可以用 {id} 取路径参数。
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	mu.Lock()
	defer mu.Unlock()
	for _, todo := range todos {
		if todo.ID == id {
			writeJSON(w, http.StatusOK, todo)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "todo not found"})
}

func main() {
	// 只用标准库 net/http，不用先学第三方框架。
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /hello", helloHandler)
	mux.HandleFunc("GET /todos", listTodosHandler)
	mux.HandleFunc("POST /todos", createTodoHandler)
	mux.HandleFunc("GET /todos/{id}", getTodoHandler)

	log.Println("listening on http://localhost:8080")
	// 监听失败（比如端口被占）会直接退出并打印原因。
	log.Fatal(http.ListenAndServe(":8080", mux))
}
