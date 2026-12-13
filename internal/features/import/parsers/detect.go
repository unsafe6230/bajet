// Package parsers holds one parser per bank and the rules that tell them apart.
package parsers

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var (
	// ErrUnknownBank means page 1 matches no bank's signatures.
	ErrUnknownBank = errors.New("parsers: halaman pertama bukan mutasi rekening bank yang dikenal")
	// ErrAmbiguousBank means two banks match equally well, so the caller must
	// ask the user instead of picking one.
	ErrAmbiguousBank = errors.New(
		"parsers: bank tidak dapat dipastikan, dua profil cocok sama kuat",
	)
)

// Confidence is the winning share of the matched weight: 1 means only one bank
// matched at all, 0.5 means two banks matched equally.
const minimumScore = 4

type needle struct {
	text   string
	weight int
}

type bankRules struct {
	bank    string
	needles []needle
}

var rules = []bankRules{
	{bank: "bca", needles: []needle{
		{"rekening tahapan", 5},
		{"rekening giro", 5},
		{"laporan mutasi rekening", 2},
		{"catatan :", 2},
		{"mata uang : idr", 1},
	}},
	{bank: "bni", needles: []needle{
		{"taplus", 4},
		{"ledger balance", 4},
		{"transaction inquiry", 3},
		{"account information", 3},
		{"laporan mutasi rekening", 2},
		{"account statement", 1},
	}},
	{bank: "bri", needles: []needle{
		{"laporan transaksi finansial", 5},
		{"statement of financial transaction", 5},
		{"periode transaksi", 3},
	}},
	{bank: "cimb", needles: []needle{
		{"laporan rekening/statement of account", 5},
		{"octomobile", 3},
		{"jenis produk", 2},
	}},
	{bank: "ocbc", needles: []needle{
		{"tanda360", 4},
		{"ocbc", 5},
		{"rekening koran", 2},
	}},
	{bank: "danamon", needles: []needle{
		{"periode statement", 4},
		{"no. nasabah", 4},
		{"transaction inquiry report", 5},
		{"danamon", 5},
	}},
	{bank: "mandiri", needles: []needle{
		{"menara mandiri", 5},
		{"rekening koran / statement of account", 5},
		{"mandiri call", 4},
		{"dana masuk/incoming transactions", 4},
		{"total amount debited", 4},
		{"total amount credited", 4},
		{"account statement", 2},
	}},
	{bank: "permata", needles: []needle{
		{"unit usaha syariah", 4},
		{"transaction history", 4},
		{"bank perekonomian rakyat", 3},
		{"no.cif", 2},
		{"rekening koran", 2},
		{"account statement", 2},
	}},
	{bank: "maybank", needles: []needle{
		{"maybank", 5},
		{"ringkasan alokasi aset", 5},
		{"periode laporan", 2},
	}},
	{bank: "bjb", needles: []needle{
		{"account activity", 5},
		{"effective date narasi", 4},
		{"print date", 1},
	}},
	{bank: "kanti", needles: []needle{
		{"bpr kanti", 5},
		{"plafond", 3},
		{"tanggal posting", 3},
	}},
	{bank: "bpddiy", needles: []needle{
		{"waktu bulan", 5},
		{"tgl transaksi keterangan debet kredit", 5},
		{"mutasi rekening", 2},
	}},
}

// Detect picks the bank from page 1 text, never from the file name. A file
// named "bca.pdf" that prints a Mandiri header is a Mandiri statement.
func Detect(pageOne string) (string, float64, error) {
	text := strings.ToLower(pageOne)
	if strings.TrimSpace(text) == "" {
		return "", 0, fmt.Errorf("%w: halaman pertama tidak berisi teks", ErrUnknownBank)
	}

	scored := make([]bankScore, 0, len(rules))
	for _, rule := range rules {
		value := 0
		for _, needle := range rule.needles {
			if strings.Contains(text, needle.text) {
				value += needle.weight
			}
		}
		if value > 0 {
			scored = append(scored, bankScore{bank: rule.bank, value: value})
		}
	}
	sort.Slice(scored, func(i, j int) bool {
		if scored[i].value != scored[j].value {
			return scored[i].value > scored[j].value
		}
		return scored[i].bank < scored[j].bank
	})

	if len(scored) == 0 || scored[0].value < minimumScore {
		return "", 0, fmt.Errorf("%w: skor tertinggi %d", ErrUnknownBank, topValue(scored))
	}
	if len(scored) > 1 && scored[1].value == scored[0].value {
		return "", 0, fmt.Errorf("%w: %s dan %s", ErrAmbiguousBank, scored[0].bank, scored[1].bank)
	}

	total := 0
	for _, entry := range scored {
		total += entry.value
	}
	return scored[0].bank, float64(scored[0].value) / float64(total), nil
}

type bankScore struct {
	bank  string
	value int
}

func topValue(scored []bankScore) int {
	if len(scored) == 0 {
		return 0
	}
	return scored[0].value
}
