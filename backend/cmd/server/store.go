package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

type ProductFilter struct {
	Categories   []string
	Query        string
	MaxPrice     int
	MinPrice     int
	DiscountOnly bool
	NewOnly      bool
	Sort         string
	Page         int
	Limit        int
}

type Order struct {
	ID          int64       `json:"id"`
	OrderNumber string      `json:"orderNumber"`
	Name        string      `json:"name"`
	Surname     string      `json:"surname"`
	Email       string      `json:"email"`
	Phone       string      `json:"phone"`
	Delivery    string      `json:"delivery"`
	City        string      `json:"city"`
	Address     string      `json:"address"`
	Date        string      `json:"date"`
	PickupStore string      `json:"pickupStore"`
	Payment     string      `json:"payment"`
	Comment     string      `json:"comment"`
	PromoCode   string      `json:"promoCode"`
	Items       []OrderItem `json:"items"`
	Subtotal    int         `json:"subtotal"`
	Discount    int         `json:"discount"`
	DeliveryFee int         `json:"deliveryFee"`
	Total       int         `json:"total"`
	Status      string      `json:"status"`
	CreatedAt   string      `json:"createdAt"`
}

type QuickOrder struct {
	ID        int64  `json:"id"`
	ProductID string `json:"productId"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Date      string `json:"date"`
	Comment   string `json:"comment"`
	CreatedAt string `json:"createdAt"`
}

type Feedback struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Topic     string `json:"topic"`
	Message   string `json:"message"`
	CreatedAt string `json:"createdAt"`
}

type Subscriber struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	CreatedAt string `json:"createdAt"`
}

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }

const productColumns = "id, name, category, price, old_price, image, description, is_new, data"

func (s *Store) ListProducts(filter ProductFilter) ([]Product, int, error) {
	conditions := []string{"1=1"}
	args := []any{}
	if len(filter.Categories) > 0 {
		placeholders := make([]string, len(filter.Categories))
		for i, category := range filter.Categories {
			placeholders[i] = "?"
			args = append(args, category)
		}
		conditions = append(conditions, "category_key IN ("+strings.Join(placeholders, ",")+")")
	}
	if filter.Query != "" {
		conditions = append(conditions, "LOWER(name || ' ' || category || ' ' || description) LIKE ?")
		args = append(args, "%"+strings.ToLower(filter.Query)+"%")
	}
	if filter.MinPrice > 0 {
		conditions = append(conditions, "price >= ?")
		args = append(args, filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		conditions = append(conditions, "price <= ?")
		args = append(args, filter.MaxPrice)
	}
	if filter.DiscountOnly {
		conditions = append(conditions, "old_price IS NOT NULL")
	}
	if filter.NewOnly {
		conditions = append(conditions, "is_new = 1")
	}
	where := strings.Join(conditions, " AND ")

	var total int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM products WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	orderBy := "json_extract(data, '$.reviews') DESC"
	switch filter.Sort {
	case "price-asc":
		orderBy = "price ASC"
	case "price-desc":
		orderBy = "price DESC"
	case "name":
		orderBy = "name COLLATE NOCASE ASC"
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	query := fmt.Sprintf("SELECT %s FROM products WHERE %s ORDER BY %s LIMIT ? OFFSET ?", productColumns, where, orderBy)
	rows, err := s.db.Query(query, append(args, limit, (page-1)*limit)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []Product{}
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, product)
	}
	return items, total, rows.Err()
}

func (s *Store) GetProduct(id string) (Product, error) {
	row := s.db.QueryRow("SELECT "+productColumns+" FROM products WHERE id = ?", id)
	return scanProduct(row)
}

func (s *Store) CreateProduct(product Product) error {
	return insertProduct(s.db, product)
}

func (s *Store) UpdateProduct(id string, product Product) error {
	details, err := json.Marshal(productDetails{
		Alt: product.Alt, Badge: product.Badge, Rating: product.Rating, Reviews: product.Reviews,
		LongDescription: product.LongDescription, Options: product.Options, Specs: product.Specs,
	})
	if err != nil {
		return err
	}
	result, err := s.db.Exec(`UPDATE products SET name = ?, category = ?, category_key = ?, price = ?, old_price = ?,
		image = ?, description = ?, is_new = ?, data = ? WHERE id = ?`,
		product.Name, product.Category, categoryKey(product.Category), product.Price, product.OldPrice,
		product.Image, product.Description, product.IsNew, details, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (s *Store) DeleteProduct(id string) error {
	result, err := s.db.Exec("DELETE FROM products WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (s *Store) CreateOrder(request OrderRequest, subtotal, discount, deliveryFee, total int) (Order, error) {
	items, err := json.Marshal(request.Items)
	if err != nil {
		return Order{}, err
	}
	order := Order{
		OrderNumber: fmt.Sprintf("V-%06d", time.Now().UnixMilli()%1000000),
		Name:        request.Name, Surname: request.Surname, Email: request.Email, Phone: request.Phone,
		Delivery: request.Delivery, City: request.City, Address: request.Address, Date: request.Date,
		PickupStore: request.PickupStore, Payment: request.Payment, Comment: request.Comment,
		PromoCode: request.PromoCode, Items: request.Items, Subtotal: subtotal, Discount: discount,
		DeliveryFee: deliveryFee, Total: total, Status: "new", CreatedAt: nowUTC(),
	}
	result, err := s.db.Exec(`INSERT INTO orders (order_number, name, surname, email, phone, delivery_method, city, address,
		delivery_date, pickup_store, payment_method, comment, promo_code, items, subtotal, discount, delivery_fee, total, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		order.OrderNumber, order.Name, order.Surname, order.Email, order.Phone, order.Delivery, order.City, order.Address,
		order.Date, order.PickupStore, order.Payment, order.Comment, order.PromoCode, items, order.Subtotal, order.Discount,
		order.DeliveryFee, order.Total, order.Status, order.CreatedAt)
	if err != nil {
		return Order{}, err
	}
	order.ID, _ = result.LastInsertId()
	return order, nil
}

