package utils

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// Pagination adalah bentuk standar metadata pagination pada response list,
// dipakai di semua endpoint yang mendukung ?page= & ?limit=.
type Pagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

// ParsePagination membaca query param "page" & "limit" dari fiber.Ctx,
// lalu mengembalikan page, limit, dan offset yang siap dipakai di query GORM.
// Default: page=1, limit=10. Limit dibatasi maksimal 100 agar query tidak berat.
func ParsePagination(c *fiber.Ctx) (page int, limit int, offset int) {
	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err = strconv.Atoi(c.Query("limit", "10"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	offset = (page - 1) * limit
	return page, limit, offset
}

// BuildPagination membentuk metadata pagination (termasuk total_pages)
// dari page, limit, dan total data yang didapat dari query Count().
func BuildPagination(page, limit int, total int64) Pagination {
	var totalPages int64
	if limit > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}

	return Pagination{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}
