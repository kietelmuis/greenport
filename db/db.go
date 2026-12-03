package db

import (
	"context"
	"database/sql"
	"log"

	"greenport/ent"
	"greenport/ent/migrate"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

func Connect(dsn string) *ent.Client {
	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		log.Fatalf("failed to open sqlite db: %v", err)
	}

	sqldb.SetMaxOpenConns(1)

	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, sqldb)))

	if err := client.Schema.Create(context.Background(), migrate.WithForeignKeys(false)); err != nil {
		log.Fatalf("failed to migrate db: %v", err)
	}

	return client
}
