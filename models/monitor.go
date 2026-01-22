package models

import (
	"admin-monitoring-db/config"
)

// Struct untuk tabel di dashboard
type TableMetric struct {
	TableName string
	SizeMB    float64
}

// Hanya monitor database admin_monitoring
func GetDatabaseMetrics() ([]TableMetric, error) {
	// Query baca tabel di database yang aktif (DB_NAME dari .env)
	rows, err := config.DB.Query(`
		SELECT 
			table_name,
			ROUND((data_length + index_length) / 1024 / 1024, 2) AS size_mb
		FROM information_schema.tables
		WHERE table_schema = DATABASE()
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []TableMetric
	for rows.Next() {
		var m TableMetric
		if err := rows.Scan(&m.TableName, &m.SizeMB); err != nil {
			return nil, err
		}
		metrics = append(metrics, m)
	}

	return metrics, nil
}
