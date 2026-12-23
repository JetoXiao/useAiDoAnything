CREATE TABLE IF NOT EXISTS invoice_requests (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    payment_order_id BIGINT REFERENCES payment_orders(id),
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    total_amount DECIMAL(20,2) NOT NULL,
    fee_rate DECIMAL(10,4) NOT NULL,
    fee_amount DECIMAL(20,2) NOT NULL,
    invoice_company VARCHAR(255) NOT NULL,
    invoice_item VARCHAR(100) NOT NULL DEFAULT '生产生活服务',
    title VARCHAR(255) NOT NULL,
    tax_number VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    admin_note TEXT,
    file_path TEXT,
    file_name VARCHAR(255),
    file_size BIGINT,
    uploaded_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    delivered_by BIGINT REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS invoice_requests_user_id_idx ON invoice_requests(user_id);
CREATE UNIQUE INDEX IF NOT EXISTS invoice_requests_payment_order_id_idx ON invoice_requests(payment_order_id) WHERE payment_order_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS invoice_requests_status_idx ON invoice_requests(status);

CREATE TABLE IF NOT EXISTS invoice_request_orders (
    id BIGSERIAL PRIMARY KEY,
    invoice_request_id BIGINT NOT NULL REFERENCES invoice_requests(id) ON DELETE CASCADE,
    payment_order_id BIGINT NOT NULL REFERENCES payment_orders(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT invoice_request_orders_order_unique UNIQUE (payment_order_id),
    CONSTRAINT invoice_request_orders_pair_unique UNIQUE (invoice_request_id, payment_order_id)
);
CREATE INDEX IF NOT EXISTS invoice_request_orders_request_idx ON invoice_request_orders(invoice_request_id);

ALTER TABLE payment_orders ADD COLUMN IF NOT EXISTS invoice_request_id BIGINT;
CREATE INDEX IF NOT EXISTS payment_orders_invoice_request_id_idx ON payment_orders(invoice_request_id);
