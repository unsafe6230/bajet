package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"bajet/config"
	"bajet/internal/bootstrap"
	"bajet/internal/features/export"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/database"
)

func runExport(args []string, stdout io.Writer) int {
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	budget := flags.String("budget", "", "public id atau nama anggaran")
	format := flags.String("format", "json", "csv atau json")
	out := flags.String("out", "-", "berkas tujuan atau - untuk stdout")
	if err := flags.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "bajet export: %v\n", err)
		return 2
	}
	if *budget == "" {
		fmt.Fprintln(os.Stderr, "bajet export: --budget wajib")
		return 2
	}
	if *format != string(export.FormatCSV) && *format != string(export.FormatJSON) {
		fmt.Fprintf(os.Stderr, "bajet export: %v\n", export.ErrFormat)
		return 2
	}
	cfg := config.Load()
	path := cfg.DB.FilePath(cfg.App.DataDir)
	if _, err := os.Stat(path); err != nil {
		fmt.Fprintf(os.Stderr, "bajet export: basis data tidak ditemukan: %v\n", err)
		return 1
	}
	db, err := database.OpenFile(path, false)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bajet export: buka basis data: %v\n", err)
		return 1
	}
	defer func() { _ = db.Close() }()
	service := export.NewService(db.DB, bootstrap.Version(), clock.System)
	if err := writeExport(
		context.Background(),
		service,
		*budget,
		*format,
		*out,
		stdout,
	); err != nil {
		fmt.Fprintf(os.Stderr, "bajet export: %v\n", err)
		return 1
	}
	return 0
}

func writeExport(
	ctx context.Context,
	service *export.Service,
	budget, format, out string,
	stdout io.Writer,
) error {
	if out == "-" {
		return exportTo(ctx, service, budget, format, stdout)
	}
	temp := out + ".tmp"
	handle, err := os.Create(temp)
	if err != nil {
		return fmt.Errorf("buat berkas: %w", err)
	}
	if err := exportTo(ctx, service, budget, format, handle); err != nil {
		_ = handle.Close()
		_ = os.Remove(temp)
		return err
	}
	if err := handle.Close(); err != nil {
		_ = os.Remove(temp)
		return fmt.Errorf("tutup berkas: %w", err)
	}
	if err := os.Rename(temp, out); err != nil {
		_ = os.Remove(temp)
		return fmt.Errorf("pasang berkas: %w", err)
	}
	return nil
}

func exportTo(
	ctx context.Context,
	service *export.Service,
	budget, format string,
	writer io.Writer,
) error {
	if format == string(export.FormatCSV) {
		return service.WriteCSV(ctx, budget, writer)
	}
	return service.WriteJSON(ctx, budget, writer)
}
