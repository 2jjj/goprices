package database

import "time"

type TrackedProduct struct {
	ID            int64     `db:"id"`
	UserID        string    `db:"discord_user_id"`
	ChannelID     string    `db:"discord_channel_id"`
	URL           string    `db:"url"`
	Site          string    `db:"site"`
	ProductName   string    `db:"product_name"`
	CurrentPrice  float64   `db:"current_price"`
	NotifyPrice   float64   `db:"notify_price"`
	NotifyEnabled bool      `db:"notify_enabled"`
	Active        bool      `db:"active"`
	CreatedAt     time.Time `db:"created_at"`
}

type PriceRecord struct {
	ID        int64     `db:"id"`
	ProductID int64     `db:"product_id"`
	Price     float64   `db:"price"`
	Currency  string    `db:"currency"`
	ScrapedAt time.Time `db:"scraped_at"`
}
