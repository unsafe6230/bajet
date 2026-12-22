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

// index serves the embedded SPA shell at the only HTML route: "/".
func (a *application) index(c fiber.Ctx) error {
	return serveEmbedded(c, "index.html")
}

// asset serves exact embedded build files and rejects everything else. Client
// routes live after "#/", so the server never needs an SPA path fallback.
func (a *application) asset(c fiber.Ctx) error {
	if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead {
		return notFoundRoute(c)
	}
	if strings.HasPrefix(c.Path(), "/api/") {
		return notFoundRoute(c)
	}
	cleaned := path.Clean("/" + c.Path())
	relative := strings.TrimPrefix(cleaned, "/")
	if relative == "" || relative == "." || !fs.ValidPath(relative) ||
		strings.HasPrefix(relative, ".") {
		return notFoundRoute(c)
	}
	return serveEmbedded(c, relative)
}

func serveEmbedded(c fiber.Ctx, name string) error {
	if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead {
		return notFoundRoute(c)
	}
	data, err := fs.ReadFile(web.FS(), name)
	if err != nil {
		return notFoundRoute(c)
	}
	c.Set(fiber.HeaderContentType, contentType(name, data))
	c.Set(fiber.HeaderCacheControl, cacheControl(name))
	if c.Method() == fiber.MethodHead {
		c.Set(fiber.HeaderContentLength, strconv.Itoa(len(data)))
		return c.Send(nil)
	}
	return c.Send(data)
}

func notFoundRoute(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusNotFound, "not_found", "Rute tidak ditemukan.")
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
