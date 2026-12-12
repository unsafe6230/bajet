// Command migrate applies goose migrations to the configured SQLite database.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"bajet/config"
	"bajet/internal/platform/database"
)

func main() {
	directory := flag.String("dir", ".", "migration directory inside the embedded filesystem")
	flag.Parse()

	command := "up"
	if flag.NArg() > 0 {
		command = flag.Arg(0)
	}
	_ = directory

	cfg := config.Load()
	path := cfg.DB.FilePath(cfg.App.DataDir)
	db, err := database.OpenFile(path, false)
	if err != nil {
		fail(err)
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	switch command {
	case "up":
		err = db.Migrate(ctx)
	case "down":
		err = db.Down(ctx)
	case "status":
		err = db.Status(ctx)
	default:
		fail(fmt.Errorf("unknown migrate command %q (up, down, status)", command))
	}
	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
	os.Exit(1)
}
