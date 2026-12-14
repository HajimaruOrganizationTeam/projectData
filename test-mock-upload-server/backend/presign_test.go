package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type failingPresigner struct{}

func TestListenAddress(t *testing.T) {
	for _, tt := range []struct {
		name, port, address, want string
	}{
		{"default", "", "", "127.0.0.1:8081"},
		{"custom address", "", "127.0.0.1:9000", "127.0.0.1:9000"},
		{"platform port takes precedence", "39513", "127.0.0.1:9000", ":39513"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PORT", tt.port)
			t.Setenv("LISTEN_ADDR", tt.address)
			if got := listenAddress(); got != tt.want {
				t.Fatalf("listenAddress() = %q, want %q", got, tt.want)
			}
		})
	}
}

func (failingPresigner) PresignPutObject(context.Context, *s3.PutObjectInput, ...func(*s3.PresignOptions)) (*v4.PresignedHTTPRequest, error) {
	return nil, errors.New("signing failed")
}

func (failingPresigner) PresignGetObject(context.Context, *s3.GetObjectInput, ...func(*s3.PresignOptions)) (*v4.PresignedHTTPRequest, error) {
	return nil, errors.New("signing failed")
}

func testPresigner() *s3.PresignClient {
	client := s3.NewFromConfig(aws.Config{
		Region:      "auto",
		Credentials: credentials.NewStaticCredentialsProvider("access", "secret", ""),
	}, func(o *s3.Options) {
		o.BaseEndpoint = aws.String("https://example.r2.cloudflarestorage.com")
		o.UsePathStyle = true
	})
	return s3.NewPresignClient(client)
}

func TestDirectUploadURL(t *testing.T) {
	app := newApp(&mockStore{}, "demo-bucket", "", testPresigner())
	header := base64.StdEncoding.EncodeToString([]byte("%PDF-1.7"))
	request := httptest.NewRequest(http.MethodPost, "/upload-url", strings.NewReader(
		`{"folder":"upload","size":8,"header":"`+header+`"}`))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var result struct {
		URL         string `json:"uploadUrl"`
		Key         string `json:"key"`
		ContentType string `json:"contentType"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	signedURL, err := url.Parse(result.URL)
	if err != nil {
		t.Fatal(err)
	}
	signedHeaders := signedURL.Query().Get("X-Amz-SignedHeaders")
	if !strings.HasPrefix(result.Key, "upload/") || result.ContentType != "application/pdf" ||
		signedHeaders != "content-length;content-type;host" ||
		signedURL.Query().Get("X-Amz-Expires") != "300" ||
		response.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected presigned upload: key=%q type=%q signed headers=%q", result.Key, result.ContentType, signedHeaders)
	}
	for key := range signedURL.Query() {
		if strings.HasPrefix(strings.ToLower(key), "x-amz-checksum-") {
			t.Fatalf("unexpected presigned checksum requirement: %q", key)
		}
	}
}

func TestDirectReadURL(t *testing.T) {
	app := newApp(&mockStore{}, "demo-bucket", "", testPresigner())
	request := httptest.NewRequest(http.MethodPost, "/read-url", strings.NewReader(`{"key":"other/file.pdf"}`))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	signedURL, err := url.Parse(result.URL)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || signedURL.Path != "/demo-bucket/other/file.pdf" ||
		signedURL.Query().Get("X-Amz-Expires") != "300" || response.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected presigned read: status=%d URL=%q", response.StatusCode, result.URL)
	}
}

func TestPresignFailures(t *testing.T) {
	app := newApp(&mockStore{}, "demo-bucket", "", failingPresigner{})
	for _, tt := range []struct{ path, body string }{
		{"/upload-url", `{"folder":"upload","size":1,"header":"YQ=="}`},
		{"/read-url", `{"key":"file.txt"}`},
	} {
		request := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusBadGateway {
			t.Fatalf("%s: status = %d, want 502", tt.path, response.StatusCode)
		}
	}
}

func TestDirectUploadValidation(t *testing.T) {
	app := newApp(&mockStore{}, "demo-bucket", "", nil)
	for _, tt := range []struct {
		body string
		want int
	}{
		{`{"folder":"upload","size":0,"header":""}`, http.StatusBadRequest},
		{`{"folder":"upload","size":1073741825,"header":""}`, http.StatusRequestEntityTooLarge},
		{`{"folder":"invalid","size":1,"header":"YQ=="}`, http.StatusBadRequest},
		{`{"folder":"upload","size":2,"header":"YQ=="}`, http.StatusBadRequest},
	} {
		request := httptest.NewRequest(http.MethodPost, "/upload-url", strings.NewReader(tt.body))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}

		response.Body.Close()
		if response.StatusCode != tt.want {
			t.Fatalf("body %s: status = %d, want %d", tt.body, response.StatusCode, tt.want)
		}
	}
}

func TestDirectUploadMaxSize(t *testing.T) {
	app := newApp(&mockStore{}, "demo-bucket", "", testPresigner())
	header := base64.StdEncoding.EncodeToString(make([]byte, 512))
	body := fmt.Sprintf(`{"folder":"upload","size":1073741824,"header":%q}`, header)
	request := httptest.NewRequest(http.MethodPost, "/upload-url", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 for a 1 GiB upload", response.StatusCode)
	}
}
