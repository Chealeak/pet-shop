package order

import (
	"context"
	"errors"
	"fmt"
	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
)

type Orders interface {
	CreateOrder(ctx context.Context, order models.Order) (int, error)
	GetOrderByID(ctx context.Context, id int) (models.Order, error)
}

type Handler struct {
	log     *slog.Logger
	storage Orders
}

type CreateOrderRequest struct {
	UserID     int     `json:"user_id"`
	TotalPrice float64 `json:"total_price"`
}

func New(log *slog.Logger, storage Orders) *Handler {
	return &Handler{
		log:     log,
		storage: storage,
	}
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

	item, err := h.storage.GetOrderByID(r.Context(), id)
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

	log.Info("Retrieved order successfully", slog.Int("id", id))

	render.JSON(w, r, item)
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
