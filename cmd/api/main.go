package main

import (
	_ "github.com/joho/godotenv/autoload"
	"github.com/paincake00/social/internal/db"
	"github.com/paincake00/social/internal/env"
	"github.com/paincake00/social/internal/store"
	"log"
)

func main() {
	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
		db: dbConfig{
			addr:         db.GetUriDB(),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
	}

	database, err := db.New(
		cfg.db.addr,
		cfg.db.maxOpenConns,
		cfg.db.maxIdleConns,
		cfg.db.maxIdleTime,
	)
	if err != nil {
		log.Panic(err)
	}
	defer database.Close()
	log.Println("database connected")

	theStore := store.NewStorage(database)

	app := &application{
		config: cfg,
		store:  theStore,
	}
	mux := app.mount()

	log.Fatal(app.run(mux))
}
