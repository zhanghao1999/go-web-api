# Go 简单 Web API · 入门小项目

第一个里程碑：用 Go 只用标准库写一个能跑起来的 Web API。

## 运行

```bash
cd go-web-api
go run .
```

看到 `listening on http://localhost:8080` 就跑起来了。

## 试一试

```bash
# 健康检查
curl http://localhost:8080/health

# 打招呼
curl "http://localhost:8080/hello?name=ZhangHao"

# 列出待办
curl http://localhost:8080/todos

# 新建待办
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "学会 Go 的 struct 和 JSON"}'

# 查某一条，id 换成你自己的
curl http://localhost:8080/todos/1
```

## 这个项目练到了什么

- `go mod`：项目怎么组织、怎么声明模块
- `struct` + `json` 标签：Go 数据怎么变成 JSON
- `http.ServeMux`：路由怎么写，`GET /todos/{id}` 怎么取路径参数
- 请求体解析和错误处理：JSON 不对、标题为空时返回 400
- `sync.Mutex`：并发请求下保护内存里的数据
- 只用标准库：先不用学 Gin / Echo，把基础打牢

## 下一步可以加什么

1. 给待办加 `PUT /todos/{id}` 改状态、`DELETE /todos/{id}` 删除
2. 加一个简单的日志中间件，记录每个请求的方法和耗时
3. 把内存换成 SQLite 或 JSON 文件保存，重启后数据还在
4. 再往后可以试试把这个 API 接到你感兴趣的 UI 自动化里
