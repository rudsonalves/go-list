package main

import (
	"log"
	"net/http"
	"os"

	"github.com/rudsonalves/go-list/internal/bootstrap"
	"github.com/rudsonalves/go-list/internal/shared/middleware"
)

func newServer(cfg bootstrap.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:        cfg.Addr(),
		Handler:     handler,
		ReadTimeout: cfg.ReadTimeout,
	}
}

func newMiddleware(cfg bootstrap.Config) http.Handler {
	mux := http.NewServeMux()

	common := []middleware.Middleware{
		middleware.RequestID,
		middleware.Logging,
		middleware.Recover,
		middleware.CORS(cfg.AllowedOrigin),
	}

	protected := []middleware.Middleware{
		middleware.Auth,
	}

	publicRoutes := routeGroup{
		mux: mux,
	}

	authenticatedRoutes := routeGroup{
		mux:         mux,
		middlewares: protected,
	}

	registerPublicRoutes(publicRoutes)
	registerAuthenticatedRoutes(authenticatedRoutes)

	return middleware.Chain(mux, common...)
}

func main() {
	options, err := bootstrap.ParseOptions(os.Args[1:])
	if err != nil {
		log.Fatalf("invalid flags: %v", err)
	}

	if options.Debug {
		log.Println("debug mode enabled")
	}

	cfg, err := bootstrap.LoadConfig(options)
	if err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}

	handler := newMiddleware(cfg)

	server := newServer(cfg, handler)
	log.Printf("server initialized: addr=%s env=%s",
		server.Addr,
		cfg.Environment,
	)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server terminated with an error: %v", err)
	}
}
