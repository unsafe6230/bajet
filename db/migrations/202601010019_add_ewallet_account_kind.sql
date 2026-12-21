-- +goose Up
-- P14: akun manual anggaran juga mencakup dompet digital (e-wallet).
PRAGMA writable_schema = ON;
UPDATE sqlite_master
SET sql = replace(
    sql,
    'CHECK (kind IN (''checking'', ''savings'', ''cash'', ''credit_card'', ''line_of_credit'', ''mortgage'', ''auto_loan'', ''student_loan'', ''personal_loan'', ''medical_debt'', ''other_debt'', ''asset'', ''liability'', ''loan'', ''tracking''))',
    'CHECK (kind IN (''checking'', ''savings'', ''cash'', ''e_wallet'', ''credit_card'', ''line_of_credit'', ''mortgage'', ''auto_loan'', ''student_loan'', ''personal_loan'', ''medical_debt'', ''other_debt'', ''asset'', ''liability'', ''loan'', ''tracking''))'
)
WHERE type = 'table' AND name = 'accounts';
PRAGMA schema_version = 63;
PRAGMA writable_schema = OFF;

-- +goose Down
PRAGMA writable_schema = ON;
UPDATE sqlite_master
SET sql = replace(
    sql,
    'CHECK (kind IN (''checking'', ''savings'', ''cash'', ''e_wallet'', ''credit_card'', ''line_of_credit'', ''mortgage'', ''auto_loan'', ''student_loan'', ''personal_loan'', ''medical_debt'', ''other_debt'', ''asset'', ''liability'', ''loan'', ''tracking''))',
    'CHECK (kind IN (''checking'', ''savings'', ''cash'', ''credit_card'', ''line_of_credit'', ''mortgage'', ''auto_loan'', ''student_loan'', ''personal_loan'', ''medical_debt'', ''other_debt'', ''asset'', ''liability'', ''loan'', ''tracking''))'
)
WHERE type = 'table' AND name = 'accounts';
PRAGMA schema_version = 64;
PRAGMA writable_schema = OFF;
