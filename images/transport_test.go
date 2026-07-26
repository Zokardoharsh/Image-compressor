package images

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	kitlog "github.com/go-kit/log"
	"github.com/gorilla/mux"
)

type testService struct {
	healthCheckFn func() string
	resizeImageFn func(ctx context.Context, req ResizeRequest) (*ResizeResponse, error)
}

func (s *testService) HealthCheck() string {
	if s.healthCheckFn != nil {
		return s.healthCheckFn()
	}
	return "Application is running"
}

func (s *testService) ResizeImage(ctx context.Context, req ResizeRequest) (*ResizeResponse, error) {
	if s.resizeImageFn != nil {
		return s.resizeImageFn(ctx, req)
	}
	return &ResizeResponse{ImageID: "mock-image", Message: "Image resized successfully"}, nil
}

func TestHealthRoute(t *testing.T) {
	service := &testService{}
	service.healthCheckFn = func() string {
		return "ok"
	}

	router := mux.NewRouter()
	MakeHandler(service, router, kitlog.NewNopLogger())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var response HealthResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("expected valid JSON response, got error: %v", err)
	}

	if response.Status != "ok" {
		t.Fatalf("expected status 'ok', got %q", response.Status)
	}
}

func TestResizeRoute(t *testing.T) {
	service := &testService{}
	service.resizeImageFn = func(ctx context.Context, req ResizeRequest) (*ResizeResponse, error) {
		if req.Width != 100 {
			t.Fatalf("expected width 100, got %d", req.Width)
		}
		if req.Height != 200 {
			t.Fatalf("expected height 200, got %d", req.Height)
		}
		if req.Header == nil {
			t.Fatal("expected file header to be populated")
		}
		return &ResizeResponse{ImageID: "img-123", Message: "Image resized successfully"}, nil
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	filePart, err := writer.CreateFormFile("image", "test.png")
	if err != nil {
		t.Fatalf("failed to create form file: %v", err)
	}
	if _, err := filePart.Write([]byte("fake-image")); err != nil {
		t.Fatalf("failed to write file content: %v", err)
	}

	if err := writer.WriteField("width", "100"); err != nil {
		t.Fatalf("failed to write width field: %v", err)
	}
	if err := writer.WriteField("height", "200"); err != nil {
		t.Fatalf("failed to write height field: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}

	router := mux.NewRouter()
	MakeHandler(service, router, kitlog.NewNopLogger())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/images/resize", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var response ResizeResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("expected valid JSON response, got error: %v", err)
	}

	if response.ImageID != "img-123" {
		t.Fatalf("expected image id 'img-123', got %q", response.ImageID)
	}
	if response.Message != "Image resized successfully" {
		t.Fatalf("expected success message, got %q", response.Message)
	}
}
