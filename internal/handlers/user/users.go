package user

import (
	"context"
	"errors"
	"fmt"
	"go-pet-shop/internal/lib/validator"
	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
)

type Users interface {
	GetAllUsers(ctx context.Context) ([]models.User, error)
	CreateUser(ctx context.Context, user models.User) (int, error)
	GetUserByEmail(ctx context.Context, email string) (models.User, error)
}

type Handler struct {
	log     *slog.Logger
	storage Users
}

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func New(log *slog.Logger, storage Users) *Handler {
	return &Handler{
		log:     log,
		storage: storage,
	}
}

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.users.GetUsers"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	items, err := h.storage.GetAllUsers(r.Context())
	if err != nil {
		log.Error("failed to get users", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to retrieve users",
		})
		return
	}

	log.Info("Retrieved users successfully",
		slog.String("url", r.URL.String()),
		slog.Int("count", len(items)),
	)

	render.JSON(w, r, items)
}

func (h *Handler) GetUserByEmail(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.users.GetUserByEmail"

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

	user, err := h.storage.GetUserByEmail(r.Context(), email)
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

		log.Error("failed to get user", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to retrieve user",
		})
		return
	}

	log.Info("Retrieved user successfully", slog.String("email", email))
	render.JSON(w, r, user)
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.users.CreateUser"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	log.Info("Creating new user", slog.String("url", r.URL.String()))

	var req CreateUserRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Warn("failed to decode request body", slog.Any("error", err))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Invalid JSON payload",
		})
		return
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))

	if name == "" {
		log.Warn("validation failed: empty name")
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Name is required",
		})
		return
	}

	if !validator.IsValidEmail(email) {
		log.Warn("validation failed: invalid email", slog.String("email", email))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Valid email is required",
		})
		return
	}

	user := models.User{
		Name:  name,
		Email: email,
	}

	userID, err := h.storage.CreateUser(r.Context(), user)
	if err != nil {
		if errors.Is(err, storage.ErrAlreadyExists) {
			log.Warn("user with this email already exists", slog.String("email", email))
			render.Status(r, http.StatusConflict)
			render.JSON(w, r, map[string]string{
				"error":   "Conflict",
				"message": fmt.Sprintf("User with email %s already exists", email),
			})
			return
		}

		log.Error("failed to create user", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to create user",
		})
		return
	}

	log.Info("User created successfully",
		slog.Int("id", userID),
		slog.String("name", user.Name),
		slog.String("email", user.Email),
		slog.String("url", r.URL.String()),
	)

	user.ID = userID

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, map[string]any{
		"status": "User created successfully",
		"user":   user,
	})
}
