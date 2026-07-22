package main

import (
	authtransport "github.com/rudsonalves/go-list/internal/auth/transport"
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

func registerAuthenticatedRoutes(router routeRegister) {
	registerUserRoutes(router)
	registerListRoutes(router)
	registerItemRoutes(router)
	// registerTestsRoutes(router)
}

func registerUserRoutes(router routeRegister) {
	router.Handle("GET /users", httphandler.Handle(listUsers))
	router.Handle("GET /users/{id}", httphandler.Handle(getUser))
	router.Handle("PUT /users/{id}", httphandler.Handle(updateUser))
	router.Handle("DELETE /users/{id}", httphandler.Handle(deleteUser))
}

func registerListRoutes(router routeRegister) {
	router.Handle("GET /lists", httphandler.Handle(listLists))
	router.Handle("POST /lists", httphandler.Handle(createList))
	router.Handle("GET /lists/{id}", httphandler.Handle(getList))
	router.Handle("PUT /lists/{id}", httphandler.Handle(updateList))
	router.Handle("DELETE /lists/{id}", httphandler.Handle(deleteList))
}

func registerItemRoutes(router routeRegister) {
	router.Handle("POST /lists/{id}/items", httphandler.Handle(createItem))
	router.Handle("GET /items/{id}", httphandler.Handle(getItem))
	router.Handle("PATCH /items/{id}", httphandler.Handle(updateItem))
	router.Handle("DELETE /items/{id}", httphandler.Handle(deleteItem))
}

// func registerTestsRoutes(router routeRegister) {
// 	router.Handle("/debug/panic", httphandler.Handle(simulatePanic))
// }
