package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"bajet/internal/features/users"
	"bajet/internal/platform/password"

	"golang.org/x/term"
)

const passwordStdinFlag = "password-stdin"

func userCommand(
	ctx context.Context,
	args []string,
	service *users.Service,
	stdout io.Writer,
) error {
	if len(args) == 0 {
		return errors.New("user: butuh subperintah add, passwd, atau list")
	}
	switch args[0] {
	case "add":
		return userAdd(ctx, args[1:], service, stdout)
	case "passwd":
		return userPasswd(ctx, args[1:], service, stdout)
	case "list":
		return userList(ctx, service, stdout)
	default:
		return fmt.Errorf("user: subperintah %q tidak dikenal", args[0])
	}
}

func userAdd(ctx context.Context, args []string, service *users.Service, stdout io.Writer) error {
	flags := flag.NewFlagSet("user add", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	username := flags.String("username", "", "nama pengguna")
	displayName := flags.String("display-name", "", "nama tampilan")
	admin := flags.Bool("admin", false, "jadikan admin")
	fromStdin := flags.Bool(passwordStdinFlag, false, "baca kata sandi dari stdin")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*username) == "" {
		return errors.New("user add: --username wajib")
	}
	secret, err := readPassword(*fromStdin)
	if err != nil {
		return err
	}
	created, err := service.Create(ctx, users.CreateInput{
		Username:    *username,
		DisplayName: *displayName,
		Password:    secret,
		IsAdmin:     *admin,
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s\t%s\n", created.Username, created.PublicID)
	return nil
}

func userPasswd(
	ctx context.Context,
	args []string,
	service *users.Service,
	stdout io.Writer,
) error {
	flags := flag.NewFlagSet("user passwd", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	username := flags.String("username", "", "nama pengguna")
	fromStdin := flags.Bool(passwordStdinFlag, false, "baca kata sandi dari stdin")
	if err := flags.Parse(args); err != nil {
		return err
	}
	trimmed := strings.TrimSpace(*username)
	if trimmed == "" {
		return errors.New("user passwd: --username wajib")
	}
	secret, err := readPassword(*fromStdin)
	if err != nil {
		return err
	}
	stored, err := service.Credentials(ctx, trimmed)
	if err != nil {
		return err
	}
	if err := service.SetPassword(ctx, stored.PublicID, secret); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s\tkata sandi diganti\n", stored.Username)
	return nil
}

func userList(ctx context.Context, service *users.Service, stdout io.Writer) error {
	items, err := service.List(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, "USERNAME\tNAMA\tADMIN\tAKTIF")
	for _, user := range items {
		fmt.Fprintf(
			stdout,
			"%s\t%s\t%s\t%s\n",
			user.Username,
			user.DisplayName,
			yesNo(user.IsAdmin),
			yesNo(user.IsActive),
		)
	}
	return nil
}

// readPassword never takes the secret from an argument: that would be visible in
// `ps` for the lifetime of the process.
func readPassword(fromStdin bool) (string, error) {
	if fromStdin {
		raw, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("baca kata sandi: %w", err)
		}
		return strings.TrimRight(string(raw), "\r\n"), nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", errors.New("stdin bukan terminal; pakai --password-stdin")
	}
	fmt.Fprint(os.Stderr, "Kata sandi: ")
	raw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("baca kata sandi: %w", err)
	}
	secret := string(raw)
	if err := password.Validate(secret); err != nil {
		return "", err
	}
	return secret, nil
}

func yesNo(value bool) string {
	if value {
		return "ya"
	}
	return "tidak"
}
