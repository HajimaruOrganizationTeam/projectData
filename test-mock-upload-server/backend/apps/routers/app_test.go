package routers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/r2-upload-backend/apps/handlers"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

func uploadRequest(t *testing.T, data []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "sample.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestUpload(t *testing.T) {
	store := &mockStore{}
	app := NewApp(store, "demo-bucket", "https://example.r2.dev", nil)
	pdf := []byte("%PDF-1.7\nsample")
	request := uploadRequest(t, pdf)
	request.Header.Set("Origin", "http://127.0.0.1:5500")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", response.StatusCode)
	}
	if response.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("upload response lacks CORS header")
	}
	var result map[string]string
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if store.input == nil || aws.ToString(store.input.Bucket) != "demo-bucket" ||
		aws.ToString(store.input.ContentType) != "application/pdf" || !bytes.Equal(store.body, pdf) {
		t.Fatal("object upload did not preserve the file, bucket, or PDF content type")
	}
	key := aws.ToString(store.input.Key)
	if !strings.HasPrefix(key, "uploads/") || result["key"] != key ||
		result["url"] != "https://example.r2.dev/"+key ||
		result["downloadUrl"] != "/files/"+strings.TrimPrefix(key, "uploads/") ||
		result["contentType"] != "application/pdf" {
		t.Fatalf("unexpected key or URL: %v", result)
	}

	request = httptest.NewRequest(http.MethodGet, result["downloadUrl"], nil)
	request.Header.Set("Origin", "http://127.0.0.1:5500")
	download, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer download.Body.Close()
	got, err := io.ReadAll(download.Body)
	if err != nil {
		t.Fatal(err)
	}
	if download.StatusCode != http.StatusOK || !bytes.Equal(got, pdf) ||
		aws.ToString(store.getInput.Key) != key || aws.ToString(store.getInput.Bucket) != "demo-bucket" {
		t.Fatalf("download failed: status %d, body %q", download.StatusCode, got)
	}
	if download.Header.Get("Content-Type") != "application/octet-stream" ||
		download.Header.Get("Content-Disposition") != "attachment" ||
		download.Header.Get("X-Content-Type-Options") != "nosniff" ||
		download.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("download lacks safe content headers")
	}
}

func TestDownloadErrors(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		err    error
		status int
	}{
		{"invalid ID", "/files/not-an-id", nil, http.StatusNotFound},
		{"missing object", "/files/0123456789abcdef0123456789abcdef", &smithy.GenericAPIError{Code: "NoSuchKey"}, http.StatusNotFound},
		{"storage failure", "/files/0123456789abcdef0123456789abcdef", errors.New("storage unavailable"), http.StatusBadGateway},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &mockStore{getErr: tt.err}
			response, err := NewApp(store, "demo-bucket", "", nil).Test(httptest.NewRequest(http.MethodGet, tt.path, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
			}
			if tt.name == "invalid ID" && store.getInput != nil {
				t.Fatal("invalid ID reached the object store")
			}
		})
	}
}

