package models

type Payment struct {
    ID          uint    `gorm:"primaryKey" json:"id"`
    OrderID     uint    `json:"order_id"`
    Order       Order   `gorm:"foreignKey:OrderID" json:"-"`
    Amount      float64 `json:"amount"`
    Method      string  `json:"method"` // "credit_card", "bank_transfer", "e_wallet"
    Status      string  `json:"status"` // "pending", "success", "failed"
    PaymentDate string  `json:"payment_date"`
}