package bootstrap

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"

	"bajet/internal/platform/httperror"
	"bajet/internal/web"

	"github.com/gofiber/fiber/v3"
)

const (
	cacheImmutable = "public, max-age=31536000, immutable"
	cacheNoStore   = "no-cache"
)

// spa serves embedded assets and falls back to index.html for client routes.
func (a *application) spa(c fiber.Ctx) error {
	if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead {
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Rute tidak ditemukan.")
	}
	if strings.HasPrefix(c.Path(), "/api/") {
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Rute tidak ditemukan.")
	}
	name, data, err := resolveStatic(c.Path())
	if err != nil {
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Rute tidak ditemukan.")
	}
	c.Set(fiber.HeaderContentType, contentType(name, data))
	c.Set(fiber.HeaderCacheControl, cacheControl(name))
	if c.Method() == fiber.MethodHead {
		c.Set(fiber.HeaderContentLength, strconv.Itoa(len(data)))
		return c.Send(nil)
	}
	return c.Send(data)
}

func resolveStatic(requestPath string) (string, []byte, error) {
	cleaned := path.Clean("/" + requestPath)
	relative := strings.TrimPrefix(cleaned, "/")
	if relative == "" || relative == "." {
		return readAsset("index.html")
	}
	if info, err := fs.Stat(web.FS(), relative); err == nil && !info.IsDir() {
		return readAsset(relative)
	}
	if strings.HasPrefix(relative, "assets/") || path.Ext(relative) != "" {
		return "", nil, fs.ErrNotExist
	}
	return readAsset("index.html")
}

func readAsset(name string) (string, []byte, error) {
	data, err := fs.ReadFile(web.FS(), name)
	return name, data, err
}

func contentType(name string, data []byte) string {
	if strings.HasSuffix(name, ".webmanifest") {
		return "application/manifest+json"
	}
	if value := mime.TypeByExtension(path.Ext(name)); value != "" {
		return value
	}
	return http.DetectContentType(data)
}

func cacheControl(name string) string {
	if strings.HasPrefix(name, "assets/") {
		return cacheImmutable
	}
	return cacheNoStore
}
