CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT uuidv7(),

    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,

    product_id TEXT NOT NULL,

    product_name TEXT NOT NULL,

    quantity INT NOT NULL,
    unit_price BIGINT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT order_items_quantity_check
        CHECK (quantity > 0),

    CONSTRAINT order_items_unit_price_check
        CHECK (unit_price >= 0)
);

CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);
