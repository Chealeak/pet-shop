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

	var products []models.Product
	if err := json.Unmarshal(w.Body.Bytes(), &products); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if len(products) != 1 || products[0].ID != 1 || products[0].Name != "Dog Food" {
		t.Errorf("unexpected products in response: got %+v", products)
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

	assertErrorResponse(t, w, "Internal server error", "Failed to retrieve products")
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

	expectedProduct := payload
	expectedProduct.ID = 1

	if resp.Status != "Product created successfully" {
		t.Errorf("expected status %q, got %q", "Product created successfully", resp.Status)
	}
	if resp.ID != expectedProduct.ID {
		t.Errorf("expected id %d, got %d", expectedProduct.ID, resp.ID)
	}
	if resp.Product != expectedProduct {
		t.Errorf("unexpected product: got %+v, want %+v", resp.Product, expectedProduct)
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

	assertErrorResponse(t, w, "Bad request", "Invalid JSON payload")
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

	assertErrorResponse(t, w, "Internal server error", "Failed to create product")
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

	if resp.Status != "Product updated successfully" {
		t.Errorf("expected status %q, got %q", "Product updated successfully", resp.Status)
	}
	if resp.ID != expectedProduct.ID {
		t.Errorf("expected id %d, got %d", expectedProduct.ID, resp.ID)
	}
	if resp.Product != expectedProduct {
		t.Errorf("unexpected product: got %+v, want %+v", resp.Product, expectedProduct)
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

	assertErrorResponse(t, w, "Bad request", "Invalid JSON payload")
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

	assertErrorResponse(t, w, "Internal server error", "Failed to update product")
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

	var resp struct {
		Status  string `json:"status"`
		ID      int    `json:"id"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Status != "Product deleted successfully" || resp.ID != 1 || resp.Message != "Product with ID 1 has been deleted" {
		t.Errorf("unexpected response body: got %+v", resp)
	}
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	productsMock := mocks.NewProducts(t)

	cases := []struct {
		invalidID   string
		expectedMsg string
	}{
		{invalidID: "", expectedMsg: "Product ID must be a positive number"},
		{invalidID: "abc", expectedMsg: "Product ID must be a positive number"},
		{invalidID: "0", expectedMsg: "Product ID must be a positive number"},
	}

	for _, tc := range cases {
		t.Run("id_"+tc.invalidID, func(t *testing.T) {
			req := productRequest(t, http.MethodDelete, tc.invalidID, nil)
			w := httptest.NewRecorder()

			handler := New(slog.Default(), productsMock)
			handler.DeleteProduct(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400 for id %q, got %d", tc.invalidID, w.Code)
			}

			assertErrorResponse(t, w, "Bad request", tc.expectedMsg)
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

	assertErrorResponse(t, w, "Internal server error", "Failed to delete product")
}

// =======================
// Helpers
// =======================

func productRequest(t *testing.T, method string, id string, body io.Reader) *http.Request {
	t.Helper()

	req := httptest.NewRequest(method, "/products/"+id, body)
	rctx := chi.NewRouteContext()
	if id != "" {
		rctx.URLParams.Add("id", id)
	}

	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func assertErrorResponse(t *testing.T, w *httptest.ResponseRecorder, expectedError, expectedMessage string) {
	t.Helper()

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal error response: %v, body: %s", err, w.Body.String())
	}
	if resp["error"] != expectedError {
		t.Errorf("expected error %q, got %q", expectedError, resp["error"])
	}
	if resp["message"] != expectedMessage {
		t.Errorf("expected message %q, got %q", expectedMessage, resp["message"])
	}
}
