package pagination

import (
	"net/url"
	"strconv"
)

type Pagination struct {
	Limit int `json:"limit"`

	Page       int `json:"page"`
	TotalPages int `json:"total_pages"`

	TotalRows int64 `json:"total_rows"`
	Rows      any   `json:"rows"`

	Query map[string]string `json:"queries,omitempty"`
}

func NewPagination(queries ...url.Values) *Pagination {
	var query url.Values
	if len(queries) > 0 {
		query = queries[0]
	}

	if query == nil {
		return &Pagination{
			Query: make(map[string]string),
		}
	}

	limitStr := query.Get("limit")
	pageStr := query.Get("page")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return &Pagination{
		Limit: limit,
		Page:  page,
		Query: make(map[string]string),
	}
}

func (p *Pagination) GetOffset() int {
	return (p.GetPage() - 1) * p.GetLimit()
}

func (p *Pagination) GetPage() int {
	if p.Page <= 0 {
		p.Page = 1
	}
	return p.Page
}

func (p *Pagination) GetLimit() int {
	if p.Limit <= 0 {
		p.Limit = 10
	}
	if p.Limit > 100 {
		p.Limit = 100
	}
	return p.Limit
}

func (p *Pagination) QueryAdd(key, value string) {
	if p.Query == nil {
		p.Query = make(map[string]string)
	}
	p.Query[key] = value
}

func (p *Pagination) QueryHas(key string) bool {
	if p.Query == nil {
		return false
	}
	_, ok := p.Query[key]
	return ok
}

func (p *Pagination) QueryGet(key string) string {
	if p.Query == nil {
		return ""
	}
	return p.Query[key]
}

func (p *Pagination) ToQueryStr() string {
	query := url.Values{}
	query.Set("limit", strconv.Itoa(p.GetLimit()))
	query.Set("page", strconv.Itoa(p.GetPage()))

	// add other query parameters
	if p.Query != nil {
		for k, v := range p.Query {
			query.Set(k, v)
		}
	}

	return query.Encode()
}
