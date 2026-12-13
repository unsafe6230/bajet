//go:build !pdf_oxide_stub

package pdfx

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	pdfcpuapi "github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// A statement protected by an owner password alone — the holder can print it but
// not copy it — is what the bank sends. The reader authenticates it with the
// empty password and then fails to count pages with "internal error (code 5)",
// which used to reach the client as "Gagal membaca dokumen".
//
// The fixture is a corpus statement re-encrypted at test time, so the case stays
// covered without committing a customer's encrypted file.
func TestOwnerPasswordOnlyStatementIsReadable(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "corpus", "bca",
		"SILKY_BCA_1461784777_Halaman_1280_1628-1-126.pdf")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("corpus statement is part of the repository: %v", err)
	}
	plain, err := ExtractBytes(data, "", 2.0)
	if err != nil {
		t.Fatalf("plain statement: %v", err)
	}

	conf := model.NewDefaultConfiguration()
	conf.UserPW = ""
	conf.OwnerPW = "owner-secret"
	var sealed bytes.Buffer
	if err := pdfcpuapi.Encrypt(
		context.Background(),
		bytes.NewReader(data),
		&sealed,
		conf,
	); err != nil {
		t.Fatalf("encrypt the fixture: %v", err)
	}

	out, err := ExtractBytes(sealed.Bytes(), "", 2.0)
	if err != nil {
		t.Fatalf("owner-password-only statement: %v", err)
	}
	if out.Result.TotalPages != plain.Result.TotalPages {
		t.Errorf("pages = %d, want %d", out.Result.TotalPages, plain.Result.TotalPages)
	}
	if !out.Result.Encrypted {
		t.Error("the document is encrypted and the result should say so")
	}
}

func TestStatementNeedingAUserPasswordStillAsksForOne(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "corpus", "bca",
		"SILKY_BCA_1461784777_Halaman_1280_1628-1-126.pdf")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("corpus statement is part of the repository: %v", err)
	}

	conf := model.NewDefaultConfiguration()
	conf.UserPW = "user-secret"
	conf.OwnerPW = "owner-secret"
	var sealed bytes.Buffer
	if err := pdfcpuapi.Encrypt(
		context.Background(),
		bytes.NewReader(data),
		&sealed,
		conf,
	); err != nil {
		t.Fatalf("encrypt the fixture: %v", err)
	}

	if _, err := ExtractBytes(sealed.Bytes(), "", 2.0); !errorsIs(err, ErrPasswordRequired) {
		t.Fatalf("without a password: err = %v, want ErrPasswordRequired", err)
	}
	if _, err := ExtractBytes(sealed.Bytes(), "user-secret", 2.0); err != nil {
		t.Fatalf("with the right password: %v", err)
	}
}

func errorsIs(err, target error) bool {
	for err != nil {
		if err == target {
			return true
		}
		unwrapped, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = unwrapped.Unwrap()
	}
	return false
}

// The corpus carries a real statement from the bank's e-statement generator: it
// is encrypted with an owner password and an empty user password, which is the
// shape that reached production and failed. It is kept as the original bytes on
// purpose — a decrypted copy would turn this test into decoration.
func TestCommittedOwnerPasswordStatementParses(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "corpus", "bca",
		"1350672202Oct2026 GALERI.pdf")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("corpus statement is part of the repository: %v", err)
	}
	if !bytes.Contains(data, []byte("/Encrypt")) {
		t.Fatal("the fixture is no longer encrypted; the case this test exists for is not covered")
	}

	out, err := ExtractBytes(data, "", 2.0)
	if err != nil {
		t.Fatalf("encrypted statement: %v", err)
	}
	if out.Result.TotalPages != 10 {
		t.Errorf("pages = %d, want 10", out.Result.TotalPages)
	}
	if !out.Result.Encrypted {
		t.Error("the document is encrypted and the result should say so")
	}
}
