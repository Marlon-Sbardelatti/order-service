CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT uuidv7(),

    user_id UUID NOT NULL,

    status TEXT NOT NULL DEFAULT 'pending',

    customer_name TEXT NOT NULL,
    customer_email TEXT NOT NULL,

    total_amount BIGINT NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT orders_status_check
        CHECK (status IN (
            'pending',
            'confirmed',
            'cancelled',
            'completed'
        )),

    CONSTRAINT orders_total_amount_check
        CHECK (total_amount >= 0)
);

CREATE INDEX idx_orders_user_id ON orders(user_id);
