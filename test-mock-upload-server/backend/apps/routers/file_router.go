package routers

import (
	"example.com/r2-upload-backend/apps/handlers"
	"example.com/r2-upload-backend/apps/repositories"
	"example.com/r2-upload-backend/shared/health"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func NewApp(store repositories.ObjectStore, bucket, publicBase string, presigner repositories.ObjectPresigner) *fiber.App {
	return NewAppWithDatabase(store, bucket, publicBase, presigner, nil)
}

func NewAppWithDatabase(store repositories.ObjectStore, bucket, publicBase string, presigner repositories.ObjectPresigner, db health.Checker) *fiber.App {
	app := fiber.New(fiber.Config{BodyLimit: handlers.MaxProxyUploadSize + 1024*1024})
	app.Use(cors.New(cors.Config{
		AllowOrigins:  "*",
		AllowMethods:  "GET,POST,OPTIONS",
		ExposeHeaders: "X-Object-Content-Type",
	}))
	SetupRoutes(app, store, bucket, publicBase, presigner, db)
	return app
}

func SetupRoutes(app *fiber.App, store repositories.ObjectStore, bucket, publicBase string, presigner repositories.ObjectPresigner, db health.Checker) {
	handler := handlers.NewFileHandler(store, bucket, publicBase, presigner)

	health.RegisterRoutes(app,
		health.WithServiceName("r2-upload-backend"),
		health.WithR2(repositories.BucketPinger{Store: store, Bucket: bucket}),
		health.WithDatabase(db),
	)

	app.Post("/upload", handler.Upload)
	app.Post("/upload-url", handler.UploadURL)
	app.Post("/read-url", handler.ReadURL)
	app.Get("/files/:id", handler.Preview)
	app.Get("/files/:folder/:id", handler.Preview)
	app.Post("/download", handler.Download)
	app.Post("/preview", handler.PreviewObject)
	app.Get("/objects", handler.ListObjects)
	app.Post("/delete", handler.DeleteObject)
}
