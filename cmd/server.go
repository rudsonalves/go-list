package main

import (
	"net/http"

	"github.com/rudsonalves/go-list/internal/bootstrap"
	"github.com/rudsonalves/go-list/internal/shared/middleware"

	authtransport "github.com/rudsonalves/go-list/internal/auth/transport"
	usertransport "github.com/rudsonalves/go-list/internal/users/transport"
)

func newServer(cfg bootstrap.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:        cfg.Addr(),
		Handler:     handler,
		ReadTimeout: cfg.ReadTimeout,
	}
}

func newMiddleware(
	cfg bootstrap.Config,
	userHandler *usertransport.Handler,
	authHandler *authtransport.Handler,
) http.Handler {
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

	registerPublicRoutes(
		publicRoutes,
		userHandler,
		authHandler,
	)
	registerAuthenticatedRoutes(authenticatedRoutes)

	return middleware.Chain(mux, common...)
}
