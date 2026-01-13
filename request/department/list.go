package department

type ListRequest struct {
	Page    int     `form:"page"`
	Limit   int     `form:"limit"`
	Sort    string  `form:"sort"`
	Keyword *string `form:"keyword"`
}
