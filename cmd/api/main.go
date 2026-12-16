package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	config "github.com/mateusosmarin/pos-go-expert-cloud-run/cmd/api/config"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/nominatim"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/viacep"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/weather"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/weatherapi"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	httpClient := &http.Client{}

	postalCodeProvider := viacep.NewClient(httpClient, cfg.ViaCEP.BaseURL)
	geocodingProvider := nominatim.NewClient(httpClient, cfg.Nominatim.BaseURL)
	weatherProvider := weatherapi.NewClient(httpClient, cfg.WeatherAPI.BaseURL, cfg.WeatherAPI.Key)

	service := weather.NewService(postalCodeProvider, geocodingProvider, weatherProvider)

	mux := http.NewServeMux()

	server := NewServer(service)
	server.RegisterRoutes(mux)

	httpServer := http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.HTTP.Port),
		Handler: mux,
	}

	go func() {
		slog.Info("starting http server", "port", cfg.HTTP.Port)
		if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("failed serving http", "err", err)
			os.Exit(1)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	<-ctx.Done()
	stop()

	slog.Info("shutting down http server")

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server", "err", err)
		os.Exit(1)
	}
}
