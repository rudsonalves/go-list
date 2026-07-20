package main

import (
	"log"
	"os"

	"github.com/rudsonalves/go-list/internal/bootstrap"
	"golang.org/x/crypto/bcrypt"

	userapp "github.com/rudsonalves/go-list/internal/users/application"
	usersinfra "github.com/rudsonalves/go-list/internal/users/infrastructure"
	usertransport "github.com/rudsonalves/go-list/internal/users/transport"
)

func main() {
	options, err := bootstrap.ParseOptions(os.Args[1:])
	if err != nil {
		log.Fatalf("invalid flags: %v", err)
	}

	cfg, err := bootstrap.LoadConfig(options)
	if err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}

	db, err := openDatabase(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if cfg.Debug {
		log.Println("debug mode enabled")
	}

	userRepository := usersinfra.NewSQLUserRepository(db)
	passwordHasher := usersinfra.NewBcryptHasher(bcrypt.DefaultCost)
	userService := userapp.NewService(
		userRepository,
		passwordHasher,
	)
	userHandler := usertransport.NewHandler(userService)

	handler := newMiddleware(cfg, userHandler)
	server := newServer(cfg, handler)
	log.Printf("server initialized: addr=%s env=%s",
		server.Addr,
		cfg.Environment,
	)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server terminated with an error: %v", err)
	}
}
