package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/in/http/handler"
	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/in/http/router"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/service"
	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/out/persistence/memory"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type fixedClock struct{ t time.Time }

func (f fixedClock) Now() time.Time { return f.t }

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	clock := fixedClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	customerRepo := memory.NewCustomerRepository(clock)
	policyRepo := memory.NewPolicyRepository(clock)
	customerSvc := service.NewCustomerService(customerRepo, policyRepo, clock)
	policySvc := service.NewPolicyService(policyRepo, customerRepo, clock)
	return router.New(handler.NewCustomerHandler(customerSvc), handler.NewPolicyHandler(policySvc))
}

func doJSON(r http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCreateCustomer_ValidationProblemDetails(t *testing.T) {
	r := setupRouter()
	w := doJSON(r, http.MethodPost, "/api/v1/customers", map[string]any{
		"nationalId": "123", "firstName": "A", "lastName": "B", "dateOfBirth": "1990-01-01", "email": "a@b.com",
	})
	require.Equal(t, http.StatusBadRequest, w.Code)
	var pd map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &pd))
	require.Equal(t, float64(400), pd["status"])
	require.Equal(t, "Validation Failed", pd["title"])
	require.NotNil(t, pd["traceId"])
}

func TestCustomerNotFound_ProblemDetails(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/customers/11111111-1111-1111-1111-111111111111", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusNotFound, w.Code)
	var pd map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &pd))
	require.Equal(t, float64(404), pd["status"])
}

func TestDeleteCustomerWithActivePolicy_ReturnsConflict(t *testing.T) {
	r := setupRouter()
	w := doJSON(r, http.MethodPost, "/api/v1/customers", map[string]any{
		"nationalId": "1234567890121", "firstName": "John", "lastName": "Doe", "dateOfBirth": "1990-01-01", "email": "john@example.com",
	})
	require.Equal(t, http.StatusCreated, w.Code)
	var c map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &c))
	cid := c["id"].(string)

	w = doJSON(r, http.MethodPost, "/api/v1/policies", map[string]any{
		"customerId": cid, "productType": "Health", "sumInsured": 100000, "premium": 1000, "startDate": "2026-01-01", "endDate": "2026-12-31",
	})
	require.Equal(t, http.StatusCreated, w.Code)
	var p map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &p))
	pid := p["id"].(string)

	w = doJSON(r, http.MethodPost, "/api/v1/policies/"+pid+"/activate", nil)
	require.Equal(t, http.StatusOK, w.Code)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/customers/"+cid, nil)
	del := httptest.NewRecorder()
	r.ServeHTTP(del, req)
	require.Equal(t, http.StatusConflict, del.Code)
	var pd map[string]any
	require.NoError(t, json.Unmarshal(del.Body.Bytes(), &pd))
	require.Equal(t, float64(409), pd["status"])
}

var _ = domain.RealClock{}
