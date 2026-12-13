package estatement

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

func TestMinorFromFloatUsesDecimalText(t *testing.T) {
	cases := []struct {
		name string
		run  func() (int64, error)
		want int64
	}{
		{"sum of tenths", func() (int64, error) { return MinorFromFloat(0.1 + 0.2) }, 30},
		{"negative half", func() (int64, error) { return MinorFromFloat(-125000.5) }, -12500050},
		{"whole rupiah", func() (int64, error) { return MinorFromFloat(1250000) }, 125000000},
		{"zero", func() (int64, error) { return MinorFromFloat(0) }, 0},
		{"one cent", func() (int64, error) { return MinorFromFloat(0.01) }, 1},
		{"bank balance", func() (int64, error) { return MinorFromFloat(18781426.47) }, 1878142647},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.run()
			if err != nil {
				t.Fatalf("%s: %v", test.name, err)
			}
			if got != test.want {
				t.Errorf("%s = %d, want %d", test.name, got, test.want)
			}
		})
	}
}

func TestMinorFromFloatRejectsOutOfRange(t *testing.T) {
	cases := []struct {
		name string
		run  func() (int64, error)
	}{
		{"limit", func() (int64, error) { return MinorFromFloat(1e13) }},
		{"negative limit", func() (int64, error) { return MinorFromFloat(-1e13) }},
		{"infinity", func() (int64, error) { return MinorFromFloat(math.Inf(1)) }},
		{"not a number", func() (int64, error) { return MinorFromFloat(math.NaN()) }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if _, err := test.run(); !errors.Is(err, ErrAmountOutOfRange) {
				t.Errorf("%s error = %v, want ErrAmountOutOfRange", test.name, err)
			}
		})
	}
}

func TestSignedAndNetMinor(t *testing.T) {
	credit, err := SignedMinor(1500000, true)
	if err != nil || credit != 150000000 {
		t.Fatalf("credit = %d, %v", credit, err)
	}
	debit, err := SignedMinor(-1500000, false)
	if err != nil || debit != -150000000 {
		t.Fatalf("debit = %d, %v", debit, err)
	}
	net, err := NetMinor(560000, 0)
	if err != nil || net != -56000000 {
		t.Fatalf("net debit = %d, %v", net, err)
	}
	net, err = NetMinor(0, 16)
	if err != nil || net != 1600 {
		t.Fatalf("net credit = %d, %v", net, err)
	}
}

func TestPostedAt(t *testing.T) {
	value := "2026-04-01T09:24:42"
	got, err := PostedAt(&value)
	if err != nil {
		t.Fatalf("PostedAt: %v", err)
	}
	if got.Format(time.RFC3339) != "2026-04-01T09:24:42Z" {
		t.Errorf("PostedAt = %v", got)
	}

	empty := "  "
	if _, err := PostedAt(&empty); !errors.Is(err, ErrDateMissing) {
		t.Errorf("empty date error = %v, want ErrDateMissing", err)
	}
	if _, err := PostedAt(nil); !errors.Is(err, ErrDateMissing) {
		t.Errorf("nil date error = %v, want ErrDateMissing", err)
	}
	bad := "PEND"
	if _, err := PostedAt(&bad); !errors.Is(err, ErrDateUnparsable) {
		t.Errorf("PEND error = %v, want ErrDateUnparsable", err)
	}
}

func TestParsePeriod(t *testing.T) {
	cases := []struct {
		label      string
		start, end string
	}{
		{"01/08/2026 - 27/08/2026", "2026-08-01", "2026-08-27"},
		{"01/02/26 - 28/02/26", "2026-02-01", "2026-02-28"},
		{"1/06/26 s/d 30/06/26", "2026-06-01", "2026-06-30"},
		{"01-Apr-2026 - 30-Apr-2026", "2026-04-01", "2026-04-30"},
		{"01 JANUARI 2026 - 31 JANUARI 2026", "2026-01-01", "2026-01-31"},
		{"01 May 2026 - 31 May 2026", "2026-05-01", "2026-05-31"},
		{"01 Juli 2026 - 31 Juli 2026", "2026-07-01", "2026-07-31"},
		{"01 - 30 April 2026", "2026-04-01", "2026-04-30"},
		{"1-31/08/2026", "2026-08-01", "2026-08-31"},
		{"31 Jul 2026 - 31 Aug 2026", "2026-07-31", "2026-08-31"},
		{"MAI - 2026", "2026-05-01", "2026-05-31"},
		{"January 2026", "2026-01-01", "2026-01-31"},
		{"OKTOBER 2026", "2026-10-01", "2026-10-31"},
	}
	for _, test := range cases {
		t.Run(test.label, func(t *testing.T) {
			label := test.label
			start, end := ParsePeriod(&label)
			if start == nil || end == nil {
				t.Fatalf("ParsePeriod(%q) = nil", test.label)
			}
			if got := start.Format("2006-01-02"); got != test.start {
				t.Errorf("start = %s, want %s", got, test.start)
			}
			if got := end.Format("2006-01-02"); got != test.end {
				t.Errorf("end = %s, want %s", got, test.end)
			}
		})
	}
	if start, end := ParsePeriod(nil); start != nil || end != nil {
		t.Errorf("nil label = %v, %v", start, end)
	}
	unknown := "moment tertentu"
	if start, end := ParsePeriod(&unknown); start != nil || end != nil {
		t.Errorf("unknown label = %v, %v", start, end)
	}
}

