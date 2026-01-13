package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/hoangviet99/vp-management-be/constant"
	"github.com/hoangviet99/vp-management-be/contexts"
	contextHelper "github.com/hoangviet99/vp-management-be/helpers/context"
	"github.com/hoangviet99/vp-management-be/helpers/respond"
	"github.com/hoangviet99/vp-management-be/helpers/utils"
	"github.com/hoangviet99/vp-management-be/models"
	request "github.com/hoangviet99/vp-management-be/request/department"
)

type DepartmentController struct {
	svCtx *contexts.ServiceContext
}

func NewDepartmentController(svCtx *contexts.ServiceContext) *DepartmentController {
	return &DepartmentController{svCtx: svCtx}
}

// List godoc
//
//	@Summary	Get list department master
//	@Schemes
//	@Description	Get list department master
//	@Tags			Department
//	@Accept			json
//	@Produce		json
//	@Param			x-token	header		string				true	"header x-token"
//	@Param			request	query		request.ListRequest	true	"query params"
//	@Success		200		{object}	[]models.Department
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/v1/departments [get]
func (sc *DepartmentController) List(c *gin.Context) {
	var req request.ListRequest
	err := c.ShouldBindWith(&req, binding.Query)
	if err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_INVALID_REQUEST, "Invalid request", err)
		return
	}
	ctx := c.Request.Context()
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("limit", "10")
	pageSizeInt, _ := strconv.Atoi(pageSize)
	pageInt, _ := strconv.Atoi(page)
	offset := (pageInt - 1) * pageSizeInt

	conditions := make(map[string]any)
	if req.Keyword != nil {
		conditions["OR"] = []map[string]any{
			{"department_cd" + constant.CONDITION_LIKE: *req.Keyword},
			{"department_name" + constant.CONDITION_LIKE: *req.Keyword},
		}
	}

	departmentPaginate := sc.svCtx.DepartmentRepo.Paginate(ctx, conditions, []string{}, pageSizeInt, offset, req.Sort)
	c.JSON(http.StatusOK, departmentPaginate)
}

// Create godoc
//
//	@Summary	Create shipping department master
//	@Schemes
//	@Description	Create shipping department master
//	@Tags			Department
//	@Accept			json
//	@Produce		json
//	@Param			x-token	header		string					true	"header x-token"
//	@Param			request	body		request.CreateRequest	true	"query params"
//	@Success		201		{object}	models.Department
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/v1/departments [post]
func (sc *DepartmentController) Create(c *gin.Context) {
	var req request.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_INVALID_REQUEST, "Invalid request", err)
		return
	}

	startDate, err := time.Parse(req.StartDate, constant.DB_DATE)
	if err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_INVALID_DATE, "Invalid 'start_date' format", err)
		return
	}
	endDate, err := time.Parse(req.EndDate, constant.DB_DATE)
	if err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_INVALID_DATE, "Invalid 'end_date' format", err)
		return
	}

	userCtx := contextHelper.GetUserFromContext(c)

	department := models.Department{
		DepartmentCd:   req.DepartmentCd,
		DepartmentName: req.DepartmentName,
		CompanyCd:      req.CompanyCd,
		StartDate:      startDate,
		EndDate:        endDate,
		Level:          req.Level,
		ParentCd:       req.ParentCd,
		CreatedAt:      time.Now(),
		CreatedBy:      userCtx.ID.String(),
	}
	ctx := c.Request.Context()
	if err := sc.svCtx.DepartmentRepo.Create(ctx, &department); err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_CREATE_FAILED, "Create failed", err)
		return
	}

	c.JSON(http.StatusCreated, respond.Success(map[string]interface{}{"id": department.ID}, "Created successfully"))
}

