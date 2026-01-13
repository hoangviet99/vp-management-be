package respond

import "github.com/hoangviet99/vp-management-be/constant"

type Respond struct {
	Code    int         `json:"code,omitempty"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func InternalServerError() Respond {
	return Respond{
		Code:    constant.INTERNAL_SERVER_ERROR,
		Message: "Internal error",
		Data:    nil,
	}
}

type PaginationResponse struct {
	Limit     int         `json:"limit"   swaggertype:"primitive,string"`
	Page      int         `json:"page"`
	TotalPage int         `json:"total_page"`
	Total     int64       `json:"total"`
	Items     interface{} `json:"items"`
}
