package bootstrap

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"bajet/internal/platform/httperror"

	"github.com/gofiber/fiber/v3"
)

// spa serves built assets and falls back to index.html for client routes.
func (a *application) spa(c fiber.Ctx) error {
	if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead {
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Rute tidak ditemukan.")
	}
	if strings.HasPrefix(c.Path(), "/api/") {
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Rute tidak ditemukan.")
	}
	return c.SendFile(a.resolveStatic(c.Path()))
}

func (a *application) resolveStatic(requestPath string) string {
	index := filepath.Join(a.publicDir, "index.html")
	cleaned := path.Clean("/" + requestPath)
	candidate := filepath.Join(a.publicDir, filepath.FromSlash(strings.TrimPrefix(cleaned, "/")))
	info, err := os.Stat(candidate)
	if err != nil || info.IsDir() {
		return index
	}
	return candidate
}
