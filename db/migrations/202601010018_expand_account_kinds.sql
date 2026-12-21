-- +goose Up
-- P14: akun manual (unlinked) mengikuti tipe akun YNAB: akun anggaran,
-- KPR/utang, dan akun pelacak. SQLite tidak bisa mengubah CHECK lewat ALTER,
-- jadi definisi tabel di sqlite_master diperbarui dengan writable_schema;
-- baris dan foreign key yang sudah ada tidak disentuh.
PRAGMA writable_schema = ON;
UPDATE sqlite_master
SET sql = replace(
    sql,
    'CHECK (kind IN (''checking'', ''savings'', ''cash'', ''credit_card'', ''loan'', ''tracking''))',
    'CHECK (kind IN (''checking'', ''savings'', ''cash'', ''credit_card'', ''line_of_credit'', ''mortgage'', ''auto_loan'', ''student_loan'', ''personal_loan'', ''medical_debt'', ''other_debt'', ''asset'', ''liability'', ''loan'', ''tracking''))'
)
WHERE type = 'table' AND name = 'accounts';
PRAGMA schema_version = 62;
PRAGMA writable_schema = OFF;

-- +goose Down
PRAGMA writable_schema = ON;
UPDATE sqlite_master
SET sql = replace(
    sql,
    'CHECK (kind IN (''checking'', ''savings'', ''cash'', ''credit_card'', ''line_of_credit'', ''mortgage'', ''auto_loan'', ''student_loan'', ''personal_loan'', ''medical_debt'', ''other_debt'', ''asset'', ''liability'', ''loan'', ''tracking''))',
    'CHECK (kind IN (''checking'', ''savings'', ''cash'', ''credit_card'', ''loan'', ''tracking''))'
)
WHERE type = 'table' AND name = 'accounts';
PRAGMA schema_version = 63;
PRAGMA writable_schema = OFF;
