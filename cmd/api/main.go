package main

import (
	"context"
	"log"

	"github.com/StepanK17/geo-alerts-service/internal/app"
	"github.com/StepanK17/geo-alerts-service/internal/config"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	application := app.New(cfg)

	ctx := context.Background()
	if err := application.Run(ctx); err != nil {
		log.Fatalf("application error: %v", err)
	}
}
