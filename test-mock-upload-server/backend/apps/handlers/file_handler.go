package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"example.com/r2-upload-backend/apps/repositories"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"github.com/gofiber/fiber/v2"
)

const MaxUploadSize = 1024 * 1024 * 1024
const MaxProxyUploadSize = 10 * 1024 * 1024

var uploadIDPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)

type FileHandler struct {
	store      repositories.ObjectStore
	presigner  repositories.ObjectPresigner
	bucket     string
	publicBase string
}

func NewFileHandler(store repositories.ObjectStore, bucket, publicBase string, presigner repositories.ObjectPresigner) FileHandler {
	return FileHandler{store: store, bucket: bucket, publicBase: publicBase, presigner: presigner}
}

func (h FileHandler) UploadURL(c *fiber.Ctx) error {
	var request struct {
		Folder string `json:"folder"`
		Size   int64  `json:"size"`
		Header string `json:"header"`
	}
	if !c.Is("json") || c.BodyParser(&request) != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Provide upload details as JSON"})
	}
	if request.Folder == "" {
		request.Folder = "uploads"
	} else if request.Folder != "upload" && request.Folder != "test" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Folder must be 'upload' or 'test'"})
	}
	if request.Size <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "File must not be empty"})
	}
	if request.Size > MaxUploadSize {
		return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{"error": "File exceeds the 1 GiB limit"})
	}
	header, err := base64.StdEncoding.DecodeString(request.Header)
	if err != nil || len(header) != int(min(request.Size, 512)) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Provide the first 512 bytes of the file"})
	}
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		log.Printf("generate object key: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not prepare the upload"})
	}
	key := request.Folder + "/" + hex.EncodeToString(id)
	contentType := http.DetectContentType(header)
	signed, err := h.presigner.PresignPutObject(c.UserContext(), &s3.PutObjectInput{
		Bucket: aws.String(h.bucket), Key: aws.String(key), ContentType: aws.String(contentType),
		ContentLength: aws.Int64(request.Size),
	}, func(options *s3.PresignOptions) { options.Expires = 5 * time.Minute })
	if err != nil {
		log.Printf("sign R2 upload: %v", err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Could not prepare the upload"})
	}
	previewPath := "/files/" + key
	if request.Folder == "uploads" {
		previewPath = "/files/" + hex.EncodeToString(id)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(fiber.Map{"uploadUrl": signed.URL, "key": key, "contentType": contentType, "downloadUrl": previewPath})
}

func (h FileHandler) ReadURL(c *fiber.Ctx) error {
	var request struct {
		Key string `json:"key"`
	}
	if !c.Is("json") || c.BodyParser(&request) != nil || request.Key == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Provide a JSON object with a file key"})
	}
	signed, err := h.presigner.PresignGetObject(c.UserContext(), &s3.GetObjectInput{
		Bucket: aws.String(h.bucket), Key: aws.String(request.Key),
	}, func(options *s3.PresignOptions) { options.Expires = 5 * time.Minute })
	if err != nil {
		log.Printf("sign R2 read: %v", err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "Could not prepare the download"})
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(fiber.Map{"url": signed.URL})
}

func validFolder(folder string) bool {
	return folder == "uploads" || folder == "upload" || folder == "test"
}

func (h FileHandler) Upload(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Provide a file in the multipart field 'file'",
		})
	}
	if file.Size == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "File must not be empty",
		})
	}
	if file.Size > MaxProxyUploadSize {
		return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
			"error": "File exceeds the 10 MiB limit",
		})
	}
	folder := c.FormValue("folder")
	if folder == "" {
		folder = "uploads"
	} else if folder != "upload" && folder != "test" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Folder must be 'upload' or 'test'"})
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
	key := folder + "/" + hex.EncodeToString(id)
	contentType := http.DetectContentType(header[:n])
	_, err = h.store.PutObject(c.UserContext(), &s3.PutObjectInput{
		Bucket:      aws.String(h.bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		log.Printf("R2 upload failed: %v", err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "R2 upload failed"})
	}

	previewPath := "/files/" + key
	if folder == "uploads" {
		previewPath = "/files/" + hex.EncodeToString(id)
	}
	result := fiber.Map{"key": key, "contentType": contentType, "downloadUrl": previewPath}
	if h.publicBase != "" {
		result["url"] = h.publicBase + "/" + key
	}
	return c.Status(fiber.StatusCreated).JSON(result)
}

