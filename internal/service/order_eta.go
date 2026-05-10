package service

import "order-tariff-service/internal/domain"

func (s *orderService) hitungETA(serviceType string, dist float64) string {
	switch serviceType {
	case domain.ServiceTypeExpress:
		//express
		if dist > 300 {
			return "1-2 Hari"
		}
		return "1 hari"
	case domain.ServiceTypeKargo:
		if dist > 500 {
			return "5-7 Hari"
		}
		return "3-5 Hari"
	case domain.ServiceTypeRegular:
		if dist > 200 {
			return "3-4 Hari"
		}
		return "2-3 Hari"
	default:
		return "Estimasi Tidak Ada"
	}
}
