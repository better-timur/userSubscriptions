package migrations

import (
	"database/sql"
	"embed"
	"github.com/pressly/goose/v3"
)

//go:embed sql/*.sql
var fs embed.FS

const dir = "sql"

func setup() {
	goose.SetBaseFS(fs)
}

func Up(db *sql.DB) error {
	setup()
	return goose.Up(db, dir)
}

func Down(db *sql.DB) error {
	setup()
	return goose.Down(db, dir)
}

func Status(db *sql.DB) error {
	setup()
	return goose.Status(db, dir)
}

func Version(db *sql.DB) (int64, error) {
	setup()
	return goose.GetDBVersion(db)
}
