package model

import "time"

type Product struct {
    ID          int64     `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Price       float64   `json:"price"`
    Stock       int       `json:"stock"`

    SKU         string    `json:"sku"`
    BrandID     *int64    `json:"brand_id"`
    BrandName    string   `json:"brand_name"`
    CategoryID   *int64   `json:"category_id"`
    CategoryName string   `json:"category_name"`

    Images      []string  `json:"images"`

    IsActive    bool      `json:"is_active"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}