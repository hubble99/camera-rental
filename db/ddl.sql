CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    role VARCHAR(10) NOT NULL DEFAULT 'user'
        CHECK (role IN ('user', 'admin')),
    wallet NUMERIC(15, 2) NOT NULL DEFAULT 0.00 CHECK (wallet >= 0)
);

CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    package VARCHAR(255),
    rate INT NOT NULL CHECK (rate >= 0),
    status BOOLEAN NOT NULL DEFAULT TRUE,
    description TEXT
);

CREATE TABLE bookings (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    product_id INT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    booking_code VARCHAR(50) UNIQUE NOT NULL,
    start_date TIMESTAMP NOT NULL,
    end_date TIMESTAMP NOT NULL,
    total_price NUMERIC(15, 2) NOT NULL CHECK (total_price >= 0),
    booking_status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (booking_status IN ('pending', 'paid', 'expired')),
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_booking_dates CHECK (end_date >= start_date)
);

CREATE TABLE payments (
    id SERIAL PRIMARY KEY,
    booking_id INT NOT NULL UNIQUE REFERENCES bookings(id) ON DELETE RESTRICT,
    amount NUMERIC(15, 2) NOT NULL CHECK (amount >= 0),
    payment_method VARCHAR(30) NOT NULL
        CHECK (payment_method IN ('wallet', 'transfer')),
    payment_status VARCHAR(20) NOT NULL DEFAULT 'paid'
        CHECK (payment_status IN ('pending', 'paid', 'failed')),
    paid_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Index untuk performa query relasi & agregasi (misal: cek revenue atau histori booking)
CREATE INDEX idx_bookings_user_id ON bookings(user_id);
CREATE INDEX idx_bookings_product_id ON bookings(product_id);
-- payments.booking_id tidak perlu index terpisah: UNIQUE sudah otomatis membuat index

CREATE UNIQUE INDEX idx_only_one_admin
ON users (role)
WHERE role = 'admin';

INSERT INTO users (email, password, full_name, role, wallet)
VALUES (
    'admin@rentalcamera.com',
    '$2a$10$q//o/cA2anjBk7wfMcVdCu7nNbC.jcIoLp44fcim9W9hxfh9IZPve',
    'Admin Rental Camera',
    'admin',
    0.00
)
ON CONFLICT DO NOTHING;