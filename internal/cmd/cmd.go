package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"GoFrame/internal/controller/goods"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()
			s.SetServerRoot("resource/public")
			// 本地 Swagger UI（可交互调试），文档数据来自 /api.json
			s.BindHandler("/swagger", func(r *ghttp.Request) {
				r.Response.Write(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8"/>
<title>Swagger UI</title>
<link rel="stylesheet" href="/swagger-ui/swagger-ui.css"/>
</head>
<body>
<div id="swagger-ui"></div>
<script src="/swagger-ui/swagger-ui-bundle.js"></script>
<script src="/swagger-ui/swagger-ui-standalone-preset.js"></script>
<script>
window.onload = function() {
  SwaggerUIBundle({
    url: "/api.json",
    dom_id: "#swagger-ui",
    presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
    layout: "StandaloneLayout"
  });
};
</script>
</body>
</html>`)
			})
			// 本地 Redoc 文档页，不依赖外网 CDN
			s.BindHandler("/docs", func(r *ghttp.Request) {
				r.Response.Write(`<!DOCTYPE html>
<html>
<head><title>API Reference</title><meta charset="utf-8"/></head>
<body>
<redoc spec-url="/api.json"></redoc>
<script src="/redoc/redoc.standalone.js"></script>
</body>
</html>`)
			})
			// 业务路由在此分组下注册
			s.Group("/api/v1", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(
					goods.NewV1(),
				)
			})
			s.Run()
			return nil
		},
	}
)
