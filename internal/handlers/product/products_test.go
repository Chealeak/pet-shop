package product

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"go-pet-shop/internal/handlers/product/mocks"
	"go-pet-shop/internal/models"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi"
	"github.com/stretchr/testify/mock"
)

// Get Product - Ready
func TestGetAllProducts_Success(t *testing.T) {
	expectedProducts := []models.Product{
		{ID: 1, Name: "Dog Food"},
	}

	productsMock := mocks.NewProducts(t)
	productsMock.On("GetAllProducts", mock.Anything).
		Return(expectedProducts, nil).
		Once()

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), productsMock)

	handler.GetAllProducts(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}
func TestGetAllProducts_Error(t *testing.T) {
	productsMock := mocks.NewProducts(t)
	productsMock.On("GetAllProducts", mock.Anything).
		Return(nil, errors.New("DB error")).
		Once()

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), productsMock)
	handler.GetAllProducts(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

// =======================
// Create Product
// =======================

func TestCreateProduct_Success(t *testing.T) {
	payload := models.Product{
		Name:  "Dog Food",
		Price: 10.5,
		Stock: 24,
	}

	productsMock := mocks.NewProducts(t)
	productsMock.On("CreateProduct", mock.Anything, payload).
		Return(1, nil).
		Once()

	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler := New(slog.Default(), productsMock)
	handler.CreateProduct(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", w.Code)
	}

	var resp struct {
		Status  string         `json:"status"`
		ID      int            `json:"id"`
		Product models.Product `json:"product"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.ID != 1 || resp.Product.ID != 1 {
		t.Errorf("expected product ID 1, got resp.ID=%d, product.ID=%d", resp.ID, resp.Product.ID)
	}
}

func TestCreateProduct_BadRequest(t *testing.T) {
	productsMock := mocks.NewProducts(t)

	invalidJSON := `{"name": "Dog Food", "price":`

	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(invalidJSON))
	w := httptest.NewRecorder()

	handler := New(slog.Default(), productsMock)
	handler.CreateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestCreateProduct_Fail(t *testing.T) {
	productsMock := mocks.NewProducts(t)
	productsMock.On("CreateProduct", mock.Anything, mock.Anything).Return(0, errors.New("DB error")).Once()

	payload := models.Product{
		Name:  "Dog Food",
		Price: 10.5,
		Stock: 24,
	}

	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler := New(slog.Default(), productsMock)
	handler.CreateProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

// =======================
// Update Product
// =======================

func TestUpdateProduct_Success(t *testing.T) {
	payload := models.Product{
		Name:  "Dog Food",
		Price: 10.5,
		Stock: 23,
	}

	productsMock := mocks.NewProducts(t)
	expectedProduct := payload
	expectedProduct.ID = 1
	productsMock.On("UpdateProduct", mock.Anything, expectedProduct).Return(nil).Once()

	body, _ := json.Marshal(payload)

	req := productRequest(t, http.MethodPut, "1", bytes.NewBuffer(body))

	w := httptest.NewRecorder()

	handler := New(slog.Default(), productsMock)
	handler.UpdateProduct(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		Status  string         `json:"status"`
		ID      int            `json:"id"`
		Product models.Product `json:"product"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.ID != 1 || resp.Product.ID != 1 {
		t.Errorf("expected product ID 1, got resp.ID=%d, product.ID=%d", resp.ID, resp.Product.ID)
	}
}

func TestUpdateProduct_BadRequest(t *testing.T) {
	productsMock := mocks.NewProducts(t)

	invalidJSON := `{"name": "Dog Food", "price":`

	req := productRequest(t, http.MethodPut, "1", bytes.NewBufferString(invalidJSON))

	w := httptest.NewRecorder()

	handler := New(slog.Default(), productsMock)
	handler.UpdateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestUpdateProduct_Fail(t *testing.T) {
	productsMock := mocks.NewProducts(t)
	productsMock.On("UpdateProduct", mock.Anything, mock.Anything).Return(errors.New("DB error")).Once()

	payload := models.Product{
		Name:  "Dog Food",
		Price: 10.5,
		Stock: 24,
	}

	body, _ := json.Marshal(payload)

	req := productRequest(t, http.MethodPut, "1", bytes.NewBuffer(body))

	w := httptest.NewRecorder()

	handler := New(slog.Default(), productsMock)
	handler.UpdateProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

// =======================
// Delete Product
// =======================

func TestDeleteProduct_Success(t *testing.T) {
	productsMock := mocks.NewProducts(t)
	productsMock.On("DeleteProduct", mock.Anything, 1).Return(nil).Once()

	req := productRequest(t, http.MethodDelete, "1", nil)

	w := httptest.NewRecorder()

	handler := New(slog.Default(), productsMock)
	handler.DeleteProduct(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	productsMock := mocks.NewProducts(t)

	for _, invalidID := range []string{"", "abc"} {
		t.Run("id_"+invalidID, func(t *testing.T) {
			req := productRequest(t, http.MethodDelete, invalidID, nil)
			w := httptest.NewRecorder()

			handler := New(slog.Default(), productsMock)
			handler.DeleteProduct(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400 for id %q, got %d", invalidID, w.Code)
			}
		})
	}
}

func TestDeleteProduct_Fail(t *testing.T) {
	productsMock := mocks.NewProducts(t)
	productsMock.On("DeleteProduct", mock.Anything, mock.Anything).Return(errors.New("DB error")).Once()

	req := productRequest(t, http.MethodDelete, "1", nil)

	w := httptest.NewRecorder()

	handler := New(slog.Default(), productsMock)
	handler.DeleteProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}

func productRequest(t *testing.T, method string, id string, body io.Reader) *http.Request {
	t.Helper()
	req := httptest.NewRequest(method, "/products/"+id, body)
	rctx := chi.NewRouteContext()
	if id != "" {
		rctx.URLParams.Add("id", id)
	}
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}
