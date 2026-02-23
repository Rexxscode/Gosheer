package support

import "math"

type Pagination struct {
	Page     int
	PerPage  int
	Total    int64
	LastPage int
	HasPrev  bool
	HasNext  bool
	PrevPage int
	NextPage int
}

func NormalizePage(page int) int {
	if page < 1 {
		return 1
	}

	return page
}

func NewPagination(page, perPage int, total int64) Pagination {
	page = NormalizePage(page)
	if perPage < 1 {
		perPage = 10
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}
	if page > lastPage {
		page = lastPage
	}

	p := Pagination{
		Page:     page,
		PerPage:  perPage,
		Total:    total,
		LastPage: lastPage,
	}

	if page > 1 {
		p.HasPrev = true
		p.PrevPage = page - 1
	}
	if page < lastPage {
		p.HasNext = true
		p.NextPage = page + 1
	}

	return p
}
