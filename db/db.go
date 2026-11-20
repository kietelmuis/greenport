package db

import (
	"context"
	"database/sql"
	"log"

	"greenport/activity"
	"greenport/auth"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
)

func Connect(dsn string) *bun.DB {
	sqldb, err := sql.Open(sqliteshim.ShimName, dsn)
	if err != nil {
		log.Fatalf("failed to open sqlite db: %v", err)
	}

	sqldb.SetMaxOpenConns(1)

	db := bun.NewDB(sqldb, sqlitedialect.New())

	if err := migrate(context.Background(), db); err != nil {
		log.Fatalf("failed to migrate db: %v", err)
	}

	return db
}

func migrate(ctx context.Context, db *bun.DB) error {
	models := []any{
		(*activity.Organizer)(nil),
		(*activity.TargetGroup)(nil),
		(*activity.SubTargetGroup)(nil),
		(*activity.Theme)(nil),
		(*activity.FormatType)(nil),
		(*activity.DurationBucket)(nil),
		(*activity.Activity)(nil),
		(*auth.PageEditor)(nil),
		(*auth.Session)(nil),
	}

	for _, model := range models {
		if _, err := db.NewCreateTable().
			Model(model).
			IfNotExists().
			Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}
