package images

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	kitlog "github.com/go-kit/log"
	"github.com/gorilla/mux"

	"github.com/Zokardoharsh/Image-compressor/images/mocks"
)

func TestHealthRoute(t *testing.T) {
	service := mocks.NewImageService()
	service.HealthCheckFn = func() string {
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
