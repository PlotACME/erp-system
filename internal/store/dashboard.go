package store

import (
	"context"

	"github.com/acme/erp/internal/domain"
)

func (s *Store) Dashboard(ctx context.Context) (domain.DashboardSummary, error) {
	productCount, err := s.CountProducts(ctx)
	if err != nil {
		return domain.DashboardSummary{}, err
	}
	familyCount, err := s.CountProductFamilies(ctx)
	if err != nil {
		return domain.DashboardSummary{}, err
	}
	orderCount, err := s.CountOrders(ctx)
	if err != nil {
		return domain.DashboardSummary{}, err
	}
	revenue, err := s.RevenueCents(ctx)
	if err != nil {
		return domain.DashboardSummary{}, err
	}
	statusStats, err := s.CountOrdersByStatus(ctx)
	if err != nil {
		return domain.DashboardSummary{}, err
	}
	var pending int
	for _, stat := range statusStats {
		if stat.Status == domain.OrderPending {
			pending = stat.Count
		}
	}
	recentOrders, err := s.ListOrders(ctx, 5)
	if err != nil {
		return domain.DashboardSummary{}, err
	}
	lowStock, err := s.LowStockProducts(ctx, 20, 5)
	if err != nil {
		return domain.DashboardSummary{}, err
	}
	return domain.DashboardSummary{
		ProductCount:      productCount,
		FamilyCount:       familyCount,
		OrderCount:        orderCount,
		PendingOrderCount: pending,
		RevenueCents:      revenue,
		LowStockCount:     len(lowStock),
		RecentOrders:      recentOrders,
		LowStockProducts:  lowStock,
		OrdersByStatus:    statusStats,
	}, nil
}
