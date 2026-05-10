package service

import (
	"order-tariff-service/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHitungETA(t *testing.T) {
	svc := &orderService{} // Inisialisasi struct langsung

	// Test Case 1: Express (Jarak manapun harusnya cepat)
	eta1 := svc.hitungETA(domain.ServiceTypeExpress, 1000.0)
	assert.Equal(t, "1-2 Hari", eta1)

	// Test Case 2: Regular Jarak Dekat
	eta2 := svc.hitungETA(domain.ServiceTypeRegular, 50.0)
	assert.Equal(t, "2-3 Hari", eta2)

	// Test Case 3: Kargo Jarak Jauh
	eta3 := svc.hitungETA(domain.ServiceTypeKargo, 600.0)
	assert.Equal(t, "5-7 Hari", eta3)
}
