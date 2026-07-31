CREATE TABLE accounts (
    account_number VARCHAR(20) PRIMARY KEY,
    customer_number VARCHAR(20) NOT NULL,
    account_type VARCHAR(20) NOT NULL,
    balance DECIMAL(15,2) NOT NULL DEFAULT 0,

    CONSTRAINT fk_customer
        FOREIGN KEY(customer_number)
        REFERENCES customers(customer_number)
        ON DELETE CASCADE
);