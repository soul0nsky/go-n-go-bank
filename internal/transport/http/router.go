package http

import (
	"net/http"

	"github.com/gorilla/mux"
)

// NewRouter собирает маршрутизатор: публичные эндпоинты доступны всем, защищённые -
// через подмаршрутизатор с AuthMiddleware (проверка JWT, userID в контекст).
func NewRouter(h *Handler, auth *AuthMiddleware) *mux.Router {
	r := mux.NewRouter()
	r.Use(jsonContentType)

	// Служебный эндпоинт проверки живости.
	r.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}).Methods(http.MethodGet)

	// Публичные маршруты.
	r.HandleFunc("/register", h.Register).Methods(http.MethodPost)
	r.HandleFunc("/login", h.Login).Methods(http.MethodPost)

	// Защищённые маршруты (требуют валидный JWT).
	api := r.NewRoute().Subrouter()
	api.Use(auth.Middleware)

	api.HandleFunc("/accounts", h.CreateAccount).Methods(http.MethodPost)
	api.HandleFunc("/accounts", h.ListAccounts).Methods(http.MethodGet)
	api.HandleFunc("/accounts/{id}/deposit", h.Deposit).Methods(http.MethodPost)
	api.HandleFunc("/accounts/{id}/withdraw", h.Withdraw).Methods(http.MethodPost)
	api.HandleFunc("/accounts/{id}/cards", h.ListCards).Methods(http.MethodGet)

	api.HandleFunc("/transfer", h.Transfer).Methods(http.MethodPost)
	api.HandleFunc("/cards", h.IssueCard).Methods(http.MethodPost)

	api.HandleFunc("/credits", h.IssueCredit).Methods(http.MethodPost)
	api.HandleFunc("/credits/{creditId}/schedule", h.CreditSchedule).Methods(http.MethodGet)

	api.HandleFunc("/accounts/{accountId}/predict", h.Predict).Methods(http.MethodGet)
	api.HandleFunc("/analytics", h.Analytics).Methods(http.MethodGet)
	api.HandleFunc("/cbr/rate", h.CBRRate).Methods(http.MethodGet)

	return r
}

func jsonContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		next.ServeHTTP(w, r)
	})
}
