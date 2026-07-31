CREATE TABLE transactions (
    transaction_id SERIAL PRIMARY KEY,
    account_number VARCHAR(20) NOT NULL,
    transaction_type VARCHAR(20) NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    balance_after DECIMAL(15,2) NOT NULL,
    transaction_date TIMESTAMP NOT NULL,

    CONSTRAINT fk_account
        FOREIGN KEY(account_number)
        REFERENCES accounts(account_number)
        ON DELETE CASCADE
);