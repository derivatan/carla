package http

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"encoding/json"

	"github.com/derivatan/carla/internal/config"
	"github.com/derivatan/carla/internal/handler"
	"github.com/derivatan/carla/internal/model"
	"github.com/derivatan/carla/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

type hdl struct {
	service service.Service
	router  chi.Router
	port    string
}

func New(config *config.Http, service service.Service) handler.Handler {
	h := &hdl{
		service: service,
		port:    config.Port,
	}

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Get("/", h.index)

	router.Route("/v1", func(router chi.Router) {
		router.Get("/vehicles", h.vehicles)
		router.Get("/vehicles/stats", h.vehicleStats)
		router.Get("/vehicles/price-series", h.vehiclePriceSeries)
		router.Get("/vehicles/{vehicleID}/orders", h.vehicleOrders)
	})

	h.router = router
	return h
}

func (h *hdl) Start() error {
	return http.ListenAndServe(":"+h.port, h.router)
}

func (s *hdl) index(writer http.ResponseWriter, request *http.Request) {
	s.SuccessResponse(writer, http.StatusOK, "Carla API")
}

type vehiclesResponse struct {
	Items    []model.Vehicle `json:"items"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
}

func (s *hdl) vehicles(writer http.ResponseWriter, request *http.Request) {
	params := request.URL.Query()

	page := atoiDefault(params.Get("page"), 1)
	if page < 1 {
		page = 1
	}
	pageSize := atoiDefault(params.Get("pageSize"), defaultPageSize)
	if pageSize < 1 {
		pageSize = defaultPageSize
	} else if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	query := model.VehicleQuery{
		Search:   params.Get("search"),
		DateFrom: parseDate(params.Get("dateFrom")),
		DateTo:   parseDate(params.Get("dateTo")),
		Sort:     params.Get("sort"),
		Desc:     strings.EqualFold(params.Get("order"), "desc"),
		Page:     page,
		PageSize: pageSize,
	}

	vehicles, total, err := s.service.Vehicles(request.Context(), query)
	if err != nil {
		s.ErrorResponse(writer, http.StatusInternalServerError, nil)
		return
	}

	s.SuccessResponse(writer, http.StatusOK, vehiclesResponse{
		Items:    vehicles,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (s *hdl) vehicleStats(writer http.ResponseWriter, request *http.Request) {
	params := request.URL.Query()
	query := model.VehicleQuery{
		Search:   params.Get("search"),
		DateFrom: parseDate(params.Get("dateFrom")),
		DateTo:   parseDate(params.Get("dateTo")),
	}

	stats, err := s.service.VehicleStats(request.Context(), query)
	if err != nil {
		s.ErrorResponse(writer, http.StatusInternalServerError, nil)
		return
	}

	s.SuccessResponse(writer, http.StatusOK, stats)
}

func (s *hdl) vehiclePriceSeries(writer http.ResponseWriter, request *http.Request) {
	params := request.URL.Query()
	query := model.VehicleQuery{
		Search:   params.Get("search"),
		DateFrom: parseDate(params.Get("dateFrom")),
		DateTo:   parseDate(params.Get("dateTo")),
	}

	series, err := s.service.VehiclePriceSeries(request.Context(), query)
	if err != nil {
		s.ErrorResponse(writer, http.StatusInternalServerError, nil)
		return
	}

	s.SuccessResponse(writer, http.StatusOK, series)
}

func atoiDefault(s string, def int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}

// parseDate parses a YYYY-MM-DD date, returning nil for empty or invalid input.
func parseDate(s string) *time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil
	}
	return &t
}

func (s *hdl) vehicleOrders(writer http.ResponseWriter, request *http.Request) {
	vehicleID := chi.URLParam(request, "vehicleID")
	if vehicleID == "" {
		s.ErrorResponse(writer, http.StatusBadRequest, nil)
		return
	}

	orders, err := s.service.OrdersByVehicle(request.Context(), vehicleID)
	if err != nil {
		s.ErrorResponse(writer, http.StatusInternalServerError, nil)
		return
	}

	s.SuccessResponse(writer, http.StatusOK, orders)
}

type successBody struct {
	Data any `json:"data"`
}

// errorBody is the JSON envelope returned for failed requests.
type errorBody struct {
	Error string `json:"error"`
}

// SuccessResponse writes data as a JSON envelope with the given status code.
func (s *hdl) SuccessResponse(writer http.ResponseWriter, status int, data any) {
	writeJSON(writer, status, successBody{Data: data})
}

// ErrorResponse writes err as a JSON envelope with the given status code. When
// err is nil it falls back to the standard text for the status code.
func (s *hdl) ErrorResponse(writer http.ResponseWriter, status int, err error) {
	message := http.StatusText(status)
	if err != nil {
		message = err.Error()
	}
	writeJSON(writer, status, errorBody{Error: message})
}

func writeJSON(writer http.ResponseWriter, status int, body any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	// If encoding fails the status/headers are already sent, so there is
	// nothing useful left to do but stop writing.
	_ = json.NewEncoder(writer).Encode(body)
}