func (h FileHandler) sendObject(c *fiber.Ctx, key string) error {
	object, err := h.store.GetObject(c.UserContext(), &s3.GetObjectInput{
		Bucket: aws.String(h.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && (apiErr.ErrorCode() == "NoSuchKey" || apiErr.ErrorCode() == "NotFound") {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "File not found"})
		}
		log.Printf("R2 download failed: %v", err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "R2 download failed"})
	}
	c.Set(fiber.HeaderContentType, "application/octet-stream")
	c.Set(fiber.HeaderContentDisposition, "attachment")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set(fiber.HeaderCacheControl, "no-store")
	if object.ContentType != nil {
		c.Set("X-Object-Content-Type", aws.ToString(object.ContentType))
	}
	return c.SendStream(object.Body)
}

func (h FileHandler) Preview(c *fiber.Ctx) error {
	id := c.Params("id")
	folder := c.Params("folder")
	if folder == "" {
		folder = "uploads"
	}
	if !validFolder(folder) || !uploadIDPattern.MatchString(id) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "File not found"})
	}
	return h.sendObject(c, folder+"/"+id)
}

func (h FileHandler) Download(c *fiber.Ctx) error {
	var request struct {
		Key string `json:"key"`
	}
	if !c.Is("json") || c.BodyParser(&request) != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Provide a JSON object with a valid upload key"})
	}
	folder, id, ok := strings.Cut(request.Key, "/")
	if !ok || !validFolder(folder) || !uploadIDPattern.MatchString(id) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Provide a JSON object with a valid upload key"})
	}
	return h.sendObject(c, request.Key)
}

func (h FileHandler) PreviewObject(c *fiber.Ctx) error {
	var request struct {
		Key string `json:"key"`
	}
	if !c.Is("json") || c.BodyParser(&request) != nil || request.Key == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Provide a JSON object with a file key"})
	}
	return h.sendObject(c, request.Key)
}

func (h FileHandler) ListObjects(c *fiber.Ctx) error {
	input := &s3.ListObjectsV2Input{
		Bucket:    aws.String(h.bucket),
		Prefix:    aws.String(c.Query("prefix")),
		Delimiter: aws.String("/"),
		MaxKeys:   aws.Int32(200),
	}
	if token := c.Query("continuationToken"); token != "" {
		input.ContinuationToken = aws.String(token)
	}
	output, err := h.store.ListObjectsV2(c.UserContext(), input)
	if err != nil {
		log.Printf("R2 list failed: %v", err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "R2 list failed"})
	}
	if aws.ToBool(output.IsTruncated) && aws.ToString(output.NextContinuationToken) == "" {
		log.Print("R2 list returned a truncated page without a continuation token")
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "R2 list returned an incomplete page"})
	}
	folders := make([]string, 0, len(output.CommonPrefixes))
	for _, folder := range output.CommonPrefixes {
		folders = append(folders, aws.ToString(folder.Prefix))
	}
	fileKeys := make([]string, 0, len(output.Contents))
	for _, file := range output.Contents {
		fileKeys = append(fileKeys, aws.ToString(file.Key))
	}
	return c.JSON(fiber.Map{
		"folders":           folders,
		"files":             fileKeys,
		"continuationToken": aws.ToString(output.NextContinuationToken),
	})
}

func (h FileHandler) DeleteObject(c *fiber.Ctx) error {
	var request struct {
		Key string `json:"key"`
	}
	if !c.Is("json") || c.BodyParser(&request) != nil || request.Key == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Provide a JSON object with a file key"})
	}
	_, err := h.store.DeleteObject(c.UserContext(), &s3.DeleteObjectInput{
		Bucket: aws.String(h.bucket),
		Key:    aws.String(request.Key),
	})
	if err != nil {
		log.Printf("R2 delete failed: %v", err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "R2 delete failed"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