// Update godoc
//
//	@Summary	Update shipping department master
//	@Schemes
//	@Description	Update shipping department master
//	@Tags			Department
//	@Accept			json
//	@Produce		json
//	@Param			x-token	header		string					true	"header x-token"
//	@Param			id		path		int						true	"Department ID"
//	@Param			request	body		request.UpdateRequest	true	"query params"
//	@Success		200		{object}	models.Department
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/v1/departments/{id} [put]
func (sc *DepartmentController) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_INVALID_REQUEST, "Invalid request", err)
		return
	}

	var req request.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_INVALID_REQUEST, "Invalid request", err)
		return
	}

	ctx := c.Request.Context()
	userCtx := contextHelper.GetUserFromContext(c)
	updateData := make(map[string]interface{})

	if req.StartDate != nil {
		startDate, err := time.Parse(*req.StartDate, constant.DB_DATE)
		if err != nil {
			utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_INVALID_DATE, "Invalid 'start_date' format", err)
			return
		}
		updateData["start_date"] = startDate
	}

	if req.EndDate != nil {
		endDate, err := time.Parse(*req.EndDate, constant.DB_DATE)
		if err != nil {
			utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_INVALID_DATE, "Invalid 'end_date' format", err)
			return
		}
		updateData["end_date"] = endDate
	}

	if req.DepartmentCd != nil {
		updateData["department_cd"] = *req.DepartmentCd
	}

	if req.DepartmentName != nil {
		updateData["department_name"] = *req.DepartmentName
	}

	if req.CompanyCd != nil {
		updateData["company_cd"] = *req.CompanyCd
	}

	if req.Level != nil {
		updateData["level"] = *req.Level
	}

	if req.ParentCd != nil {
		updateData["parent_cd"] = *req.ParentCd
	}

	updateData["updated_at"] = time.Now()
	updateData["update_by"] = userCtx.ID.String()

	if err := sc.svCtx.DepartmentRepo.UpdateFields(ctx, map[string]any{"id": id}, updateData); err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_UPDATE_FAILED, "Update failed", err)
		return
	}

	c.JSON(http.StatusOK, respond.Success(nil, "Updated successfully"))
}

// Delete godoc
//
//	@Summary	Delete shipping department master
//	@Schemes
//	@Description	Delete shipping department master
//	@Tags			Department
//	@Accept			json
//	@Produce		json
//	@Param			x-token	header	string	true	"header x-token"
//	@Param			id		path	int		true	"Department ID"
//	@Success		204
//	@Failure		400	{object}	map[string]interface{}
//	@Router			/v1/departments/{id} [delete]
func (sc *DepartmentController) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_INVALID_DATE, "Invalid request", err)
		return
	}

	ctx := c.Request.Context()
	if err := sc.svCtx.DepartmentRepo.DeleteWhere(ctx, map[string]any{
		"id": id,
	}); err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_DELETE_FAILED, "Delete failed", err)
		return
	}

	c.JSON(http.StatusOK, respond.Success(nil, "Deleted successfully"))
}

// Detail godoc
//
//	@Summary	Get shipping department master detail
//	@Schemes
//	@Description	Get shipping department master detail
//	@Tags			Department
//	@Accept			json
//	@Produce		json
//	@Param			x-token	header		string	true	"header x-token"
//	@Param			id		path		int		true	"Department ID"
//	@Success		200		{object}	models.Department
//	@Failure		400		{object}	map[string]interface{}
//	@Failure		404		{object}	map[string]interface{}
//	@Router			/v1/departments/{id} [get]
func (sc *DepartmentController) Detail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_INVALID_DATE, "Invalid request", err)
		return
	}

	ctx := c.Request.Context()
	department, err := sc.svCtx.DepartmentRepo.FindOne(ctx, map[string]any{"id": id}, []string{})

	if err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_INVALID_DATE, "Invalid request", err)
		return
	}

	c.JSON(http.StatusOK, respond.Success(department, "Successfully"))
}

// ListCommon godoc
//
//	@Summary	Get list common department master
//	@Schemes
//	@Description	Get list common department master
//	@Tags			Department
//	@Accept			json
//	@Produce		json
//	@Param			x-token	header		string	true	"header x-token"
//	@Success		200		{object}	[]models.Department
//	@Failure		400		{object}	map[string]interface{}
//	@Router			/v1/departments/list-common [get]
func (sc *DepartmentController) ListCommon(c *gin.Context) {
	ctx := c.Request.Context()
	departments, err := sc.svCtx.DepartmentRepo.Find(ctx, map[string]any{}, []string{}, 0, 0)
	if err != nil {
		utils.ReturnCustomError(c, sc.svCtx, constant.ERROR_PREFIX_DEPARTMENT, constant.ERROR_NOT_FOUND, "Get list m_department failed", err)
		return
	}

	c.JSON(http.StatusOK, respond.Success(departments, "Successfully"))
}
