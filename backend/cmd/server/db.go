package main

import (
	"database/sql"
	"encoding/json"
	"fmt"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS products (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	category TEXT NOT NULL,
	category_key TEXT NOT NULL,
	price INTEGER NOT NULL,
	old_price INTEGER,
	image TEXT NOT NULL,
	description TEXT NOT NULL,
	is_new INTEGER NOT NULL DEFAULT 0,
	data TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS orders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_number TEXT NOT NULL,
	name TEXT NOT NULL,
	surname TEXT NOT NULL DEFAULT '',
	email TEXT NOT NULL,
	phone TEXT NOT NULL,
	delivery_method TEXT NOT NULL,
	city TEXT NOT NULL DEFAULT '',
	address TEXT NOT NULL DEFAULT '',
	delivery_date TEXT NOT NULL DEFAULT '',
	pickup_store TEXT NOT NULL DEFAULT '',
	payment_method TEXT NOT NULL DEFAULT '',
	comment TEXT NOT NULL DEFAULT '',
	promo_code TEXT NOT NULL DEFAULT '',
	items TEXT NOT NULL,
	subtotal INTEGER NOT NULL,
	discount INTEGER NOT NULL,
	delivery_fee INTEGER NOT NULL,
	total INTEGER NOT NULL,
	status TEXT NOT NULL DEFAULT 'new',
	created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS quick_orders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	product_id TEXT NOT NULL,
	name TEXT NOT NULL,
	email TEXT NOT NULL DEFAULT '',
	phone TEXT NOT NULL,
	date TEXT NOT NULL DEFAULT '',
	comment TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS feedback (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	email TEXT NOT NULL,
	topic TEXT NOT NULL DEFAULT '',
	message TEXT NOT NULL,
	created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS subscribers (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	email TEXT NOT NULL UNIQUE,
	created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
	token TEXT PRIMARY KEY,
	expires_at INTEGER NOT NULL
);
`

func openDatabase(dataDir string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s/volt.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", dataDir)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	if err := seedCatalog(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func seedCatalog(db *sql.DB) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	for _, product := range seedProducts {
		if err := insertProduct(db, product); err != nil {
			return err
		}
	}
	return nil
}

func insertProduct(db *sql.DB, product Product) error {
	details, err := json.Marshal(productDetails{
		Alt: product.Alt, Badge: product.Badge, Rating: product.Rating, Reviews: product.Reviews,
		LongDescription: product.LongDescription, Options: product.Options, Specs: product.Specs,
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(`INSERT INTO products (id, name, category, category_key, price, old_price, image, description, is_new, data)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		product.ID, product.Name, product.Category, categoryKey(product.Category), product.Price,
		product.OldPrice, product.Image, product.Description, product.IsNew, details)
	return err
}

func scanProduct(row interface{ Scan(...any) error }) (Product, error) {
	var product Product
	var oldPrice sql.NullInt64
	var isNew int
	var data string
	err := row.Scan(&product.ID, &product.Name, &product.Category, &product.Price, &oldPrice,
		&product.Image, &product.Description, &isNew, &data)
	if err != nil {
		return Product{}, err
	}
	if oldPrice.Valid {
		value := int(oldPrice.Int64)
		product.OldPrice = &value
	}
	product.IsNew = isNew == 1
	if err := json.Unmarshal([]byte(data), &product); err != nil {
		return Product{}, err
	}
	if product.Options == nil {
		product.Options = []string{}
	}
	if product.Specs == nil {
		product.Specs = map[string]string{}
	}
	return product, nil
}
