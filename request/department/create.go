package department

type CreateRequest struct {
	DepartmentCd   string `json:"department_cd" binding:"required"`
	DepartmentName string `json:"department_name"`
	CompanyCd      string `json:"company_cd"`
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
	Level          int    `json:"level"`
	ParentCd       string `json:"parent_cd"`
}
