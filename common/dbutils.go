package common

import (
	"context"
	"log"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	dbPool *pgxpool.Pool
	once   sync.Once
)

func GetDBConnection() (*pgxpool.Pool, bool) {

	once.Do(func() {

		dbUrl := os.Getenv("DB_URL")

		if dbUrl == "" {
			dbUrl = Config.ConnectionString
		}

		if dbUrl == "" {
			log.Println("DB URL is empty")
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		//PARSE CONFIG INSTEAD OF DIRECT NEW
		config, err := pgxpool.ParseConfig(dbUrl)
		if err != nil {
			log.Println("Failed to parse DB config:", err)
			return
		}

		//THE IMPORTANT FIX
		config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

		// (optional alternative fix)
		// config.ConnConfig.StatementCacheCapacity = 0

		dbPool, err = pgxpool.NewWithConfig(ctx, config)
		if err != nil {
			log.Println("Database connection failed:", err)
			return
		}

		err = dbPool.Ping(ctx)
		if err != nil {
			log.Println("Database ping failed:", err)
			dbPool = nil
		}
	})

	if dbPool == nil {
		return nil, false
	}

	return dbPool, true
}
