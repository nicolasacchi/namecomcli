package client

import "fmt"

// PageParams controls pagination for list endpoints.
type PageParams struct {
	Page    int
	PerPage int
}

// Query returns the query string for pagination parameters.
func (p PageParams) Query() string {
	if p.Page == 0 && p.PerPage == 0 {
		return ""
	}
	q := "?"
	if p.PerPage > 0 {
		q += fmt.Sprintf("perPage=%d", p.PerPage)
	}
	if p.Page > 0 {
		if q != "?" {
			q += "&"
		}
		q += fmt.Sprintf("page=%d", p.Page)
	}
	return q
}
