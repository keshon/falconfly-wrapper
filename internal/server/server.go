package server

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/template/django"
)

func NewServer() *fiber.App {
	engine := django.New("./views", ".jinja")

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Static("/", "./public")
	app.Static("/", "./falconfly")
	app.Use(recover.New())

	registerRoutes(app)

	return app
}

func registerRoutes(app *fiber.App) {
	app.Get("/:alias?", func(c *fiber.Ctx) error {
		alias := c.Params("alias")
		if alias == "" {
			alias = "index.htm"
		}

		if alias != "" {
			if dot := strings.LastIndexByte(alias, '.'); dot != -1 {
				ext := strings.ToLower(alias[dot:])
				if ext != ".htm" && ext != ".html" {
					return fiber.ErrNotFound
				}
			}
		}

		if !strings.HasSuffix(alias, ".htm") && !strings.HasSuffix(alias, ".html") {
			alias += ".htm"
		}

		filePath := filepath.Join("falconfly", alias)
		content, err := os.ReadFile(filePath)
		if err != nil {
			return fiber.ErrNotFound
		}

		title, desc, keys := extractMeta(string(content))
		transformedContent := applyTransform(string(content), alias)

		return c.Render("page", fiber.Map{
			"Title":        title,
			"MetaDesc":     desc,
			"MetaKeywords": keys,
			"Content":      transformedContent,
		}, "layouts/main")
	})
}
