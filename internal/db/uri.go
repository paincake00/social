package db

import (
	"fmt"
	"github.com/paincake00/social/internal/env"
)

func GetUriDB() string {
	schema := env.GetString("DB_DRIVER", "postgres")
	user := env.GetString("POSTGRES_USER", "postgres")
	password := env.GetString("POSTGRES_PASSWORD", "postgres")
	localhost := env.GetString("POSTGRES_HOST", "localhost")
	port := env.GetString("POSTGRES_PORT", "5432")
	dbName := env.GetString("POSTGRES_DB", "some-db-name")

	return fmt.Sprintf("%s://%s:%s@%s:%s/%s?sslmode=disable", schema, user, password, localhost, port, dbName)
}
