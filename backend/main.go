package main

import (
	"backend/internal/app"
	"backend/internal/config"
	"backend/internal/connection"
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"
)

const shutdownTimeout = 15 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cnf, err := config.Load()
	if err != nil {
		return err
	}
	if err := cnf.Validate(); err != nil {
		return err
	}
	db, err := connection.Open(cnf.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	server, err := app.New(cnf, db)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	log.Printf("starting Gudangin WMS env=%s host=%s port=%s db_host=%s db_name=%s cors_origins=%s",
		cnf.App.Env, cnf.Server.Host, cnf.Server.Port, cnf.Database.Host, cnf.Database.Name, cnf.CORS.AllowOrigins)
	stopped := make(chan error, 1)
	go func() { stopped <- server.Listen(cnf.Server.Host + ":" + cnf.Server.Port) }()

	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		// Let running transactions finish before the database closes.
		log.Print("shutting down")
		return server.ShutdownWithTimeout(shutdownTimeout)
	}
}
