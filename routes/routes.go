package routes

import (
	"github.com/gofiber/fiber/v2"

	"go-rest-api-fiber/handlers"
	"go-rest-api-fiber/middleware"

	"gorm.io/gorm"
)

// SetupRoutes mendaftarkan seluruh endpoint langsung ke *fiber.App yang
// dibuat di main.go (beda dari framework lain yang biasanya return Handler/Engine
// baru, di Fiber lazim menerima app yang sudah ada lalu didaftarkan di tempat).
func SetupRoutes(app *fiber.App, db *gorm.DB) {
	authHandler := handlers.NewAuthHandler(db)
	itemHandler := handlers.NewItemHandler(db)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api")

	// ==== Auth routes ====
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Get("/me", middleware.AuthMiddleware, authHandler.Me)

	// ==== Item routes (CRUD) ====
	items := api.Group("/items")
	// Read: publik, siapa saja boleh melihat daftar & detail item.
	items.Get("/", itemHandler.List)
	items.Get("/:id", itemHandler.Get)

	// Write: wajib login. Ownership check (owner/admin) dicek di handler.
	items.Post("/", middleware.AuthMiddleware, itemHandler.Create)
	items.Put("/:id", middleware.AuthMiddleware, itemHandler.Update)
	items.Delete("/:id", middleware.AuthMiddleware, itemHandler.Delete)
}
