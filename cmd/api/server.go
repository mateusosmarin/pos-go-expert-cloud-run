package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/weather"
)

type Server struct {
	service WeatherService
}

type WeatherService interface {
	WeatherByPostalCode(ctx context.Context, postalCode location.PostalCode) (weather.Weather, error)
}

func NewServer(service WeatherService) *Server {
	return &Server{
		service: service,
	}
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/weather/{postalCode}", s.GetWeatherByPostalCode)
}

func (s *Server) GetWeatherByPostalCode(w http.ResponseWriter, r *http.Request) {
	postalCode, err := location.NewPostalCode(r.PathValue("postalCode"))
	if err != nil {
		if errors.Is(err, location.ErrInvalidPostalCode) {
			renderProblem(w, Problem{
				Title:  "Invalid postal code",
				Status: http.StatusUnprocessableEntity,
			})
			return
		}

		renderProblem(w, Problem{
			Title:  "Internal server error",
			Status: http.StatusInternalServerError,
		})
		return
	}

	weather, err := s.service.WeatherByPostalCode(r.Context(), postalCode)
	if err != nil {
		if errors.Is(err, location.ErrPostalCodeNotFound) {
			renderProblem(w, Problem{
				Title:  "Postal code not found",
				Status: http.StatusNotFound,
			})
			return
		}

		slog.ErrorContext(r.Context(), "failed to get weather for postal code", "err", err, "postal_code", postalCode)

		renderProblem(w, Problem{
			Title:  "Internal server error",
			Status: http.StatusInternalServerError,
		})
		return
	}

	renderJSON(w, http.StatusOK, WeatherResponse{
		Celsius:    weather.Temperature.Celsius(),
		Fahrenheit: weather.Temperature.Fahrenheit(),
		Kelvin:     weather.Temperature.Kelvin(),
	})
}

func renderJSON(w http.ResponseWriter, statusCode int, v any) {
	render(w, "application/json; charset=utf-8", statusCode, v)
}

func renderProblem(w http.ResponseWriter, problem Problem) {
	render(w, "application/problem+json; charset=utf-8", problem.Status, problem)
}

func render(w http.ResponseWriter, contentType string, statusCode int, v any) {
	w.Header().Add("Content-Type", contentType)
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(v)
}

type Problem struct {
	Title  string `json:"title"`
	Status int    `json:"status"`
}

type WeatherResponse struct {
	Celsius    float64 `json:"temp_C"`
	Fahrenheit float64 `json:"temp_F"`
	Kelvin     float64 `json:"temp_K"`
}
