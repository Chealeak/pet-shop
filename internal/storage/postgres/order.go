package postgres

import (
	"context"
	"errors"
	"fmt"
	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Storage) CreateOrder(ctx context.Context, order models.Order) (int, error) {
	const fn = "storage.postgres.order.CreateOrder"

	var id int
	err := s.db.QueryRow(ctx,
		`INSERT INTO orders (user_id, total_price) VALUES ($1, $2) RETURNING id`,
		order.UserID, order.TotalPrice).Scan(&id)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return 0, fmt.Errorf("%s: user not found: %w", fn, storage.ErrNotFound)
		}
		return 0, fmt.Errorf("%s: %w", fn, err)
	}

	return id, nil
}

func (s *Storage) AddOrderItem(ctx context.Context, item models.OrderItem) (int, error) {
	const fn = "storage.postgres.order.AddOrderItem"

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: failed to begin tx: %w", fn, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var price float64
	var stock int
	err = tx.QueryRow(ctx,
		`SELECT price, stock FROM products WHERE id = $1 FOR UPDATE`,
		item.ProductID,
	).Scan(&price, &stock)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("%s: %w: product_id=%d", fn, storage.ErrProductNotFound, item.ProductID)
		}
		return 0, fmt.Errorf("%s: failed to get product: %w", fn, err)
	}

	if stock < item.Quantity {
		return 0, fmt.Errorf("%s: %w: available=%d, requested=%d", fn, storage.ErrInsufficientStock, stock, item.Quantity)
	}

	_, err = tx.Exec(ctx,
		`UPDATE products SET stock = stock - $1 WHERE id = $2`,
		item.Quantity, item.ProductID,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: failed to update product stock: %w", fn, err)
	}

	var id int
	err = tx.QueryRow(ctx,
		`UPDATE order_items
		 SET quantity = quantity + $1
		 WHERE order_id = $2 AND product_id = $3
		 RETURNING id`,
		item.Quantity, item.OrderID, item.ProductID,
	).Scan(&id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx,
				`INSERT INTO order_items (order_id, product_id, quantity)
				 VALUES ($1, $2, $3)
				 RETURNING id`,
				item.OrderID, item.ProductID, item.Quantity,
			).Scan(&id)
			if err != nil {
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) && pgErr.Code == "23503" {
					return 0, fmt.Errorf("%s: order not found: %w", fn, storage.ErrNotFound)
				}
				return 0, fmt.Errorf("%s: failed to insert order item: %w", fn, err)
			}
		} else {
			return 0, fmt.Errorf("%s: failed to update order item: %w", fn, err)
		}
	}

	itemTotal := price * float64(item.Quantity)
	_, err = tx.Exec(ctx,
		`UPDATE orders SET total_price = total_price + $1 WHERE id = $2`,
		itemTotal, item.OrderID,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: failed to update order total_price: %w", fn, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("%s: failed to commit tx: %w", fn, err)
	}

	return id, nil
}

func (s *Storage) GetOrderByID(ctx context.Context, id int) (models.Order, error) {
	const fn = "storage.postgres.order.GetOrderByID"

	var order models.Order
	err := s.db.QueryRow(
		ctx,
		`SELECT id, user_id, total_price, created_at FROM orders WHERE id=$1`,
		id,
	).Scan(
		&order.ID,
		&order.UserID,
		&order.TotalPrice,
		&order.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Order{}, fmt.Errorf("%s: %w: id=%d", fn, storage.ErrNotFound, id)
		}
		return models.Order{}, fmt.Errorf("%s: %w", fn, err)
	}

	return order, nil
}

func (s *Storage) GetOrdersByUserEmail(ctx context.Context, email string) ([]models.Order, error) {
	const fn = "storage.postgres.order.GetOrdersByUserEmail"

	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to check user existence: %w", fn, err)
	}
	if !exists {
		return nil, fmt.Errorf("%s: user not found: %w", fn, storage.ErrNotFound)
	}

	rows, err := s.db.Query(ctx,
		`SELECT o.id, o.user_id, o.total_price, o.created_at
		 FROM orders o
		 JOIN users u ON o.user_id = u.id
		 WHERE u.email = $1
		 ORDER BY o.id`,
		email,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer rows.Close()

	orders := make([]models.Order, 0)
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.TotalPrice, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	return orders, nil
}

