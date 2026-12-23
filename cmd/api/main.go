package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/01010100T/phogo.git/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("pgx", cfg.DatabaseDSN())
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("connect database: %v", err)
	}
	log.Print("database connected")

	address := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("server running at http://localhost%s", address)
}