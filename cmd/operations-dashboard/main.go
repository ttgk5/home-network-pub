package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ttgk5/home-network-pub/internal/dashboard"
)

func main() {
	port := envInt("PORT", 8080)
	scenario := strings.ToLower(strings.TrimSpace(os.Getenv("DEMO_SCENARIO")))
	failTarget := dashboard.WanTarget("")
	initial := dashboard.WanISPA

	switch scenario {
	case "fail-isp-a":
		failTarget = dashboard.WanISPA
		initial = dashboard.WanISPB
	case "fail-isp-b":
		failTarget = dashboard.WanISPB
	}

	addr := serverAddress(os.Getenv("BIND_ADDR"), port)
	server := &http.Server{
		Addr:              addr,
		Handler:           dashboard.NewServer(dashboard.NewMockWanSelector(initial, failTarget), scenario),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()

	log.Printf("Home Network Operations Dashboard listening on http://%s (scenario=%q)", addr, scenario)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func serverAddress(bindHost string, port int) string {
	bindHost = strings.TrimSpace(bindHost)
	if bindHost == "" {
		bindHost = "127.0.0.1"
	}
	return net.JoinHostPort(bindHost, strconv.Itoa(port))
}

func envInt(name string, fallback int) int {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 || value > 65535 {
		return fallback
	}
	return value
}
