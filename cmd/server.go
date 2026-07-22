package main

import (
	"net/http"

	"github.com/rudsonalves/go-list/internal/bootstrap"
	itemstransport "github.com/rudsonalves/go-list/internal/items/transport"
	liststransport "github.com/rudsonalves/go-list/internal/lists/transport"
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
	authentication *authtransport.Authentication,
	listHandler *liststransport.Handler,
	itemHandler *itemstransport.Handler,
) http.Handler {
	mux := http.NewServeMux()

	common := []middleware.Middleware{
		middleware.RequestID,
		middleware.Logging,
		middleware.Recover,
		middleware.CORS(cfg.AllowedOrigin),
	}

	routes := routeGroup{mux: mux}
	registerPublicRoutes(
		routes,
		userHandler,
		authHandler,
	)
	registerAuthenticatedRoutes(
		routes,
		authentication,
		listHandler,
		itemHandler,
	)

	return middleware.Chain(mux, common...)
}
