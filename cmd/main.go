package main

import (
	"context"
	"log"

	"ieat-backend/internal/config"
	"ieat-backend/internal/platform/postgres"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}

	defer pool.Close()

	log.Println("Database Connected")
	return nil
}
