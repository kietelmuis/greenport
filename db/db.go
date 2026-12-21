package db

import (
	"log"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	_ "modernc.org/sqlite"
)

func Connect(dataSource string) *gorm.DB {
	database, err := gorm.Open(sqlite.New(sqlite.Config{DriverName: "sqlite", DSN: dataSource}), &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Silent),
		NowFunc:                                  func() time.Time { return time.Now().UTC() },
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatalf("failed to open sqlite db: %v", err)
	}

	connection, err := database.DB()
	if err != nil {
		log.Fatalf("failed to open sqlite db: %v", err)
	}

	connection.SetMaxOpenConns(1)

	// Sessions used to belong to per-organizer editors.
	if database.Migrator().HasColumn("sessions", "editor_id") {
		_ = database.Migrator().DropTable("sessions")
	}

	_ = database.Migrator().DropTable("page_editors")

	// In one transaction, so the seed script never sees a half-created schema.
	err = database.Transaction(func(transaction *gorm.DB) error {
		return transaction.AutoMigrate(
			&Organizer{}, &TargetGroup{}, &SubTargetGroup{}, &Theme{}, &FormatType{},
			&DurationBucket{}, &Activity{}, &Session{}, &Proposal{},
		)
	})
	if err != nil {
		log.Fatalf("failed to set up db: %v", err)
	}

	return database
}
