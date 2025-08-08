package models

type Product struct {
    ID          uint    `gorm:"primaryKey" json:"id"`
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
    Stock       int     `json:"stock"`
    SellerID    uint    `json:"seller_id"`
    Seller      User    `gorm:"foreignKey:SellerID" json:"-"`
}