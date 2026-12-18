// Command migrate runs goose commands against MIGRATE_DATABASE_URL (the schema
// owner; falls back to DATABASE_URL) using the embedded migrations. Usage: migrate [up|down|status|redo|reset|version]
package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/terrareality/terrareality/services/api/internal/jobs"
	"github.com/terrareality/terrareality/services/api/internal/platform/config"
	"github.com/terrareality/terrareality/services/api/internal/platform/db"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fail(err)
	}
	cmd := "up"
	var args []string
	if len(os.Args) > 1 {
		cmd, args = os.Args[1], os.Args[2:]
	}
	sqlDB, err := sql.Open("pgx", cfg.MigrateDatabaseURL)
	if err != nil {
		fail(err)
	}
	defer sqlDB.Close()
	ctx := context.Background()
	if err := db.MigrateCmd(ctx, sqlDB, cmd, args...); err != nil {
		fail(err)
	}
	if cmd == "up" {
		pool, err := db.Open(ctx, cfg.MigrateDatabaseURL)
		if err != nil {
			fail(err)
		}
		defer pool.Close()
		// The platform kit keeps its own schema version table. The runtime role cannot
		// create it, and terractl on a deployed stack runs as that role: without this
		// every terractl command that checks the schema failed there.
		if err := db.Migrate(ctx, pool); err != nil {
			fail(err)
		}
		if err := jobs.MigrateRiver(ctx, pool); err != nil {
			fail(err)
		}
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "migrate:", err)
	os.Exit(1)
}
