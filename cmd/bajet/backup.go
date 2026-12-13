package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"bajet/config"
	"bajet/internal/bootstrap"
	"bajet/internal/features/audit"
	"bajet/internal/features/backup"
	"bajet/internal/pkg/log"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/database"
)

func runBackup(args []string, stdout io.Writer) int {
	flags := flag.NewFlagSet("backup", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	out := flags.String("out", "", "direktori atau berkas arsip")
	online := flags.Bool("online", true, "ambil snapshot saat basis data berjalan")
	if err := flags.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "bajet backup: %v\n", err)
		return 2
	}
	if !*online {
		fmt.Fprintf(os.Stderr, "bajet backup: %v\n", backup.ErrUnsupportedMode)
		return 2
	}
	cfg := config.Load()
	db, err := database.OpenFile(cfg.DB.FilePath(cfg.App.DataDir), false)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bajet backup: buka basis data: %v\n", err)
		return 1
	}
	defer func() { _ = db.Close() }()

	recorder := audit.NewService(
		audit.NewSQLRepository(db.DB),
		log.NewWriter(os.Stderr, "error"),
		clock.System,
	)
	service := backup.NewService(backup.Options{
		DB:         db.DB,
		DBPath:     cfg.DB.FilePath(cfg.App.DataDir),
		DataDir:    cfg.App.DataDir,
		BackupsDir: cfg.App.DataDir + "/backups",
		Version:    bootstrap.Version(),
		Now:        clock.System,
		Recorder:   recorder,
	})
	file, err := service.WriteTo(context.Background(), *out, backup.Actor{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "bajet backup: %v\n", err)
		return 1
	}
	fmt.Fprintf(
		stdout,
		"%s\t%d bytes\t%s\n",
		file.Filename,
		file.SizeBytes,
		file.CreatedAt,
	)
	return 0
}

func runRestore(args []string, stdout io.Writer) int {
	flags := flag.NewFlagSet("restore", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	from := flags.String("from", "", "berkas arsip cadangan")
	dataDir := flags.String("data-dir", "", "direktori data tujuan")
	force := flags.Bool("force", false, "timpa direktori tujuan yang sudah berisi data")
	if err := flags.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "bajet restore: %v\n", err)
		return 2
	}
	if *from == "" {
		fmt.Fprintln(os.Stderr, "bajet restore: --from wajib")
		return 2
	}
	target := *dataDir
	if target == "" {
		target = config.DataDir()
	}
	service := backup.NewService(backup.Options{Now: clock.System})
	manifest, err := service.Restore(context.Background(), backup.RestoreOptions{
		From: *from, DataDir: target, Force: *force,
	})
	if err != nil {
		if errors.Is(err, backup.ErrSchemaNewer) {
			fmt.Fprintf(os.Stderr, "bajet restore: %v\n", err)
			return 8
		}
		fmt.Fprintf(os.Stderr, "bajet restore: %v\n", err)
		return 1
	}
	fmt.Fprintf(
		stdout,
		"dipulihkan ke %s\ntransactions=%d accounts=%d categories=%d imports=%d attachments=%d\n",
		target,
		manifest.Counts.Transactions,
		manifest.Counts.Accounts,
		manifest.Counts.Categories,
		manifest.Counts.Imports,
		manifest.Counts.Attachments,
	)
	return 0
}
