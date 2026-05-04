package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"bronchus-service/internal/domain"
	"bronchus-service/internal/storage"
)

type bookingRepository interface {
	Create(ctx context.Context, placeID, userID int, from, to time.Time) error
	ListByUser(ctx context.Context, userID int) ([]domain.Booking, error)
	ListByPlace(ctx context.Context, placeID int) ([]domain.Booking, error)
}

type Handler struct {
	repo bookingRepository
}

type bookingListResponse struct {
	Bookings []domain.Booking `json:"bookings"`
}

func NewHandler(repo bookingRepository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", h.handlePing)
	mux.HandleFunc("/book", h.handleBook)
	mux.HandleFunc("/booklist", h.handleBookList)
	return mux
}

func (h *Handler) handlePing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	placeID, err := parseIntParam(r, "place_id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userID, err := parseIntParam(r, "user_id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	from, err := parseTimeParam(r, "from")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	to, err := parseTimeParam(r, "to")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if !from.Before(to) {
		http.Error(w, "from must be before to", http.StatusBadRequest)
		return
	}

	err = h.repo.Create(r.Context(), placeID, userID, from, to)
	if err != nil {
		if errors.Is(err, storage.ErrConflict) {
			http.Error(w, http.StatusText(http.StatusConflict), http.StatusConflict)
			return
		}
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) handleBookList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	userIDRaw := r.URL.Query().Get("user_id")
	placeIDRaw := r.URL.Query().Get("place_id")
	if (userIDRaw == "" && placeIDRaw == "") || (userIDRaw != "" && placeIDRaw != "") {
		http.Error(w, "exactly one of user_id or place_id is required", http.StatusBadRequest)
		return
	}

	var (
		bookings []domain.Booking
		err      error
	)

	if userIDRaw != "" {
		userID, parseErr := strconv.Atoi(userIDRaw)
		if parseErr != nil {
			http.Error(w, "invalid user_id", http.StatusBadRequest)
			return
		}
		bookings, err = h.repo.ListByUser(r.Context(), userID)
	} else {
		placeID, parseErr := strconv.Atoi(placeIDRaw)
		if parseErr != nil {
			http.Error(w, "invalid place_id", http.StatusBadRequest)
			return
		}
		bookings, err = h.repo.ListByPlace(r.Context(), placeID)
	}

	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, bookingListResponse{Bookings: bookings})
}

func parseIntParam(r *http.Request, name string) (int, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return 0, fmt.Errorf("missing %s", name)
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s", name)
	}

	return parsed, nil
}

func parseTimeParam(r *http.Request, name string) (time.Time, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return time.Time{}, fmt.Errorf("missing %s", name)
	}

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid %s", name)
	}

	return parsed.UTC(), nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}
