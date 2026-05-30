package main

import (
	"fmt"
	"log"

	"github.com/react-go-mvp/backend/internal/config"
	"github.com/react-go-mvp/backend/internal/database"
	"github.com/react-go-mvp/backend/internal/router"
)

func main() {
	cfg := config.Load()

	log.Println("Connecting to database...")
	if err := database.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	log.Println("Database connected and migrated successfully")

	e := router.Setup(cfg)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s...", addr)
	if err := e.Start(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
