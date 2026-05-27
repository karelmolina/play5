package utils

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type PaginationParams struct {
	Page    int64
	PerPage int64
	Offset  int64
}

func GetPaginationParams(c fiber.Ctx) PaginationParams {
	page, err := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	if err != nil || page < 1 {
		page = 1
	}

	perPage, err := strconv.ParseInt(c.Query("per_page", "20"), 10, 64)
	if err != nil || perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}

	return PaginationParams{
		Page:    page,
		PerPage: perPage,
		Offset:  (page - 1) * perPage,
	}
}

func BuildPaginatedResponse(data interface{}, page, perPage, total int64) fiber.Map {
	totalPages := total / perPage
	if total%perPage > 0 {
		totalPages++
	}

	return fiber.Map{
		"data": data,
		"meta": fiber.Map{
			"page":        page,
			"per_page":    perPage,
			"total":       total,
			"total_pages": totalPages,
		},
	}
}
