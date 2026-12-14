package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/smithy-go"
)

func TestObjectPreview(t *testing.T) {
	store := &mockStore{body: []byte("example"), contentType: aws.String("text/plain; charset=utf-8")}
	request := httptest.NewRequest(http.MethodPost, "/preview", strings.NewReader(`{"key":"other/nested/a & b.txt"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://127.0.0.1:5500")
	response, err := newApp(store, "demo-bucket", "", "http://127.0.0.1:5500").Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || string(body) != "example" ||
		store.getInput == nil || aws.ToString(store.getInput.Key) != "other/nested/a & b.txt" ||
		aws.ToString(store.getInput.Bucket) != "demo-bucket" {
		t.Fatalf("unexpected preview: status %d, body %q, input %v", response.StatusCode, body, store.getInput)
	}
	if response.Header.Get("Content-Type") != "application/octet-stream" ||
		response.Header.Get("Content-Disposition") != "attachment" ||
		response.Header.Get("X-Content-Type-Options") != "nosniff" ||
		response.Header.Get("X-Object-Content-Type") != "text/plain; charset=utf-8" ||
		!strings.Contains(strings.ToLower(response.Header.Get("Access-Control-Expose-Headers")), "x-object-content-type") {
		t.Fatalf("unexpected preview headers: %v", response.Header)
	}
}

func TestObjectPreviewErrors(t *testing.T) {
	for _, tt := range []struct {
		name        string
		body        string
		contentType string
		storeErr    error
		status      int
	}{
		{"missing key", `{}`, "application/json", nil, http.StatusBadRequest},
		{"malformed JSON", `{`, "application/json", nil, http.StatusBadRequest},
		{"wrong content type", `{"key":"a.txt"}`, "text/plain", nil, http.StatusBadRequest},
		{"missing object", `{"key":"a.txt"}`, "application/json", &smithy.GenericAPIError{Code: "NoSuchKey"}, http.StatusNotFound},
		{"storage failure", `{"key":"a.txt"}`, "application/json", errors.New("storage unavailable"), http.StatusBadGateway},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := &mockStore{getErr: tt.storeErr}
			request := httptest.NewRequest(http.MethodPost, "/preview", strings.NewReader(tt.body))
			request.Header.Set("Content-Type", tt.contentType)
			response, err := newApp(store, "demo-bucket", "", "http://127.0.0.1:5500").Test(request)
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
