package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

const maxUploadSize = 10 * 1024 * 1024

type objectStore interface {
	PutObject(context.Context, *s3.PutObjectInput, ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	GetObject(context.Context, *s3.GetObjectInput, ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	ListObjectsV2(context.Context, *s3.ListObjectsV2Input, ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
	DeleteObject(context.Context, *s3.DeleteObjectInput, ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
}

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("Load .env: %v", err)
	}

	accountID := os.Getenv("R2_ACCOUNT_ID")
	accessKey := os.Getenv("R2_ACCESS_KEY_ID")
	secretKey := os.Getenv("R2_SECRET_ACCESS_KEY")
	bucket := os.Getenv("R2_BUCKET")
	publicBase := strings.TrimRight(os.Getenv("R2_PUBLIC_BASE_URL"), "/")
	frontendOrigin := os.Getenv("FRONTEND_ORIGIN")
	if frontendOrigin == "" {
		frontendOrigin = "http://127.0.0.1:5500"
	}
	origin, err := url.Parse(frontendOrigin)
	if err != nil || (origin.Scheme != "http" && origin.Scheme != "https") ||
		origin.Host == "" || origin.User != nil || origin.Path != "" ||
		origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" {
		log.Fatal("FRONTEND_ORIGIN must be an HTTP(S) origin without a path, query, or fragment")
	}
	listenAddr := os.Getenv("LISTEN_ADDR")
	if listenAddr == "" {
		listenAddr = "127.0.0.1:8081"
	}

	if !regexp.MustCompile(`^[a-fA-F0-9]{32}$`).MatchString(accountID) ||
		accessKey == "" || secretKey == "" || bucket == "" {
		log.Fatal("Set R2_ACCOUNT_ID, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY, and R2_BUCKET")
	}
	if publicBase != "" {
		u, err := url.Parse(publicBase)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
			log.Fatal("R2_PUBLIC_BASE_URL must be an HTTPS URL without a query or fragment")
		}
	}

	cfg := aws.Config{
		Region:      "auto",
		Credentials: aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
	}
	client := s3.NewFromConfig(cfg, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountID))
	})

	app := newApp(client, bucket, publicBase, frontendOrigin)
	log.Fatal(app.Listen(listenAddr))
}

func newApp(store objectStore, bucket, publicBase, frontendOrigin string) *fiber.App {
	app := fiber.New(fiber.Config{BodyLimit: maxUploadSize + 1024*1024})
	app.Use(cors.New(cors.Config{
		AllowOrigins:  frontendOrigin,
		AllowMethods:  "GET,POST,OPTIONS",
		ExposeHeaders: "X-Object-Content-Type",
	}))
	registerRoutes(app, store, bucket, publicBase)
	return app
}
