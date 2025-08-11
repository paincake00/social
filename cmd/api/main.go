package main

import (
	_ "github.com/joho/godotenv/autoload"
	"github.com/paincake00/social/internal/env"
	"github.com/paincake00/social/internal/store"
	"log"
)

func main() {
	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
		db: dbConfig{
			addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost/socialnetwork?sslmode=disable"),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
	}

	theStore := store.NewStorage(nil)

	app := &application{
		config: cfg,
		store:  theStore,
	}
	mux := app.mount()

	log.Fatal(app.run(mux))
}
