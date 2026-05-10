package service

import (
	"order-tariff-service/internal/domain"
	"order-tariff-service/mocks"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestCreateOrder_FullFlow(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockOrderRepository(ctrl)

	// Mock semua panggilan repo yang ada di CreateOrder
	// Di dalam TestCreateOrder_FullFlow
	mockRepo.EXPECT().GetDistance(gomock.Any(), gomock.Any()).Return(10.0, nil).AnyTimes()
	mockRepo.EXPECT().GetCityCode(gomock.Any()).Return("JKT", nil).AnyTimes()
	mockRepo.EXPECT().SaveOrder(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()

	svc := NewOrderService(mockRepo)
	req := domain.OrderRequest{ServiceType: "REGULAR"}

	res, err := svc.CreateOrder(req)

	assert.NoError(t, err)
	assert.Equal(t, "JKT", res.AWB[:3]) 
	assert.NotEmpty(t, res.ETA)
}
