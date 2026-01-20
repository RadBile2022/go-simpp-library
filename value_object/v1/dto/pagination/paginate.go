package pagination

import (
	"math"

	"gorm.io/gorm"
)

func Paginate(model any, pg *Pagination, db *gorm.DB) func(db *gorm.DB) *gorm.DB {
	var totalRows int64

	_ = db.
		Model(model).
		Count(&totalRows).
		Error

	pg.TotalRows = totalRows

	totalPages := int(math.Ceil(float64(totalRows) / float64(pg.GetLimit())))
	pg.TotalPages = totalPages

	return func(db *gorm.DB) *gorm.DB {
		return db.
			Offset(pg.GetOffset()).
			Limit(pg.GetLimit())
	}
}