func TestPostDownload(t *testing.T) {
	const key = "uploads/0123456789abcdef0123456789abcdef"
	store := &mockStore{body: []byte("saved file")}
	app := NewApp(store, "demo-bucket", "", nil)
	request := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(`{"key":"`+key+`"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://127.0.0.1:5500")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || string(got) != "saved file" ||
		store.getInput == nil || aws.ToString(store.getInput.Key) != key ||
		aws.ToString(store.getInput.Bucket) != "demo-bucket" {
		t.Fatalf("unexpected download: status %d, body %q, input %v", response.StatusCode, got, store.getInput)
	}
	if response.Header.Get("Content-Disposition") != "attachment" ||
		response.Header.Get("X-Content-Type-Options") != "nosniff" ||
		response.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("download response lacks required headers")
	}
}

func TestPostDownloadErrors(t *testing.T) {
	for _, tt := range []struct {
		name        string
		body        string
		contentType string
		storeErr    error
		status      int
	}{
		{"malformed JSON", `{`, "application/json", nil, http.StatusBadRequest},
		{"wrong content type", `{"key":"uploads/0123456789abcdef0123456789abcdef"}`, "text/plain", nil, http.StatusBadRequest},
		{"missing key", `{}`, "application/json", nil, http.StatusBadRequest},
		{"invalid key", `{"key":"other/0123456789abcdef0123456789abcdef"}`, "application/json", nil, http.StatusBadRequest},
		{"missing object", `{"key":"uploads/0123456789abcdef0123456789abcdef"}`, "application/json", &smithy.GenericAPIError{Code: "NoSuchKey"}, http.StatusNotFound},
		{"storage failure", `{"key":"uploads/0123456789abcdef0123456789abcdef"}`, "application/json", errors.New("storage unavailable"), http.StatusBadGateway},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := &mockStore{getErr: tt.storeErr}
			request := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(tt.body))
			request.Header.Set("Content-Type", tt.contentType)
			response, err := NewApp(store, "demo-bucket", "", nil).Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
			}
			if tt.status == http.StatusBadRequest && store.getInput != nil {
				t.Fatal("invalid request reached the object store")
			}
		})
	}
}

func TestUploadErrors(t *testing.T) {
	tests := []struct {
		name   string
		req    func(*testing.T) *http.Request
		err    error
		status int
	}{
		{"missing file", func(t *testing.T) *http.Request {
			return httptest.NewRequest(http.MethodPost, "/upload", nil)
		}, nil, http.StatusBadRequest},
		{"empty file", func(t *testing.T) *http.Request {
			return uploadRequest(t, nil)
		}, nil, http.StatusBadRequest},
		{"oversized file", func(t *testing.T) *http.Request {
			return uploadRequest(t, make([]byte, handlers.MaxProxyUploadSize+1))
		}, nil, http.StatusRequestEntityTooLarge},
		{"storage failure", func(t *testing.T) *http.Request {
			return uploadRequest(t, []byte("%PDF-1.7\nsample"))
		}, errors.New("storage unavailable"), http.StatusBadGateway},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &mockStore{err: tt.err}
			response, err := NewApp(store, "demo-bucket", "", nil).Test(tt.req(t), -1)
			if err != nil {
				t.Fatal(err)
			}

			defer response.Body.Close()
			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
			}
			if tt.err == nil && store.input != nil {
				t.Fatal("invalid request reached the object store")
			}
		})
	}
}

func TestCORS(t *testing.T) {
	app := NewApp(&mockStore{}, "demo-bucket", "", nil)
	for _, tt := range []struct {
		origin string
		want   string
	}{
		{"http://127.0.0.1:5500", "*"},
		{"http://example.com", "*"},
	} {
		t.Run(tt.origin, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, "/download", nil)
			req.Header.Set("Origin", tt.origin)
			req.Header.Set("Access-Control-Request-Method", "POST")
			req.Header.Set("Access-Control-Request-Headers", "content-type")
			response, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if got := response.Header.Get("Access-Control-Allow-Origin"); got != tt.want {
				t.Fatalf("allowed origin = %q, want %q", got, tt.want)
			}
			if tt.want != "" && !strings.Contains(strings.ToLower(response.Header.Get("Access-Control-Allow-Headers")), "content-type") {
				t.Fatal("preflight response does not allow Content-Type")
			}
		})
	}
}

func TestObjectListAndDelete(t *testing.T) {
	store := &mockStore{listOutput: &s3.ListObjectsV2Output{
		CommonPrefixes:        []types.CommonPrefix{{Prefix: aws.String("other/nested/")}},
		Contents:              []types.Object{{Key: aws.String("other/file.txt")}},
		IsTruncated:           aws.Bool(true),
		NextContinuationToken: aws.String("next"),
	}}
	app := NewApp(store, "demo-bucket", "", nil)
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/objects?prefix=other/&continuationToken=page", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result struct {
		Folders           []string `json:"folders"`
		Files             []string `json:"files"`
		ContinuationToken string   `json:"continuationToken"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || len(result.Folders) != 1 || result.Folders[0] != "other/nested/" ||
		len(result.Files) != 1 || result.Files[0] != "other/file.txt" || result.ContinuationToken != "next" ||
		store.listInput == nil || aws.ToString(store.listInput.Bucket) != "demo-bucket" ||
		aws.ToString(store.listInput.Prefix) != "other/" || aws.ToString(store.listInput.ContinuationToken) != "page" {
		t.Fatalf("unexpected list result: status %d, body %+v, input %+v", response.StatusCode, result, store.listInput)
	}
	request := httptest.NewRequest(http.MethodPost, "/delete", strings.NewReader(`{"key":"other/file.txt"}`))
	request.Header.Set("Content-Type", "application/json")
	deleted, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer deleted.Body.Close()
	if deleted.StatusCode != http.StatusNoContent || store.deleteInput == nil ||
		aws.ToString(store.deleteInput.Bucket) != "demo-bucket" || aws.ToString(store.deleteInput.Key) != "other/file.txt" {
		t.Fatalf("unexpected delete: status %d, input %+v", deleted.StatusCode, store.deleteInput)
	}
}

func TestObjectListAndDeleteErrors(t *testing.T) {
	store := &mockStore{listOutput: &s3.ListObjectsV2Output{IsTruncated: aws.Bool(true)}, deleteErr: errors.New("storage unavailable")}
	app := NewApp(store, "demo-bucket", "", nil)
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/objects", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadGateway {
		t.Fatalf("list status = %d, want 502", response.StatusCode)
	}
	request := httptest.NewRequest(http.MethodPost, "/delete", strings.NewReader(`{"key":"other/file.txt"}`))
	request.Header.Set("Content-Type", "application/json")
	response, err = app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadGateway {
		t.Fatalf("delete status = %d, want 502", response.StatusCode)
	}
}

func TestFolderUpload(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "sample.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("sample")); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("folder", "test"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	store := &mockStore{}
	app := NewApp(store, "demo-bucket", "", nil)
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result map[string]string
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusCreated || !strings.HasPrefix(result["key"], "test/") ||
		result["downloadUrl"] != "/files/"+result["key"] {
		t.Fatalf("unexpected upload: status %d, result %v", response.StatusCode, result)
	}
	preview, err := app.Test(httptest.NewRequest(http.MethodGet, result["downloadUrl"], nil))
	if err != nil {
		t.Fatal(err)
	}
	defer preview.Body.Close()
	if preview.StatusCode != http.StatusOK || store.getInput == nil || aws.ToString(store.getInput.Key) != result["key"] {
		t.Fatalf("unexpected preview: status %d, input %+v", preview.StatusCode, store.getInput)
	}
}

type stubChecker struct {
	err error
}

func (s stubChecker) Ping(context.Context) error {
	return s.err
}

func TestHealth(t *testing.T) {
	app := NewApp(&mockStore{}, "demo-bucket", "", nil)
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/health", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result map[string]string
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || result["status"] != "ok" || result["service"] != "r2-upload-backend" {
		t.Fatalf("unexpected health response: status %d, body %v", response.StatusCode, result)
	}
	if response.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("health response should not be cached")
	}
}

