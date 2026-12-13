package main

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

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type mockStore struct {
	input *s3.PutObjectInput
	body  []byte
	err   error
}

func (m *mockStore) PutObject(_ context.Context, input *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	m.input = input
	var err error
	m.body, err = io.ReadAll(input.Body)
	if err != nil {
		return nil, err
	}
	return &s3.PutObjectOutput{}, m.err
}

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
	app := newApp(store, "demo-bucket", "https://example.r2.dev")
	pdf := []byte("%PDF-1.7\nsample")
	response, err := app.Test(uploadRequest(t, pdf))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", response.StatusCode)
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
		result["url"] != "https://example.r2.dev/"+key {
		t.Fatalf("unexpected key or URL: %v", result)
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
			return uploadRequest(t, make([]byte, maxUploadSize+1))
		}, nil, http.StatusRequestEntityTooLarge},
		{"storage failure", func(t *testing.T) *http.Request {
			return uploadRequest(t, []byte("%PDF-1.7\nsample"))
		}, errors.New("storage unavailable"), http.StatusBadGateway},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &mockStore{err: tt.err}
			response, err := newApp(store, "demo-bucket", "").Test(tt.req(t), -1)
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
