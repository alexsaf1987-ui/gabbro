package domain

import "time"

// OrderSummary — краткая строка заказа для dashboard/списка (API.md §6.4/§6.12).
type OrderSummary struct {
	ID           int64
	Number       string
	CustomerName string
	Phone        string
	TotalMinor   int64
	Status       OrderStatus
	CreatedAt    time.Time
}

// DashboardStats — статистика admin-dashboard (API.md §6.4).
type DashboardStats struct {
	NewOrders      int64
	PendingReviews int64
	ActiveProducts int64
	TotalOrders    int64
	RecentOrders   []OrderSummary
}