func TestValidateBalance(t *testing.T) {
	opening := int64(100000)
	closing := int64(115000)
	statement := Statement{
		Bank:         "test",
		OpeningMinor: &opening,
		ClosingMinor: &closing,
		Rows: []Row{
			{AmountMinor: 50000},
			{AmountMinor: -35000},
		},
	}
	if err := statement.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	statement.Rows[1].AmountMinor = -30000
	err := statement.Validate()
	if !errors.Is(err, ErrBalanceMismatch) {
		t.Fatalf("Validate error = %v, want ErrBalanceMismatch", err)
	}
	var mismatch *BalanceMismatchError
	if !errors.As(err, &mismatch) {
		t.Fatalf("error is not *BalanceMismatchError: %v", err)
	}
	if mismatch.Computed != 120000 || mismatch.Closing != 115000 {
		t.Errorf("mismatch numbers = %+v", mismatch)
	}
	for _, want := range []string{"120000", "115000", "5000"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("message %q does not name %s", err, want)
		}
	}

	missing := Statement{Bank: "test", Rows: []Row{{AmountMinor: 1}}}
	if err := missing.Validate(); err != nil {
		t.Errorf("statement without balances: %v", err)
	}
}

func TestStatementJSONUsesMoneyStrings(t *testing.T) {
	opening := int64(100000)
	closing := int64(115000)
	balance := int64(115000)
	statement := Statement{
		Bank:          "bca",
		AccountNumber: "0401596428",
		Currency:      "IDR",
		OpeningMinor:  &opening,
		ClosingMinor:  &closing,
		Rows: []Row{{
			PostedAt:          time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC),
			Description:       "TRANSFER",
			PayeeRaw:          "TRANSFER",
			AmountMinor:       15000,
			BalanceAfterMinor: &balance,
		}},
	}
	raw, err := json.Marshal(statement)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, want := range []string{
		`"opening_minor":"1000.00"`,
		`"closing_minor":"1150.00"`,
		`"amount_minor":"150.00"`,
		`"balance_after_minor":"1150.00"`,
	} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("JSON %s does not contain %s", raw, want)
		}
	}
}

func TestDerivePayee(t *testing.T) {
	cases := []struct {
		name        string
		description string
		want        string
	}{
		{
			name:        "transfer bank drops codes nominal and account code",
			description: "TRSF\nE-BANKING\nDB 0110/FTSCY/WS95011\n3100000.00\nsalary\njoni\nsept",
			want:        "E-BANKING salary joni sept",
		},
		{
			name:        "card number at the end is dropped",
			description: "KARTU DEBIT FINNFIT & LANGIT M 5260512061054720",
			want:        "KARTU DEBIT FINNFIT & LANGIT M",
		},
		{
			name:        "card number glued to the last word is dropped",
			description: "KARTU\nDEBIT IBC\nDENPASAR\nM5260512061054720",
			want:        "KARTU DEBIT IBC DENPASAR M",
		},
		{
			name:        "plain payee is unchanged and keeps case",
			description: "kopi kenangan",
			want:        "kopi kenangan",
		},
		{
			name:        "whole description stays when it is only a code",
			description: "TRSF",
			want:        "TRSF",
		},
		{
			name:        "nominal only has no payee",
			description: "3100000.00",
			want:        "",
		},
		{
			name:        "short number is kept as part of the address",
			description: "DB DEBIT DOMESTIK TRN DEBIT DOM 009 NIRMALA MAS UBUD M",
			want:        "DEBIT DOMESTIK TRN DEBIT DOM 009 NIRMALA MAS UBUD M",
		},
		{
			name:        "long account number in a word is dropped",
			description: "TRANSFER KE 1234567890 BUDI",
			want:        "TRANSFER KE BUDI",
		},
		{
			name:        "seventy characters are cut at a word boundary",
			description: "PEMBAYARAN KARTU KREDIT TAGIHAN BULAN OKTOBER 2026 UNTUK BELANJA ONLINE TOKO MAJU JAYA",
			want:        "PEMBAYARAN KARTU KREDIT TAGIHAN BULAN OKTOBER UNTUK BELANJA",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := DerivePayee(test.description); got != test.want {
				t.Errorf("DerivePayee(%q) = %q, want %q", test.description, got, test.want)
			}
		})
	}
}
