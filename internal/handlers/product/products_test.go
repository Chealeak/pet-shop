package product

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"go-pet-shop/internal/models"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi"
)

// Get Product - Ready
func TestGetAllProducts_Success(t *testing.T) {
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return []models.Product{
				{ID: 1, Name: "Dog Food"},
			}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)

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
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return nil, errors.New("DB error")
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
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

	mock := &ProductsMock{
		CreateProductFunc: func(ctx context.Context, product models.Product) (int, error) {
			if product.Name != payload.Name || product.Price != payload.Price || product.Stock != payload.Stock {
				t.Errorf("unexpected product passed to storage: got %+v, want %+v", product, payload)
			}
			return 1, nil
		},
	}

	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.CreateProduct(w, req)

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
	mock := &ProductsMock{
		CreateProductFunc: func(ctx context.Context, product models.Product) (int, error) {
			t.Fatal("CreateProduct should not be called on bad request")
			return 0, nil
		},
	}

	invalidJSON := `{"name": "Dog Food", "price":`

	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(invalidJSON))
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.CreateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d, body: %s", w.Code, w.Body.String())
	}

	assertErrorResponse(t, w, "Bad request", "Invalid JSON payload")
}

func TestCreateProduct_Fail(t *testing.T) {
	mock := &ProductsMock{
		CreateProductFunc: func(ctx context.Context, product models.Product) (int, error) {
			return 0, errors.New("DB error")
		},
	}

	payload := models.Product{
		Name:  "Dog Food",
		Price: 10.5,
		Stock: 24,
	}

	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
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

	var updateCalls int
	mock := &ProductsMock{
		UpdateProductFunc: func(ctx context.Context, product models.Product) error {
			updateCalls++
			if product.ID != 1 {
				t.Errorf("expected product ID 1, got %d", product.ID)
			}
			if product.Name != payload.Name || product.Price != payload.Price || product.Stock != payload.Stock {
				t.Errorf("unexpected product passed to storage: got %+v, want %+v", product, payload)
			}
			return nil
		},
	}

	body, _ := json.Marshal(payload)

	req := productRequest(t, http.MethodPut, "1", bytes.NewBuffer(body))

	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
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

	expectedProduct := payload
	expectedProduct.ID = 1

	if resp.Status != "Product updated successfully" {
		t.Errorf("expected status %q, got %q", "Product updated successfully", resp.Status)
	}
	if resp.ID != expectedProduct.ID {
		t.Errorf("expected id %d, got %d", expectedProduct.ID, resp.ID)
	}
	if resp.Product != expectedProduct {
		t.Errorf("unexpected product: got %+v, want %+v", resp.Product, expectedProduct)
	}
	if updateCalls != 1 {
		t.Errorf("expected UpdateProduct to be called once, got %d", updateCalls)
	}
}

func TestUpdateProduct_BadRequest(t *testing.T) {
	mock := &ProductsMock{
		UpdateProductFunc: func(ctx context.Context, product models.Product) error {
			t.Fatal("UpdateProduct should not be called on bad request")
			return nil
		},
	}

	invalidJSON := `{"name": "Dog Food", "price":`

	req := productRequest(t, http.MethodPut, "1", bytes.NewBufferString(invalidJSON))

	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.UpdateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d, body: %s", w.Code, w.Body.String())
	}

	assertErrorResponse(t, w, "Bad request", "Invalid JSON payload")
}

func TestUpdateProduct_Fail(t *testing.T) {
	mock := &ProductsMock{
		UpdateProductFunc: func(ctx context.Context, product models.Product) error {
			return errors.New("DB error")
		},
	}

	payload := models.Product{
		Name:  "Dog Food",
		Price: 10.5,
		Stock: 24,
	}

	body, _ := json.Marshal(payload)

	req := productRequest(t, http.MethodPut, "1", bytes.NewBuffer(body))

	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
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
	var deleteCalls int
	mock := &ProductsMock{
		DeleteProductFunc: func(ctx context.Context, id int) error {
			deleteCalls++
			if id != 1 {
				t.Errorf("expected product ID 1, got %d", id)
			}
			return nil
		},
	}

	req := productRequest(t, http.MethodDelete, "1", nil)

	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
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
	if deleteCalls != 1 {
		t.Errorf("expected DeleteProduct to be called once, got %d", deleteCalls)
	}
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	mock := &ProductsMock{
		DeleteProductFunc: func(ctx context.Context, id int) error {
			t.Fatal("DeleteProduct should not be called on bad request")
			return nil
		},
	}

	cases := []struct {
		invalidID   string
		expectedMsg string
	}{
		{invalidID: "", expectedMsg: "Product ID is required"},
		{invalidID: "abc", expectedMsg: "Product ID must be a number"},
	}

	for _, tc := range cases {
		t.Run("id_"+tc.invalidID, func(t *testing.T) {
			req := productRequest(t, http.MethodDelete, tc.invalidID, nil)
			w := httptest.NewRecorder()

			handler := New(slog.Default(), mock)
			handler.DeleteProduct(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400 for id %q, got %d", tc.invalidID, w.Code)
			}

			assertErrorResponse(t, w, "Bad request", tc.expectedMsg)
		})
	}
}

func TestDeleteProduct_Fail(t *testing.T) {
	mock := &ProductsMock{
		DeleteProductFunc: func(ctx context.Context, id int) error {
			return errors.New("DB error")
		},
	}

	req := productRequest(t, http.MethodDelete, "1", nil)

	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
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
