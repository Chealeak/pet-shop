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
	// Мокаем storage — он вернёт один продукт.
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return []models.Product{
				{ID: 1, Name: "Dog Food"},
			}, nil
		},
	}

	// Создаем HTTP-запрос GET /products
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод GetAllProducts, который является http.HandlerFunc
	handler.GetAllProducts(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}
func TestGetAllProducts_Error(t *testing.T) {
	// Мокаем storage — он будет возвращать ошибку
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return nil, errors.New("DB error")
		},
	}

	// Создаем запрос
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.GetAllProducts(w, req)

	// Ожидаем HTTP 500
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

	mock := &ProductsMock{
		UpdateProductFunc: func(ctx context.Context, product models.Product) error {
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

	req := updateRequest(t, "1", bytes.NewBuffer(body))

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

	if resp.ID != 1 || resp.Product.ID != 1 {
		t.Errorf("expected product ID 1, got resp.ID=%d, product.ID=%d", resp.ID, resp.Product.ID)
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

	req := updateRequest(t, "1", bytes.NewBufferString(invalidJSON))

	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.UpdateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d, body: %s", w.Code, w.Body.String())
	}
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

	req := updateRequest(t, "1", bytes.NewBuffer(body))

	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.UpdateProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func updateRequest(t *testing.T, id string, body io.Reader) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/products/"+id, body)
	rctx := chi.NewRouteContext()
	if id != "" {
		rctx.URLParams.Add("id", id)
	}
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

// =======================
// Delete Product
// =======================

func TestDeleteProduct_Success(t *testing.T) {
	mock := &ProductsMock{
		DeleteProductFunc: func(ctx context.Context, id int) error {
			if id != 1 {
				t.Errorf("expected product ID 1, got %d", id)
			}
			return nil
		},
	}

	req := deleteRequest(t, "1")

	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.DeleteProduct(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	mock := &ProductsMock{
		DeleteProductFunc: func(ctx context.Context, id int) error {
			t.Fatal("DeleteProduct should not be called on bad request")
			return nil
		},
	}

	for _, invalidID := range []string{"", "abc"} {
		t.Run("id_"+invalidID, func(t *testing.T) {
			req := deleteRequest(t, invalidID)
			w := httptest.NewRecorder()

			handler := New(slog.Default(), mock)
			handler.DeleteProduct(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400 for id %q, got %d", invalidID, w.Code)
			}
		})
	}
}

func TestDeleteProduct_Fail(t *testing.T) {
	mock := &ProductsMock{
		DeleteProductFunc: func(ctx context.Context, id int) error {
			return errors.New("DB error")
		},
	}

	req := deleteRequest(t, "1")

	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.DeleteProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}

func deleteRequest(t *testing.T, id string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodDelete, "/products/"+id, nil)
	rctx := chi.NewRouteContext()
	if id != "" {
		rctx.URLParams.Add("id", id)
	}
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}
