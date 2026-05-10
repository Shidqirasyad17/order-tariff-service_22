package service

import (
	"fmt"
	"math/rand"
	"time"
)

func (s *orderService) GenerateAWB(cityName string) string {
	
	kodeKota, err := s.repo.GetCityCode(cityName)
	if err != nil {
		kodeKota = "xxx"
	}

	timestamp := time.Now().Format("020106150405") //(ddmmyyhhmmss)

	//karakter acak
	const karakter = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	randomBytes := make([]byte, 4)
	rand.Read(randomBytes)
	for i, b := range randomBytes {
		randomBytes[i] = karakter[b%byte(len(karakter))]
	}

	return fmt.Sprintf("%s%s%s", kodeKota, timestamp, string(randomBytes))
}
