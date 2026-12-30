package model

import "math"

// PaginationMeta menyimpan metadata halaman hasil query daftar data.
type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// PaginatedResult adalah pembungkus generik untuk data list beserta metadata pagination.
type PaginatedResult[T any] struct {
	Items []T            `json:"items"`
	Meta  PaginationMeta `json:"meta"`
}

// RoomFilter menyimpan kriteria pencarian dan pagination untuk daftar ruangan.
type RoomFilter struct {
	Search   string
	IsActive *bool
	Page     int
	Limit    int
}

// BookingFilter menyimpan kriteria filter dan pagination untuk daftar reservasi.
type BookingFilter struct {
	UserID     *int64
	RoomID     *int64
	ApproverID *int64
	Status     string
	Page       int
	Limit      int
}

// NormalizePagination memastikan nilai page >= 1 dan limit berada di rentang 1..100 (default 20).
func NormalizePagination(page, limit int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit
}

// NewPaginationMeta menghitung total halaman berdasarkan total baris dan limit per halaman.
func NewPaginationMeta(page, limit int, total int64) PaginationMeta {
	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}
	return PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}
