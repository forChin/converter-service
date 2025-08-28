package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"

	"github.com/project/converter-service/internal/auth"
	"github.com/project/converter-service/internal/config"
	"github.com/project/converter-service/internal/handler"
	"github.com/project/converter-service/internal/middleware"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	authCfg := auth.Config{
		ClientID:     cfg.KeycloakClientID,
		ClientSecret: cfg.KeycloakClientSecret,
		BaseURL:      cfg.KeycloakURL,
		Realm:        cfg.KeycloakRealm,
	}
	authClient, err := auth.New(context.Background(), &authCfg)
	if err != nil {
		log.Fatalf("failed to create auth client: %v", err)
	}

	app := fiber.New()
	app.Use(middleware.ErrorHandler())
	app.Use(auth.NewAuthMiddleware(authClient))
	app.Post("/convert", handler.Convert)

	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("failed to load config: %v\n", err)
	}
}
