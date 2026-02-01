CREATE TABLE IF NOT EXISTS customers (
    nik VARCHAR(16) PRIMARY KEY,
    full_name VARCHAR(255) NOT NULL,
    legal_name VARCHAR(255) NOT NULL,
    birth_place VARCHAR(100) NOT NULL,
    birth_date DATE NOT NULL,
    salary DECIMAL(15,2) NOT NULL,
    photo_ktp VARCHAR(255),
    photo_selfie VARCHAR(255),
    limit_1month DECIMAL(15,2) DEFAULT 0,
    limit_2month DECIMAL(15,2) DEFAULT 0,
    limit_3month DECIMAL(15,2) DEFAULT 0,
    limit_6month DECIMAL(15,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS transactions (
    id SERIAL PRIMARY KEY,
    customer_nik VARCHAR(16) NOT NULL,
    contract_number VARCHAR(50) UNIQUE NOT NULL,
    otr DECIMAL(15,2) NOT NULL,
    admin_fee DECIMAL(15,2) NOT NULL,
    installment_amount DECIMAL(15,2) NOT NULL,
    interest_amount DECIMAL(15,2) NOT NULL,
    asset_name VARCHAR(255) NOT NULL,
    tenor_months INTEGER NOT NULL CHECK (tenor_months IN (1, 2, 3, 6)),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (customer_nik) REFERENCES customers(nik) ON DELETE CASCADE
);

CREATE INDEX idx_transactions_customer_nik ON transactions(customer_nik);
CREATE INDEX idx_transactions_contract_number ON transactions(contract_number);
