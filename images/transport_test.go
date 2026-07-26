package images_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	kitlog "github.com/go-kit/log"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"

	"github.com/Zokardoharsh/Image-compressor/images"
	imagemocks "github.com/Zokardoharsh/Image-compressor/images/mocks"
)

func TestHealthRoute(t *testing.T) {

	service := imagemocks.NewMockService(t)

	service.EXPECT().
		HealthCheck().
		Return("Application is running")

	router := mux.NewRouter()

	images.MakeHandler(
		service,
		router,
		kitlog.NewNopLogger(),
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/health",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusOK, recorder.Code)

	var response images.HealthResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)

	assert.NoError(t, err)
	assert.Equal(t, "Application is running", response.Status)
}
