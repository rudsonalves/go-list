package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	err := run(ctx, os.Args[1:])
	stop()

	if err != nil {
		log.Printf("application terminated: %v", err)
		os.Exit(1)
	}
}

func run(
	ctx context.Context,
	args []string,
) error {
	options, err := bootstrap.ParseOptions(args)
	if err != nil {
		return fmt.Errorf("invalid flags: %w", err)
	}

	cfg, err := bootstrap.LoadConfig(options)
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	return runConfigured(ctx, cfg)
}

var buildServer = func(cfg bootstrap.Config, handler http.Handler) httpServer {
	return newServer(cfg, handler)
}

func runConfigured(ctx context.Context, cfg bootstrap.Config) error {

	db, err := openDatabase(cfg.Database)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("failed to close database: %v", err)
		}
	}()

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
		return fmt.Errorf("initialize token service: %w", err)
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

	server := buildServer(cfg, handler)
	log.Printf("server initialized: addr=%s env=%s",
		cfg.Addr(),
		cfg.Environment,
	)

	return serve(
		ctx,
		server,
		cfg.ShutdownTimeout,
	)
}

type httpServer interface {
	ListenAndServe() error
	Shutdown(context.Context) error
	Close() error
}

func serve(
	ctx context.Context,
	server httpServer,
	shutdownTimeout time.Duration,
) error {
	errorsCh := make(chan error, 1)

	go func() {
		errorsCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errorsCh:
		return normalizeServeError(err)
	case <-ctx.Done():
	}

	log.Println("shutdown initiated")

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		shutdownTimeout,
	)
	defer cancel()

	shutdownErr := server.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		log.Printf(
			"graceful shutdown failed; forcing server close: %v",
			shutdownErr,
		)

		closeErr := server.Close()
		serveErr := <-errorsCh

		return errors.Join(
			fmt.Errorf(
				"shutdown HTTP server: %w",
				shutdownErr,
			),
			normalizeCloseError(closeErr),
			normalizeServeError(serveErr),
		)
	}

	serveErr := normalizeServeError(<-errorsCh)
	if serveErr != nil {
		return serveErr
	}

	log.Println("shutdown completed")
	return nil
}

func normalizeServeError(err error) error {
	if err == nil || errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return fmt.Errorf("serve HTTP: %w", err)
}

func normalizeCloseError(err error) error {
	if err == nil || errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return fmt.Errorf("close HTTP server: %w", err)
}
