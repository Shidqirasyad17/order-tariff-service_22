package service

import (
	"order-tariff-service/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHitungTotalTarif(t *testing.T) {
	svc := &orderService{}

	req := domain.OrderRequest{
		Package:     domain.Paket{Length: 10, Width: 10, Height: 10, ActualWeight: 1},
		ServiceType: "REGULAR",
	}

	hasil := svc.hitungTotalTarif(req, 10.0)

	assert.Greater(t, hasil, 0.0)
}
