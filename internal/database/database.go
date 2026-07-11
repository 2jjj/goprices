package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

var schema = `
CREATE TABLE IF NOT EXISTS tracked_products (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    discord_user_id     TEXT NOT NULL,
    discord_channel_id  TEXT NOT NULL,
    url                 TEXT NOT NULL,
    site                TEXT NOT NULL,
    product_name        TEXT NOT NULL DEFAULT '',
    current_price       REAL NOT NULL DEFAULT 0.0,
    notify_price        REAL NOT NULL DEFAULT 0.0,
    notify_enabled      BOOLEAN NOT NULL DEFAULT 0,
    active              BOOLEAN NOT NULL DEFAULT 1,
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS price_records (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    product_id INTEGER NOT NULL REFERENCES tracked_products(id),
    price      REAL NOT NULL,
    currency   TEXT NOT NULL DEFAULT 'BRL',
    scraped_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_price_records_product_id ON price_records(product_id);
CREATE INDEX IF NOT EXISTS idx_price_records_scraped_at ON price_records(scraped_at);
CREATE INDEX IF NOT EXISTS idx_tracked_products_url ON tracked_products(url);
`

func New(dbPath string) (*sqlx.DB, error) {
	db, err := sqlx.Connect("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar ao SQLite: %w", err)
	}

	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("falha ao criar tabelas: %w", err)
	}

	return db, nil
}

func InsertProduct(db *sqlx.DB, p TrackedProduct) (int64, error) {
	result, err := db.Exec(
		`INSERT INTO tracked_products (discord_user_id, discord_channel_id, url, site, product_name, current_price)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		p.UserID, p.ChannelID, p.URL, p.Site, p.ProductName, p.CurrentPrice,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func InsertPrice(db *sqlx.DB, pr PriceRecord) error {
	_, err := db.Exec(
		`INSERT INTO price_records (product_id, price, currency) VALUES (?, ?, ?)`,
		pr.ProductID, pr.Price, pr.Currency,
	)
	return err
}

func GetPriceHistory(db *sqlx.DB, productID int64) ([]PriceRecord, error) {
	var records []PriceRecord
	err := db.Select(
		&records,
		`SELECT id, product_id, price, currency, scraped_at
		 FROM price_records
		 WHERE product_id = ?
		 ORDER BY scraped_at ASC`,
		productID,
	)
	return records, err
}

func GetProductByURL(db *sqlx.DB, url string) (*TrackedProduct, error) {
	var p TrackedProduct
	err := db.Get(&p, `SELECT * FROM tracked_products WHERE url = ? AND active = 1 LIMIT 1`, url)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func GetProductByID(db *sqlx.DB, id int64) (*TrackedProduct, error) {
	var p TrackedProduct
	err := db.Get(&p, `SELECT * FROM tracked_products WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func UpdateProductPrice(db *sqlx.DB, id int64, price float64) error {
	_, err := db.Exec(
		`UPDATE tracked_products SET current_price = ? WHERE id = ?`,
		price, id,
	)
	return err
}

func GetActiveProducts(db *sqlx.DB) ([]TrackedProduct, error) {
	var products []TrackedProduct
	err := db.Select(&products, `SELECT * FROM tracked_products WHERE active = 1`)
	return products, err
}

func GetProductsWithAlerts(db *sqlx.DB) ([]TrackedProduct, error) {
	var products []TrackedProduct
	err := db.Select(&products,
		`SELECT * FROM tracked_products WHERE active = 1 AND notify_enabled = 1 AND notify_price > 0`)
	return products, err
}

func DeactivateProduct(db *sqlx.DB, id int64) error {
	_, err := db.Exec(`UPDATE tracked_products SET active = 0 WHERE id = ?`, id)
	return err
}

func SetNotifyPrice(db *sqlx.DB, id int64, price float64) error {
	_, err := db.Exec(
		`UPDATE tracked_products SET notify_price = ?, notify_enabled = 1 WHERE id = ?`,
		price, id,
	)
	return err
}

func DisableNotify(db *sqlx.DB, id int64) error {
	_, err := db.Exec(
		`UPDATE tracked_products SET notify_enabled = 0, notify_price = 0 WHERE id = ?`,
		id,
	)
	return err
}

func GetLowestPrice(db *sqlx.DB, productID int64) (float64, error) {
	var price float64
	err := db.Get(&price,
		`SELECT MIN(price) FROM price_records WHERE product_id = ?`, productID)
	return price, err
}

func GetHighestPrice(db *sqlx.DB, productID int64) (float64, error) {
	var price float64
	err := db.Get(&price,
		`SELECT MAX(price) FROM price_records WHERE product_id = ?`, productID)
	return price, err
}

func GetPriceCount(db *sqlx.DB, productID int64) (int, error) {
	var count int
	err := db.Get(&count,
		`SELECT COUNT(*) FROM price_records WHERE product_id = ?`, productID)
	return count, err
}
