package connection

import (
	"backend/internal/config"
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

func GetDatabase(conf config.Database) *sql.DB {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		conf.Host,
		conf.Port,
		conf.User,
		conf.Password,
		conf.Name,
		conf.SSLMode,
		conf.Tz,
	)
	db, err := sql.Open("postgres", dsn)

	if err != nil {
		log.Fatal("failed to open connection: ", err.Error())
	}

	db.SetMaxOpenConns(conf.MaxOpenConns)
	db.SetMaxIdleConns(conf.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(conf.ConnMaxLifetime) * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(conf.PingTimeout)*time.Second)
	defer cancel()
	err = db.PingContext(ctx)

	if err != nil {
		log.Fatal("failed to ping database: ", err.Error())
	}

	return db
}
