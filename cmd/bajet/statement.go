package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	estatement "bajet/internal/features/import"
	"bajet/internal/features/import/parsers"
	"bajet/internal/platform/pdfx"
	"bajet/internal/platform/scanpipe"
)

const statementUsage = "bajet statement parse <file.pdf> [--password=...] [--bank=bca]"

// Exit codes are the contract a script reads: the message names the code too,
// because a number alone does not say what to do next.
const (
	exitStatementUsage     = 2
	exitStatementPassword  = 3
	exitStatementIncorrect = 4
	exitStatementUnknown   = 5
	exitStatementAmbiguous = 6
	exitStatementParse     = 7
	exitStatementBalance   = 8
)

func runStatement(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "parse" {
		fmt.Fprintf(stderr, "bajet statement: usage: %s\n", statementUsage)
		return exitStatementUsage
	}
	options, err := parseStatementArgs(args[1:])
	if err != nil {
		fmt.Fprintf(stderr, "bajet statement: usage: %v\n%s\n", err, statementUsage)
		return exitStatementUsage
	}
	data, err := os.ReadFile(options.path)
	if err != nil {
		fmt.Fprintf(stderr, "bajet statement: read_failed: %v\n", err)
		return exitStatementParse
	}
	statement, code, err := parseStatementFile(data, options)
	if err != nil {
		fmt.Fprintf(stderr, "bajet statement: %s: %v\n", code, err)
		return exitCodeFor(code)
	}
	raw, err := json.MarshalIndent(statement, "", "  ")
	if err != nil {
		fmt.Fprintf(stderr, "bajet statement: encode_failed: %v\n", err)
		return exitStatementParse
	}
	fmt.Fprintln(stdout, string(raw))
	return 0
}

type statementOptions struct {
	path     string
	password string
	bank     string
}

func parseStatementArgs(args []string) (statementOptions, error) {
	var options statementOptions
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--password" || arg == "--bank":
			if index+1 >= len(args) {
				return options, fmt.Errorf("%s needs a value", arg)
			}
			index++
			if arg == "--password" {
				options.password = args[index]
				continue
			}
			options.bank = args[index]
		case strings.HasPrefix(arg, "--password="):
			options.password = strings.TrimPrefix(arg, "--password=")
		case strings.HasPrefix(arg, "--bank="):
			options.bank = strings.TrimPrefix(arg, "--bank=")
		case strings.HasPrefix(arg, "-"):
			return options, fmt.Errorf("unknown flag %s", arg)
		default:
			if options.path != "" {
				return options, fmt.Errorf("only one file at a time")
			}
			options.path = arg
		}
	}
	if options.path == "" {
		return options, errors.New("missing file")
	}
	return options, nil
}

func parseStatementFile(
	data []byte,
	options statementOptions,
) (estatement.Statement, string, error) {
	extraction, err := pdfx.ExtractBytes(data, options.password, 2.0)
	if err != nil {
		switch {
		case errors.Is(err, pdfx.ErrPasswordRequired):
			return estatement.Statement{}, "password_required", err
		case errors.Is(err, pdfx.ErrPasswordIncorrect):
			return estatement.Statement{}, "password_incorrect", err
		case errors.Is(err, pdfx.ErrNotInstalled):
			return estatement.Statement{}, "pdf_reader_missing", err
		}
		return estatement.Statement{}, "extract_failed", err
	}
	bank := options.bank
	if bank == "" {
		bank, _, err = parsers.Detect(pdfx.FirstPageText(extraction.Result))
		if err != nil {
			return estatement.Statement{}, classifyDetection(err), err
		}
	}
	info, err := os.Stat(options.path)
	size := int64(0)
	if err == nil {
		size = info.Size()
	}
	input := scanpipe.Input{ID: "", Filename: options.path, Size: size}
	statement, err := parsers.Parse(bank, parsers.Text(extraction, input), input)
	if err != nil {
		return estatement.Statement{}, "parse_failed", err
	}
	if err := statement.Validate(); err != nil {
		return estatement.Statement{}, "balance_mismatch", err
	}
	return statement, "", nil
}

func classifyDetection(err error) string {
	if errors.Is(err, parsers.ErrAmbiguousBank) {
		return "ambiguous_bank"
	}
	return "unknown_bank"
}

func exitCodeFor(code string) int {
	switch code {
	case "password_required":
		return exitStatementPassword
	case "password_incorrect":
		return exitStatementIncorrect
	case "unknown_bank":
		return exitStatementUnknown
	case "ambiguous_bank":
		return exitStatementAmbiguous
	case "balance_mismatch":
		return exitStatementBalance
	}
	return exitStatementParse
}