func TestDatabaseHealth(t *testing.T) {
	app := NewAppWithDatabase(&mockStore{}, "demo-bucket", "", nil, stubChecker{})
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/health/db", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result map[string]string
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || result["status"] != "ok" || result["database"] != "connected" {
		t.Fatalf("unexpected database health response: status %d, body %v", response.StatusCode, result)
	}
}

func TestDatabaseHealthWhenDisconnected(t *testing.T) {
	app := NewAppWithDatabase(&mockStore{}, "demo-bucket", "", nil, stubChecker{err: errors.New("database unavailable")})
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/health/db", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result map[string]string
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusServiceUnavailable || result["status"] != "unavailable" || result["database"] != "disconnected" {
		t.Fatalf("unexpected database health failure: status %d, body %v", response.StatusCode, result)
	}
}

func TestDatabaseHealthWhenMissing(t *testing.T) {
	app := NewApp(&mockStore{}, "demo-bucket", "", nil)
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/health/db", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result map[string]string
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusServiceUnavailable || result["database"] != "missing" {
		t.Fatalf("unexpected missing database health: status %d, body %v", response.StatusCode, result)
	}
}

func TestReady(t *testing.T) {
	store := &mockStore{}
	app := NewApp(store, "demo-bucket", "", nil)
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/ready", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result struct {
		Status string            `json:"status"`
		Checks map[string]string `json:"checks"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || result.Status != "ok" || result.Checks["r2"] != "ok" ||
		store.listInput == nil || aws.ToString(store.listInput.Bucket) != "demo-bucket" {
		t.Fatalf("unexpected ready response: status %d, body %+v, input %+v", response.StatusCode, result, store.listInput)
	}
}

func TestReadyWhenStorageUnavailable(t *testing.T) {
	app := NewApp(&mockStore{listErr: errors.New("storage unavailable")}, "demo-bucket", "", nil)
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/ready", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result struct {
		Status string            `json:"status"`
		Checks map[string]string `json:"checks"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusServiceUnavailable || result.Status != "unavailable" || result.Checks["r2"] != "error" {
		t.Fatalf("unexpected ready failure: status %d, body %+v", response.StatusCode, result)
	}
}