func scanOrder(row interface{ Scan(...any) error }) (Order, error) {
	var order Order
	var items string
	err := row.Scan(&order.ID, &order.OrderNumber, &order.Name, &order.Surname, &order.Email, &order.Phone,
		&order.Delivery, &order.City, &order.Address, &order.Date, &order.PickupStore, &order.Payment,
		&order.Comment, &order.PromoCode, &items, &order.Subtotal, &order.Discount, &order.DeliveryFee,
		&order.Total, &order.Status, &order.CreatedAt)
	if err != nil {
		return Order{}, err
	}
	if err := json.Unmarshal([]byte(items), &order.Items); err != nil {
		return Order{}, err
	}
	return order, nil
}

const orderColumns = `id, order_number, name, surname, email, phone, delivery_method, city, address, delivery_date,
	pickup_store, payment_method, comment, promo_code, items, subtotal, discount, delivery_fee, total, status, created_at`

func (s *Store) ListOrders() ([]Order, error) {
	rows, err := s.db.Query("SELECT " + orderColumns + " FROM orders ORDER BY id DESC LIMIT 500")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	orders := []Order{}
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, rows.Err()
}

func (s *Store) UpdateOrderStatus(id int64, status string) error {
	result, err := s.db.Exec("UPDATE orders SET status = ? WHERE id = ?", status, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (s *Store) CreateQuickOrder(request QuickOrderRequest) error {
	_, err := s.db.Exec(`INSERT INTO quick_orders (product_id, name, email, phone, date, comment, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, request.ProductID, request.Name, request.Email, request.Phone,
		request.Date, request.Comment, nowUTC())
	return err
}

func (s *Store) ListQuickOrders() ([]QuickOrder, error) {
	rows, err := s.db.Query("SELECT id, product_id, name, email, phone, date, comment, created_at FROM quick_orders ORDER BY id DESC LIMIT 500")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []QuickOrder{}
	for rows.Next() {
		var item QuickOrder
		if err := rows.Scan(&item.ID, &item.ProductID, &item.Name, &item.Email, &item.Phone, &item.Date, &item.Comment, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) CreateFeedback(request FeedbackRequest) error {
	_, err := s.db.Exec("INSERT INTO feedback (name, email, topic, message, created_at) VALUES (?, ?, ?, ?, ?)",
		request.Name, request.Email, request.Topic, request.Message, nowUTC())
	return err
}

func (s *Store) ListFeedback() ([]Feedback, error) {
	rows, err := s.db.Query("SELECT id, name, email, topic, message, created_at FROM feedback ORDER BY id DESC LIMIT 500")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Feedback{}
	for rows.Next() {
		var item Feedback
		if err := rows.Scan(&item.ID, &item.Name, &item.Email, &item.Topic, &item.Message, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) Subscribe(email string) error {
	_, err := s.db.Exec("INSERT OR IGNORE INTO subscribers (email, created_at) VALUES (?, ?)", email, nowUTC())
	return err
}

func (s *Store) ListSubscribers() ([]Subscriber, error) {
	rows, err := s.db.Query("SELECT id, email, created_at FROM subscribers ORDER BY id DESC LIMIT 500")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Subscriber{}
	for rows.Next() {
		var item Subscriber
		if err := rows.Scan(&item.ID, &item.Email, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) CreateSession(token string, expiresAt time.Time) error {
	_, err := s.db.Exec("INSERT INTO sessions (token, expires_at) VALUES (?, ?)", token, expiresAt.Unix())
	return err
}

func (s *Store) SessionValid(token string) bool {
	var expiresAt int64
	err := s.db.QueryRow("SELECT expires_at FROM sessions WHERE token = ?", token).Scan(&expiresAt)
	return err == nil && expiresAt > time.Now().Unix()
}

func (s *Store) DeleteSession(token string) {
	_, _ = s.db.Exec("DELETE FROM sessions WHERE token = ?", token)
}
