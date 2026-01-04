-- name: AddProduct :one
INSERT INTO products (name, price, stock)
VALUES ($1, $2, $3)
RETURNING name, price, stock;

-- name: GetAllProducts :many
SELECT name, price, stock
FROM products;

-- name: GetProductByUUID :one
SELECT name, price, stock
FROM products
WHERE id = $1;