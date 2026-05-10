package postgres

import (
	"database/sql"
	"order-tariff-service/internal/domain"
)
type orderRepo struct{
	db *sql.DB
}

func (r *orderRepo) GetDistance(origin, dest domain.Koordinat) (float64, error) {
	var distance float64
	// ST_DistanceSphere menghitung jarak meter di permukaan bumi
	query := `SELECT ST_DistanceSphere(ST_MakePoint($1, $2), ST_MakePoint($3, $4)) / 1000`
	err := r.db.QueryRow(query, origin.Longitude, origin.Latitude, dest.Longitude, dest.Latitude).Scan(&distance)
	return distance, err
}