func (s *Storage) GetOrderItemsByOrderID(ctx context.Context, orderID int) ([]models.OrderItem, error) {
	const fn = "storage.postgres.order.GetOrderItemsByOrderID"

	rows, err := s.db.Query(ctx,
		`SELECT oi.id, oi.order_id, oi.product_id, oi.quantity
		 FROM order_items oi
		 JOIN orders o ON oi.order_id = o.id
		 WHERE oi.order_id = $1
		 ORDER BY oi.id`,
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer rows.Close()

	items := make([]models.OrderItem, 0)
	for rows.Next() {
		var item models.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity); err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	return items, nil
}

func (s *Storage) PlaceOrder(ctx context.Context, userEmail string, items []models.OrderItem) (orderID int, err error) {
	const fn = "storage.postgres.order.PlaceOrder"

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: failed to begin tx: %w", fn, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var userID int
	err = tx.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, userEmail).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("%s: user not found: %w", fn, storage.ErrNotFound)
		}
		return 0, fmt.Errorf("%s: failed to get user: %w", fn, err)
	}

	var totalPrice float64
	for _, v := range items {
		var price float64
		var stock int
		err = tx.QueryRow(ctx,
			`SELECT price, stock FROM products WHERE id = $1 FOR UPDATE`,
			v.ProductID,
		).Scan(&price, &stock)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return 0, fmt.Errorf("%s: %w: product_id=%d", fn, storage.ErrProductNotFound, v.ProductID)
			}
			return 0, fmt.Errorf("%s: failed to get product: %w", fn, err)
		}

		if stock < v.Quantity {
			return 0, fmt.Errorf("%s: %w: product_id=%d, available=%d, requested=%d",
				fn, storage.ErrInsufficientStock, v.ProductID, stock, v.Quantity)
		}

		res, err := tx.Exec(ctx,
			`UPDATE products SET stock = stock - $1 WHERE id = $2 AND stock >= $1`,
			v.Quantity, v.ProductID,
		)
		if err != nil {
			return 0, fmt.Errorf("%s: failed to update product stock: %w", fn, err)
		}
		if res.RowsAffected() == 0 {
			return 0, fmt.Errorf("%s: %w: product_id=%d", fn, storage.ErrInsufficientStock, v.ProductID)
		}

		totalPrice += price * float64(v.Quantity)
	}

	err = tx.QueryRow(ctx,
		`INSERT INTO orders (user_id, total_price) VALUES ($1, $2) RETURNING id`,
		userID, totalPrice,
	).Scan(&orderID)
	if err != nil {
		return 0, fmt.Errorf("%s: failed to insert order: %w", fn, err)
	}

	for _, v := range items {
		var itemID int
		err = tx.QueryRow(ctx,
			`UPDATE order_items
			 SET quantity = quantity + $1
			 WHERE order_id = $2 AND product_id = $3
			 RETURNING id`,
			v.Quantity, orderID, v.ProductID,
		).Scan(&itemID)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				_, err = tx.Exec(ctx,
					`INSERT INTO order_items (order_id, product_id, quantity)
					 VALUES ($1, $2, $3)`,
					orderID, v.ProductID, v.Quantity,
				)
				if err != nil {
					return 0, fmt.Errorf("%s: failed to insert order item: %w", fn, err)
				}
			} else {
				return 0, fmt.Errorf("%s: failed to update order item: %w", fn, err)
			}
		}
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO transactions (order_id, amount, status) VALUES ($1, $2, $3)`,
		orderID, totalPrice, "completed",
	)
	if err != nil {
		return 0, fmt.Errorf("%s: failed to insert transaction: %w", fn, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("%s: failed to commit tx: %w", fn, err)
	}

	return orderID, nil
}

func (s *Storage) GetUserOrderHistory(ctx context.Context, email string) ([]models.OrderDetail, error) {
	const fn = "storage.postgres.order.GetUserOrderHistory"

	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to check user existence: %w", fn, err)
	}
	if !exists {
		return nil, fmt.Errorf("%s: user not found: %w", fn, storage.ErrNotFound)
	}

	rows, err := s.db.Query(ctx,
		`SELECT 
			o.id, 
			o.user_id, 
			o.total_price, 
			o.created_at,
			COALESCE(t.status, 'unpaid') AS transaction_status,
			COALESCE(oi.id, 0) AS item_id, 
			COALESCE(oi.product_id, 0) AS product_id, 
			COALESCE(oi.quantity, 0) AS quantity, 
			COALESCE(p.name, '') AS product_name, 
			COALESCE(p.price, 0) AS product_price
		FROM orders o
		JOIN users u ON o.user_id = u.id
		LEFT JOIN transactions t ON t.order_id = o.id
		LEFT JOIN order_items oi ON o.id = oi.order_id
		LEFT JOIN products p ON oi.product_id = p.id
		WHERE u.email = $1
		ORDER BY o.id, oi.id`,
		email,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer rows.Close()

	orderDetails := make([]models.OrderDetail, 0)

	for rows.Next() {
		var od models.OrderDetail
		var item models.OrderItemDetail

		err := rows.Scan(
			&od.ID,
			&od.UserID,
			&od.TotalPrice,
			&od.CreatedAt,
			&od.TransactionStatus,
			&item.ID,
			&item.ProductID,
			&item.Quantity,
			&item.ProductName,
			&item.ProductPrice,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}

		if len(orderDetails) == 0 || orderDetails[len(orderDetails)-1].ID != od.ID {
			od.Items = make([]models.OrderItemDetail, 0)
			orderDetails = append(orderDetails, od)
		}

		if item.ID != 0 {
			lastIdx := len(orderDetails) - 1
			orderDetails[lastIdx].Items = append(orderDetails[lastIdx].Items, item)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	return orderDetails, nil
}
