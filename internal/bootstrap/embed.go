package bootstrap

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
	adminweb "admin-system/web/admin"
)

func RegisterStatic(r *gin.Engine) error {
	subFS, err := fs.Sub(adminweb.Dist, "dist")
	if err != nil {
		return err
	}

	indexHTML, err := fs.ReadFile(subFS, "index.html")
	if err != nil {
		return err
	}

	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api") {
			response.Fail(c, apperrors.ErrNotFound)
			return
		}

		name := strings.TrimPrefix(path, "/")
		if name != "" && name != "index.html" {
			if file, openErr := subFS.Open(name); openErr == nil {
				stat, statErr := file.Stat()
				_ = file.Close()
				if statErr == nil && !stat.IsDir() {
					if strings.HasPrefix(path, "/assets/") {
						c.Header("Cache-Control", "public, max-age=31536000, immutable")
					}
					c.FileFromFS(name, http.FS(subFS))
					return
				}
			}
		}

		// Serve index.html bytes directly. Gin's FileFromFS("index.html")
		// rewrites the request path and triggers a 301 to "./".
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})
	return nil
}
