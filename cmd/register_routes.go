package main

import (
	authtransport "github.com/rudsonalves/go-list/internal/auth/transport"
	itemstransport "github.com/rudsonalves/go-list/internal/items/transport"
	liststransport "github.com/rudsonalves/go-list/internal/lists/transport"
	httphandler "github.com/rudsonalves/go-list/internal/shared/http/handler"
	usertransport "github.com/rudsonalves/go-list/internal/users/transport"
)

func registerPublicRoutes(
	router routeRegister,
	userHandler *usertransport.Handler,
	authHandler *authtransport.Handler,
) {
	router.Handle(
		"POST /users",
		httphandler.Handle(userHandler.Register),
	)
	router.Handle(
		"POST /auth/login",
		httphandler.Handle(authHandler.Login),
	)
	router.Handle(
		"POST /auth/refresh",
		httphandler.Handle(authHandler.Refresh),
	)
	router.Handle(
		"POST /auth/logout",
		httphandler.Handle(authHandler.Logout),
	)
}

func registerProtected(
	router routeRegister,
	pattern string,
	handler httphandler.AppHandler,
	middlewares ...httphandler.AppMiddleware,
) {
	protected := httphandler.ChainApp(
		handler,
		middlewares...,
	)
	router.Handle(pattern, httphandler.Handle(protected))
}

func registerAuthenticatedRoutes(
	router routeRegister,
	authentication *authtransport.Authentication,
	listHandler *liststransport.Handler,
	itemHandler *itemstransport.Handler,
) {
	registerListRoutes(router, authentication, listHandler)
	registerItemRoutes(router, authentication, itemHandler)
}

func registerListRoutes(
	router routeRegister,
	authentication *authtransport.Authentication,
	handler *liststransport.Handler,
) {
	registerProtected(
		router,
		"GET /lists",
		handler.List,
		authentication.RequireUser,
	)
	registerProtected(
		router,
		"POST /lists",
		handler.Create,
		authentication.RequireUser,
	)
	registerProtected(
		router,
		"GET /lists/{id}",
		handler.Get,
		authentication.RequireUser,
	)
	registerProtected(
		router,
		"PATCH /lists/{id}",
		handler.Update,
		authentication.RequireUser,
	)
	registerProtected(
		router,
		"DELETE /lists/{id}",
		handler.Delete,
		authentication.RequireUser,
	)
}

func registerItemRoutes(
	router routeRegister,
	authentication *authtransport.Authentication,
	handler *itemstransport.Handler,
) {
	registerProtected(
		router,
		"POST /lists/{id}/items",
		handler.Create,
		authentication.RequireUser,
	)
	registerProtected(
		router,
		"PATCH /items/{id}",
		handler.Update,
		authentication.RequireUser,
	)
}
