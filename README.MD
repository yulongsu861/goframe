# GoFrame 项目

基于 GoFrame v2 的单仓库项目模板。

## 环境要求

- Go 1.23+
- （可选）GoFrame CLI：`go install github.com/gogf/gf/cmd/gf/v2@latest`，并把 `$(go env GOPATH)/bin` 加入 PATH

## 启动项目

```bash
# 进入项目目录
cd /Users/suyulong/Documents/projects/workshop/GoFrame

# 方式一：直接运行（无需 CLI）
go run main.go

# 方式二：使用 GoFrame CLI（支持热重启）
gf run main.go
```

启动后访问：

```bash
curl http://127.0.0.1:8000/hello
# 输出：Hello World!
```

接口文档（本地静态资源，无需外网）：
- Swagger UI（可交互调试）：http://127.0.0.1:8000/swagger
- Redoc（只读文档）：http://127.0.0.1:8000/docs
- OpenAPI JSON：http://127.0.0.1:8000/api.json

## 配置文件

`manifest/config/config.yaml` 已被 `.gitignore` 忽略，不会提交到仓库。如需自定义端口、日志等配置，在本地新建该文件：

```yaml
server:
  address: ":8000"
```

不创建也能直接启动，GoFrame 会使用默认配置。

## 构建

```bash
go build ./...
```

更多用法见：https://goframe.org/quick
