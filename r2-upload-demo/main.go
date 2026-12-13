package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

const maxUploadSize = 10 * 1024 * 1024

type objectStore interface {
	PutObject(context.Context, *s3.PutObjectInput, ...func(*s3.Options)) (*s3.PutObjectOutput, error)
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

	app := newApp(client, bucket, publicBase)
	log.Fatal(app.Listen("127.0.0.1:8080"))
}

func newApp(store objectStore, bucket, publicBase string) *fiber.App {
	app := fiber.New(fiber.Config{BodyLimit: maxUploadSize + 1024*1024})
	app.Post("/upload", func(c *fiber.Ctx) error {
		file, err := c.FormFile("file")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Provide a file in the multipart field 'file'"})
		}
		if file.Size == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "File must not be empty"})
		}
		if file.Size > maxUploadSize {
			return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{"error": "File exceeds the 10 MiB limit"})
		}

		body, err := file.Open()
		if err != nil {
			log.Printf("open upload: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not read the file"})
		}
		defer body.Close()

		header := make([]byte, 512)
		n, err := io.ReadFull(body, header)
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			log.Printf("read upload: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not read the file"})
		}
		if _, err := body.Seek(0, io.SeekStart); err != nil {
			log.Printf("rewind upload: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not read the file"})
		}

		id := make([]byte, 16)
		if _, err := rand.Read(id); err != nil {
			log.Printf("generate object key: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not prepare the upload"})
		}
		key := "uploads/" + hex.EncodeToString(id)
		_, err = store.PutObject(c.UserContext(), &s3.PutObjectInput{
			Bucket:      aws.String(bucket),
			Key:         aws.String(key),
			Body:        body,
			ContentType: aws.String(http.DetectContentType(header[:n])),
		})
		if err != nil {
			log.Printf("R2 upload failed: %v", err)
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "R2 upload failed"})
		}

		result := fiber.Map{"key": key}
		if publicBase != "" {
			result["url"] = publicBase + "/" + key
		}
		return c.Status(fiber.StatusCreated).JSON(result)
	})
	return app
}
