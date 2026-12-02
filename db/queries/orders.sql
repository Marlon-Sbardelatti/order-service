-- name: GetOrder :one
SELECT * FROM orders
WHERE id = $1 LIMIT 1;

-- name: ListOrders :many
SELECT * FROM orders
ORDER BY user_id;

-- name: CreateOrder :one
INSERT INTO orders(
  user_id, customer_name, customer_email, total_amount
) VALUES (
  $1, $2, $3, $4
)
RETURNING *;

-- name: UpdateOrder :one
UPDATE orders
SET
    user_id = $2,
    status = $3,
    customer_name = $4,
    customer_email = $5,
    total_amount = $6,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteOrder :execrows
DELETE FROM orders
WHERE id = $1;
