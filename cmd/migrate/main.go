package main

import (
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/better-timur/userSubscriptions/internal/config"
	"github.com/better-timur/userSubscriptions/internal/migrations"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))
	slog.SetDefault(logger)

	if len(os.Args) < 2 {
		fmt.Println("usage: migrate [up|down|status|version]")
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("pgx", cfg.DB.DSN)
	if err != nil {
		slog.Error("unable to open db connection", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	switch os.Args[1] {
	case "up":
		err = migrations.Up(db)
	case "down":
		err = migrations.Down(db)
	case "status":
		err = migrations.Status(db)
	case "version":
		var v int64
		v, err = migrations.Version(db)
		if err == nil {
			fmt.Println(v)
		}
	default:
		slog.Error("unknown command", "command", os.Args[1])
		os.Exit(1)
	}

	if err != nil {
		slog.Error("migration command error", "error", err)
		os.Exit(1)
	}
}
