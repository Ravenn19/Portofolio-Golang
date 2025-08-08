package models

type Order struct {
    ID         uint      `gorm:"primaryKey" json:"id"`
    UserID     uint      `json:"user_id"`
    User       User      `gorm:"foreignKey:UserID" json:"-"`
    Status     string    `json:"status"` // "pending", "paid", "shipped", "delivered", "cancelled"
    TotalPrice float64   `json:"total_price"`
    Items      []OrderItem `json:"items"`
}

type OrderItem struct {
    ID        uint    `gorm:"primaryKey" json:"id"`
    OrderID   uint    `json:"order_id"`
    ProductID uint    `json:"product_id"`
    Product   Product `gorm:"foreignKey:ProductID" json:"product"`
    Quantity  int     `json:"quantity"`
    Price     float64 `json:"price"`
}