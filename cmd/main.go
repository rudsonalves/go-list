package main

import (
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"

	"github.com/rudsonalves/go-list/internal/bootstrap"

	authapp "github.com/rudsonalves/go-list/internal/auth/application"
	itemsapp "github.com/rudsonalves/go-list/internal/items/application"
	listsapp "github.com/rudsonalves/go-list/internal/lists/application"
	userapp "github.com/rudsonalves/go-list/internal/users/application"

	listsdomain "github.com/rudsonalves/go-list/internal/lists/domain"

	authinfra "github.com/rudsonalves/go-list/internal/auth/infrastructure"
	itemsinfra "github.com/rudsonalves/go-list/internal/items/infrastructure"
	listsinfra "github.com/rudsonalves/go-list/internal/lists/infrastructure"
	usersinfra "github.com/rudsonalves/go-list/internal/users/infrastructure"

	authtransport "github.com/rudsonalves/go-list/internal/auth/transport"
	itemstransport "github.com/rudsonalves/go-list/internal/items/transport"
	liststransport "github.com/rudsonalves/go-list/internal/lists/transport"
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

	passwordHasher := usersinfra.NewBcryptHasher(bcrypt.DefaultCost)

	tokenService, err := authinfra.NewTokenService(
		authinfra.TokenServiceConfig{
			Secret:    cfg.JWT.Secret,
			Issuer:    cfg.JWT.Issuer,
			Audience:  cfg.JWT.Audience,
			ClientIDs: cfg.JWT.ClientIDs,
			Lifetime:  cfg.JWT.AccessTTL,
		},
	)
	if err != nil {
		log.Fatalf("failed to initialize token service: %v", err)
	}

	userRepository := usersinfra.NewSQLUserRepository(db)
	refreshTokenRepository := authinfra.NewSQLRefreshTokenRepository(db)
	listRepository := listsinfra.NewSQLListRepository(db)
	membershipRepository := listsinfra.NewSQLMembershipRepository(db)
	itemRepository := itemsinfra.NewSQLItemRepository(db)

	authorizer := listsdomain.NewAuthorizer(membershipRepository)
	userService := userapp.NewService(userRepository, passwordHasher)
	refreshTokenService := authapp.NewRefreshTokenService(
		refreshTokenRepository,
		cfg.JWT.RefreshTTL,
	)
	authService := authapp.NewAuthService(
		userService,
		tokenService,
		refreshTokenService,
	)
	listService := listsapp.NewListService(listRepository, authorizer)
	itemService := itemsapp.NewItemService(itemRepository, authorizer)

	userHandler := usertransport.NewHandler(userService)
	authHandler := authtransport.NewHandler(authService)
	listHandler := liststransport.NewHandler(listService)
	itemHandler := itemstransport.NewHandler(itemService)
	authentication := authtransport.NewAuthentication(tokenService)

	handler := newMiddleware(
		cfg,
		userHandler,
		authHandler,
		authentication,
		listHandler,
		itemHandler,
	)

	server := newServer(cfg, handler)
	log.Printf("server initialized: addr=%s env=%s",
		server.Addr,
		cfg.Environment,
	)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server terminated with an error: %v", err)
	}
}
