-- name: GetOrderItem :one
SELECT * FROM order_items
WHERE id = $1 LIMIT 1;

-- name: ListOrderItems :many
SELECT * FROM order_items
ORDER BY order_id;

-- name: CreateOrderItem :one
INSERT INTO order_items(
  order_id, product_id, product_name, quantity, unit_price
) VALUES (
  $1, $2, $3, $4, $5
)
RETURNING *;

-- name: UpdateOrderItem :one
UPDATE order_items
SET
    order_id = $2,
    product_id = $3,
    product_name = $4,
    quantity = $5,
    unit_price = $6,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteOrderItem :exec
DELETE FROM order_items
WHERE id = $1;
