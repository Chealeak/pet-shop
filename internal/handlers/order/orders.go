package order

import (
	"context"
	"errors"
	"fmt"
	"go-pet-shop/internal/lib/validator"
	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
)

type Orders interface {
	CreateOrder(ctx context.Context, order models.Order) (int, error)
	GetOrderByID(ctx context.Context, id int) (models.Order, error)
	GetOrdersByUserEmail(ctx context.Context, email string) ([]models.Order, error)
	AddOrderItem(ctx context.Context, item models.OrderItem) (int, error)
	GetOrderItemsByOrderID(ctx context.Context, orderID int) ([]models.OrderItem, error)
	PlaceOrder(ctx context.Context, userEmail string, items []models.OrderItem) (orderID int, err error)
	GetUserOrderHistory(ctx context.Context, email string) ([]models.OrderDetail, error)
}

type Handler struct {
	log     *slog.Logger
	storage Orders
}

type CreateOrderRequest struct {
	UserID     int     `json:"user_id"`
	TotalPrice float64 `json:"total_price"`
}

type CreateOrderItemRequest struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

type OrderDetailsResponse struct {
	models.Order
	Items []models.OrderItem `json:"items"`
}

type CheckoutItemRequest struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

type PlaceOrderRequest struct {
	Email string                `json:"email"`
	Items []CheckoutItemRequest `json:"items"`
}

func New(log *slog.Logger, storage Orders) *Handler {
	return &Handler{
		log:     log,
		storage: storage,
	}
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.CreateOrder"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	log.Info("Creating new order", slog.String("url", r.URL.String()))

	var req CreateOrderRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Warn("failed to decode request body", slog.Any("error", err))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Invalid JSON payload",
		})
		return
	}

	if req.UserID <= 0 || req.TotalPrice <= 0 {
		log.Warn("validation failed: invalid user_id or total_price")
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Valid user_id and total_price are required",
		})
		return
	}

	order := models.Order{
		UserID:     req.UserID,
		TotalPrice: req.TotalPrice,
	}

	orderID, err := h.storage.CreateOrder(r.Context(), order)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			log.Warn("user not found for order", slog.Int("user_id", req.UserID))
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{
				"error":   "Bad request",
				"message": fmt.Sprintf("User with id %d does not exist", req.UserID),
			})
			return
		}

		log.Error("failed to create order", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to create order",
		})
		return
	}

	log.Info("Order created successfully",
		slog.Int("id", orderID),
		slog.Int("user_id", order.UserID),
		slog.String("url", r.URL.String()),
	)

	order.ID = orderID

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, map[string]any{
		"status": "Order created successfully",
		"order":  order,
	})
}

func (h *Handler) AddOrderItem(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.AddOrderItem"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	orderID, err := strconv.Atoi(idStr)
	if err != nil || orderID < 1 {
		log.Warn("invalid order id", slog.String("id", idStr))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Order ID must be a positive number",
		})
		return
	}

	log.Info("Adding new order item", slog.Int("order_id", orderID), slog.String("url", r.URL.String()))

	var req CreateOrderItemRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Warn("failed to decode request body", slog.Any("error", err))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Invalid JSON payload",
		})
		return
	}

	if req.ProductID <= 0 || req.Quantity <= 0 {
		log.Warn("validation failed: invalid product_id or quantity",
			slog.Int("product_id", req.ProductID),
			slog.Int("quantity", req.Quantity),
		)
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Valid product_id and quantity are required",
		})
		return
	}

	orderItem := models.OrderItem{
		OrderID:   orderID,
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
	}

	orderItemID, err := h.storage.AddOrderItem(r.Context(), orderItem)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			log.Warn("order not found", slog.Int("order_id", orderID))
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{
				"error":   "Not found",
				"message": fmt.Sprintf("Order with ID %d does not exist", orderID),
			})
		case errors.Is(err, storage.ErrProductNotFound):
			log.Warn("product not found", slog.Int("product_id", req.ProductID))
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{
				"error":   "Bad request",
				"message": fmt.Sprintf("Product with ID %d does not exist", req.ProductID),
			})
		case errors.Is(err, storage.ErrInsufficientStock):
			log.Warn("insufficient product stock",
				slog.Int("product_id", req.ProductID),
				slog.Int("requested_quantity", req.Quantity),
			)
			render.Status(r, http.StatusConflict)
			render.JSON(w, r, map[string]string{
				"error":   "Conflict",
				"message": "Insufficient stock for the requested product",
			})
		default:
			log.Error("failed to add order item", slog.Any("error", err))
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{
				"error":   "Internal server error",
				"message": "Failed to add order item",
			})
		}
		return
	}

	log.Info("Order item added successfully",
		slog.Int("id", orderItemID),
		slog.Int("order_id", orderItem.OrderID),
		slog.Int("product_id", orderItem.ProductID),
		slog.String("url", r.URL.String()),
	)

	orderItem.ID = orderItemID

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, map[string]any{
		"status":     "Order item added successfully",
		"order_item": orderItem,
	})
}

