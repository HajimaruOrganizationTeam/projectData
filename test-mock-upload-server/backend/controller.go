package main

import "github.com/gofiber/fiber/v2"

func registerRoutes(app *fiber.App, store objectStore, bucket, publicBase string) {
	handlers := fileHandlers{store: store, bucket: bucket, publicBase: publicBase}
	app.Post("/upload", handlers.upload)
	app.Get("/files/:id", handlers.preview)
	app.Get("/files/:folder/:id", handlers.preview)
	app.Post("/download", handlers.download)
	app.Post("/preview", handlers.previewObject)
	app.Get("/objects", handlers.listObjects)
	app.Post("/delete", handlers.deleteObject)
}
