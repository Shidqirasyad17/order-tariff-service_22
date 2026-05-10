package service

import (
	"order-tariff-service/internal/domain"
)

const (
	PembagiVolumetrik = 6000
	HargaPerKg        = 5000
)

func (s *orderService) hitungTotalTarif(req domain.OrderRequest, dist float64) float64 {
	//menghitung berat volumetrik dan aktual
	volumetrik := (req.Package.Length * req.Package.Width * req.Package.Height) / PembagiVolumetrik
	beratYangDigunakan := req.Package.ActualWeight
	if volumetrik >= req.Package.ActualWeight {
		beratYangDigunakan = volumetrik
	}

	//biaya berdasaran jarak
	var BiayaJarak float64
	switch {
	case dist <= 10:
		BiayaJarak = 7000
	case dist <= 50:
		BiayaJarak = 14000
	case dist <= 100:
		BiayaJarak = 20000
	default:
		BiayaJarak = 30000
	}

	//hitung total tarif
	total := BiayaJarak + (beratYangDigunakan * HargaPerKg)

	switch req.ServiceType {
	case domain.ServiceTypeExpress:
		total += 5000
	case domain.ServiceTypeKargo:
		if beratYangDigunakan < 10 {
			total = (10 * HargaPerKg) - 3000
		} else {
			total -= 3000
		}
	}

	if req.HasInsurance {
		total += 5000
	}
	if req.HasPacking {
		total += 3000
	}

	return total
}
