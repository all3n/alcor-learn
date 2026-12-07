// Package webui serves the compiled React SPA embedded into the binary.
//
// `./manager build` copies web/dist into ./dist before `go build`; in a plain
// `go build` without the frontend, a short notice page is served instead.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed all:dist
var embedded embed.FS

const notBuiltPage = `<!doctype html><meta charset="utf-8"><title>Alcor Learn</title>
<body style="font-family:system-ui;padding:48px;color:#333">
<h2>前端尚未构建</h2><p>运行 <code>./manager build</code> 将 web/dist 嵌入二进制，或在开发时使用 <code>./manager dev-web</code>（Vite 代理到本服务）。</p>`

// Handler returns a gin handler serving static files with SPA fallback.
// Requests under /api/ never fall back to index.html.
func Handler() gin.HandlerFunc {
	dist, _ := fs.Sub(embedded, "dist")
	index, err := fs.ReadFile(dist, "index.html")
	built := err == nil
	fileServer := http.FileServer(http.FS(dist))

	return func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "not_found", "message": "接口不存在"}})
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(http.StatusMethodNotAllowed)
			return
		}
		if !built {
			c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(notBuiltPage))
			return
		}
		name := strings.TrimPrefix(path.Clean(p), "/")
		if name != "" && name != "index.html" {
			if st, err := fs.Stat(dist, name); err == nil && !st.IsDir() {
				if strings.HasPrefix(name, "assets/") {
					// Vite emits content-hashed file names under assets/.
					c.Header("Cache-Control", "public, max-age=31536000, immutable")
				}
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}
		}
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	}
}
