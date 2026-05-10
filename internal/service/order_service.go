package service

import (
	"order-tariff-service/internal/domain"
)

type orderService struct {
	repo domain.OrderRepository
}

func NewOrderService(r domain.OrderRepository) domain.OrderService {
	return &orderService{
		repo: r,
	}
}

func (s *orderService) CreateOrder(req domain.OrderRequest) (domain.OrderResponse, error) {

	dist, err := s.repo.GetDistance(req.Sender.Coordinate, req.Recipient.Coordinate)
	if err != nil {
		dist = 0.0
	}
	tarifTotal := s.hitungTotalTarif(req, dist)
	awb := s.GenerateAWB(req.Sender.City)
	eta := s.hitungETA(req.ServiceType, dist)

	return domain.OrderResponse{
		AWB:        awb,
		TarifTotal: tarifTotal,
		Distance:   dist,
		ETA:        eta,
		Status:     "Shipment Created",
	}, nil
}