func (h *Handler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.GetOrderByID"
	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		log.Warn("invalid order id", slog.String("id", idStr))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Order ID must be a positive number",
		})
		return
	}

	order, err := h.storage.GetOrderByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			log.Warn("order not found", slog.Int("id", id))
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{
				"error":   "Not found",
				"message": fmt.Sprintf("Order with ID %d does not exist", id),
			})
			return
		}

		log.Error("failed to get order", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to retrieve order",
		})
		return
	}

	items, err := h.storage.GetOrderItemsByOrderID(r.Context(), id)
	if err != nil {
		log.Error("failed to get order items", slog.Int("order_id", id), slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to retrieve order items",
		})
		return
	}

	log.Info("Retrieved order details successfully",
		slog.Int("id", id),
		slog.Int("items_count", len(items)),
	)

	render.JSON(w, r, OrderDetailsResponse{
		Order: order,
		Items: items,
	})
}

func (h *Handler) GetOrdersByUserEmail(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.GetOrdersByUserEmail"
	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	email := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "email")))
	if !validator.IsValidEmail(email) {
		log.Warn("invalid email parameter", slog.String("email", email))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Invalid email format",
		})
		return
	}

	orders, err := h.storage.GetOrdersByUserEmail(r.Context(), email)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			log.Warn("user not found", slog.String("email", email))
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{
				"error":   "Not found",
				"message": fmt.Sprintf("User with email %s does not exist", email),
			})
			return
		}

		log.Error("failed to get orders", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to retrieve orders",
		})
		return
	}

	log.Info("Retrieved orders successfully",
		slog.String("email", email),
		slog.Int("count", len(orders)),
	)

	render.JSON(w, r, orders)
}

func (h *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.PlaceOrder"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	log.Info("Placing new order", slog.String("url", r.URL.String()))

	var req PlaceOrderRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Warn("failed to decode request body", slog.Any("error", err))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Invalid JSON payload",
		})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !validator.IsValidEmail(email) {
		log.Warn("invalid email parameter", slog.String("email", email))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Invalid email format",
		})
		return
	}

	if len(req.Items) == 0 {
		log.Warn("validation failed: empty items list")
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Order must contain at least one item",
		})
		return
	}

	items := make([]models.OrderItem, 0, len(req.Items))
	for _, item := range req.Items {
		if item.ProductID <= 0 || item.Quantity <= 0 {
			log.Warn("validation failed: invalid product_id or quantity",
				slog.Int("product_id", item.ProductID),
				slog.Int("quantity", item.Quantity),
			)
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{
				"error":   "Bad request",
				"message": "Each item must have positive product_id and quantity",
			})
			return
		}

		items = append(items, models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	orderID, err := h.storage.PlaceOrder(r.Context(), email, items)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			log.Warn("user not found", slog.String("email", email))
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{
				"error":   "Not found",
				"message": fmt.Sprintf("User with email %s does not exist", email),
			})
		case errors.Is(err, storage.ErrProductNotFound):
			log.Warn("one or more products not found", slog.String("email", email))
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, map[string]string{
				"error":   "Bad request",
				"message": "One or more products in the order do not exist",
			})
		case errors.Is(err, storage.ErrInsufficientStock):
			log.Warn("insufficient product stock", slog.String("email", email))
			render.Status(r, http.StatusConflict)
			render.JSON(w, r, map[string]string{
				"error":   "Conflict",
				"message": "Insufficient stock for one or more products",
			})
		default:
			log.Error("failed to place order", slog.Any("error", err))
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{
				"error":   "Internal server error",
				"message": "Failed to place order",
			})
		}
		return
	}

	log.Info("Order placed successfully",
		slog.Int("order_id", orderID),
		slog.String("user_email", email),
		slog.String("url", r.URL.String()),
	)

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, map[string]any{
		"status":   "Order placed successfully",
		"order_id": orderID,
	})
}

func (h *Handler) GetUserOrderHistory(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.GetUserOrderHistory"
	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	email := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "email")))
	if !validator.IsValidEmail(email) {
		log.Warn("invalid email parameter", slog.String("email", email))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Invalid email format",
		})
		return
	}

	ordersDetails, err := h.storage.GetUserOrderHistory(r.Context(), email)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			log.Warn("user not found", slog.String("email", email))
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{
				"error":   "Not found",
				"message": fmt.Sprintf("User with email %s does not exist", email),
			})
			return
		}

		log.Error("failed to get orders", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to retrieve orders",
		})
		return
	}

	log.Info("Retrieved orders details successfully",
		slog.String("email", email),
		slog.Int("count", len(ordersDetails)),
	)

	render.JSON(w, r, ordersDetails)
}
