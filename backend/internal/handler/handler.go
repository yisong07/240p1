package handler

import (
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/react-go-mvp/backend/internal/config"
	"github.com/react-go-mvp/backend/internal/pkg/jwt"
	"github.com/react-go-mvp/backend/internal/pkg/response"
	"github.com/react-go-mvp/backend/internal/service"
)

var cfg = config.Load()

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		authService: service.NewAuthService(),
	}
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req service.LoginRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "参数错误")
	}

	if strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" {
		return response.BadRequest(c, "用户名和密码不能为空")
	}

	resp, err := h.authService.Login(req)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, resp)
}

func (h *AuthHandler) GetUserInfo(c echo.Context) error {
	userID := jwt.GetUserIDFromContext(c)
	user, err := h.authService.GetUserInfo(userID)
	if err != nil {
		return response.InternalServerError(c, "获取用户信息失败")
	}

	return response.Success(c, user)
}

type DepartmentHandler struct {
	deptService *service.DepartmentService
}

func NewDepartmentHandler() *DepartmentHandler {
	return &DepartmentHandler{
		deptService: service.NewDepartmentService(),
	}
}

func (h *DepartmentHandler) List(c echo.Context) error {
	depts, err := h.deptService.List()
	if err != nil {
		return response.InternalServerError(c, "获取部门列表失败")
	}

	return response.Success(c, depts)
}

func (h *DepartmentHandler) Get(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "无效的部门ID")
	}

	dept, err := h.deptService.GetByID(uint(id))
	if err != nil {
		return response.NotFound(c, "部门不存在")
	}

	return response.Success(c, dept)
}

type HeadcountHandler struct {
	hcService *service.HeadcountService
}

func NewHeadcountHandler() *HeadcountHandler {
	return &HeadcountHandler{
		hcService: service.NewHeadcountService(),
	}
}

func (h *HeadcountHandler) GetSummary(c echo.Context) error {
	yearStr := c.QueryParam("year")
	year := 0
	if yearStr != "" {
		if y, err := strconv.Atoi(yearStr); err == nil {
			year = y
		}
	}

	summary, err := h.hcService.GetSummary(year)
	if err != nil {
		return response.InternalServerError(c, "获取编制汇总失败")
	}

	return response.Success(c, summary)
}

func (h *HeadcountHandler) GetDepartmentDetail(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "无效的部门ID")
	}

	yearStr := c.QueryParam("year")
	year := 0
	if yearStr != "" {
		if y, err := strconv.Atoi(yearStr); err == nil {
			year = y
		}
	}

	budget, err := h.hcService.GetDepartmentDetail(uint(id), year)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, budget)
}

func (h *HeadcountHandler) GetDepartmentPositions(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "无效的部门ID")
	}

	positions, err := h.hcService.GetPositionsByDepartment(uint(id))
	if err != nil {
		return response.InternalServerError(c, "获取岗位列表失败")
	}

	return response.Success(c, positions)
}

type HeadcountRequestHandler struct {
	requestService *service.HeadcountRequestService
}

func NewHeadcountRequestHandler() *HeadcountRequestHandler {
	return &HeadcountRequestHandler{
		requestService: service.NewHeadcountRequestService(),
	}
}

func (h *HeadcountRequestHandler) Create(c echo.Context) error {
	var req service.CreateRequestRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "参数错误")
	}

	if req.DepartmentID == 0 || req.PositionID == 0 {
		return response.BadRequest(c, "部门和岗位不能为空")
	}

	if req.ExpectedHeadcount <= 0 {
		return response.BadRequest(c, "招聘人数必须大于0")
	}

	userID := jwt.GetUserIDFromContext(c)
	request, err := h.requestService.Create(userID, req)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, request)
}

func (h *HeadcountRequestHandler) GetMyRequests(c echo.Context) error {
	page := 1
	pageSize := 10

	if pageStr := c.QueryParam("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if sizeStr := c.QueryParam("page_size"); sizeStr != "" {
		if s, err := strconv.Atoi(sizeStr); err == nil && s > 0 && s <= 100 {
			pageSize = s
		}
	}

	status := c.QueryParam("status")
	userID := jwt.GetUserIDFromContext(c)

	requests, total, err := h.requestService.GetMyRequests(userID, status, page, pageSize)
	if err != nil {
		return response.InternalServerError(c, "获取申请列表失败")
	}

	return response.SuccessWithPage(c, requests, total, page, pageSize)
}

func (h *HeadcountRequestHandler) GetApprovalList(c echo.Context) error {
	page := 1
	pageSize := 10

	if pageStr := c.QueryParam("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if sizeStr := c.QueryParam("page_size"); sizeStr != "" {
		if s, err := strconv.Atoi(sizeStr); err == nil && s > 0 && s <= 100 {
			pageSize = s
		}
	}

	status := c.QueryParam("status")

	requests, total, err := h.requestService.GetApprovalList(status, page, pageSize)
	if err != nil {
		return response.InternalServerError(c, "获取审批列表失败")
	}

	return response.SuccessWithPage(c, requests, total, page, pageSize)
}

func (h *HeadcountRequestHandler) Get(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "无效的申请ID")
	}

	request, err := h.requestService.GetByID(uint(id))
	if err != nil {
		return response.NotFound(c, "申请不存在")
	}

	return response.Success(c, request)
}

func (h *HeadcountRequestHandler) Approve(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "无效的申请ID")
	}

	var req service.ApproveRequest
	if err := c.Bind(&req); err != nil {
		req = service.ApproveRequest{}
	}

	userID := jwt.GetUserIDFromContext(c)
	err = h.requestService.Approve(uint(id), userID, req)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, map[string]string{"message": "审批通过"})
}

func (h *HeadcountRequestHandler) Reject(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "无效的申请ID")
	}

	var req service.ApproveRequest
	if err := c.Bind(&req); err != nil {
		req = service.ApproveRequest{}
	}

	userID := jwt.GetUserIDFromContext(c)
	err = h.requestService.Reject(uint(id), userID, req)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, map[string]string{"message": "已驳回"})
}

func (h *HeadcountRequestHandler) Release(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "无效的申请ID")
	}

	userID := jwt.GetUserIDFromContext(c)
	err = h.requestService.Release(uint(id), userID)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, map[string]string{"message": "已释放"})
}

type AuditLogHandler struct {
	logService *service.AuditLogService
}

func NewAuditLogHandler() *AuditLogHandler {
	return &AuditLogHandler{
		logService: service.NewAuditLogService(),
	}
}

func (h *AuditLogHandler) List(c echo.Context) error {
	page := 1
	pageSize := 20

	if pageStr := c.QueryParam("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if sizeStr := c.QueryParam("page_size"); sizeStr != "" {
		if s, err := strconv.Atoi(sizeStr); err == nil && s > 0 && s <= 100 {
			pageSize = s
		}
	}

	var requestID uint
	if reqIDStr := c.QueryParam("request_id"); reqIDStr != "" {
		if reqID, err := strconv.ParseUint(reqIDStr, 10, 32); err == nil {
			requestID = uint(reqID)
		}
	}

	logs, total, err := h.logService.List(requestID, page, pageSize)
	if err != nil {
		return response.InternalServerError(c, "获取审计日志失败")
	}

	return response.SuccessWithPage(c, logs, total, page, pageSize)
}
