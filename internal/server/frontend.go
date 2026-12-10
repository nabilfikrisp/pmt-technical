package server

import (
	"bytes"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterFrontend(router *gin.Engine, dist fs.FS) {
	files := http.FileServerFS(dist)
	router.NoRoute(func(c *gin.Context) {
		request := c.Request
		urlPath := request.URL.Path
		if urlPath == "/api" || strings.HasPrefix(urlPath, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "API route not found"})
			return
		}
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			c.Status(http.StatusNotFound)
			return
		}

		name := strings.TrimPrefix(urlPath, "/")
		if info, err := fs.Stat(dist, name); err == nil && info.Mode().IsRegular() {
			files.ServeHTTP(c.Writer, request)
			return
		}
		if path.Ext(urlPath) != "" || urlPath == "/assets" || strings.HasPrefix(urlPath, "/assets/") {
			c.Status(http.StatusNotFound)
			return
		}

		index, err := fs.ReadFile(dist, "index.html")
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Header("Cache-Control", "no-cache")
		http.ServeContent(c.Writer, request, "index.html", time.Time{}, bytes.NewReader(index))
	})
}
