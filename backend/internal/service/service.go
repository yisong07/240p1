package service

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/react-go-mvp/backend/internal/config"
	"github.com/react-go-mvp/backend/internal/database"
	"github.com/react-go-mvp/backend/internal/model"
	"github.com/react-go-mvp/backend/internal/pkg/jwt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	_globalCfg *config.Config
	_cfgOnce   sync.Once
)

func getConfig() *config.Config {
	_cfgOnce.Do(func() {
		_globalCfg = config.Load()
	})
	return _globalCfg
}

type AuthService struct {
	db *gorm.DB
}

func NewAuthService() *AuthService {
	return &AuthService{db: database.GetDB()}
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token    string      `json:"token"`
	UserInfo *model.User `json:"user_info"`
}

func (s *AuthService) Login(req LoginRequest) (*LoginResponse, error) {
	var user model.User
	if err := s.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err
	}

	if !user.CheckPassword(req.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	cfg := getConfig()
	token, err := jwt.GenerateToken(&user, cfg)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:    token,
		UserInfo: &user,
	}, nil
}

func (s *AuthService) GetUserInfo(userID uint) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

type DepartmentService struct {
	db *gorm.DB
}

func NewDepartmentService() *DepartmentService {
	return &DepartmentService{db: database.GetDB()}
}

func (s *DepartmentService) List() ([]model.Department, error) {
	var depts []model.Department
	if err := s.db.Order("id asc").Find(&depts).Error; err != nil {
		return nil, err
	}
	return depts, nil
}

func (s *DepartmentService) GetByID(id uint) (*model.Department, error) {
	var dept model.Department
	if err := s.db.First(&dept, id).Error; err != nil {
		return nil, err
	}
	return &dept, nil
}

type HeadcountSummary struct {
	DepartmentID   uint   `json:"department_id"`
	DepartmentName string `json:"department_name"`
	TotalCount     int    `json:"total_count"`
	UsedCount      int    `json:"used_count"`
	RemainingCount int    `json:"remaining_count"`
	Utilization    string `json:"utilization"`
}

type HeadcountService struct {
	db *gorm.DB
}

func NewHeadcountService() *HeadcountService {
	return &HeadcountService{db: database.GetDB()}
}

func (s *HeadcountService) GetSummary(year int) ([]HeadcountSummary, error) {
	if year == 0 {
		year = time.Now().Year()
	}

	var budgets []model.HeadcountBudget
	err := s.db.
		Preload("Department").
		Where("year = ?", year).
		Find(&budgets).Error
	if err != nil {
		return nil, err
	}

	summaries := make([]HeadcountSummary, 0, len(budgets))
	for _, budget := range budgets {
		utilization := "0.00%"
		if budget.TotalCount > 0 {
			utilization = fmt.Sprintf("%.2f%%", float64(budget.UsedCount)/float64(budget.TotalCount)*100)
		}
		summaries = append(summaries, HeadcountSummary{
			DepartmentID:   budget.DepartmentID,
			DepartmentName: budget.Department.Name,
			TotalCount:     budget.TotalCount,
			UsedCount:      budget.UsedCount,
			RemainingCount: budget.RemainingCount,
			Utilization:    utilization,
		})
	}

	return summaries, nil
}

func (s *HeadcountService) GetDepartmentDetail(deptID uint, year int) (*model.HeadcountBudget, error) {
	if year == 0 {
		year = time.Now().Year()
	}

	var budget model.HeadcountBudget
	err := s.db.
		Preload("Department").
		Where("department_id = ? AND year = ?", deptID, year).
		First(&budget).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("未找到该部门的编制信息")
		}
		return nil, err
	}

	return &budget, nil
}

func (s *HeadcountService) GetPositionsByDepartment(deptID uint) ([]model.Position, error) {
	var positions []model.Position
	err := s.db.
		Where("department_id = ?", deptID).
		Find(&positions).Error
	if err != nil {
		return nil, err
	}
	return positions, nil
}

type CreateRequestRequest struct {
	DepartmentID      uint   `json:"department_id"`
	PositionID        uint   `json:"position_id"`
	Reason            string `json:"reason"`
	ExpectedHeadcount int    `json:"expected_headcount"`
}

type HeadcountRequestService struct {
	db *gorm.DB
}

func NewHeadcountRequestService() *HeadcountRequestService {
	return &HeadcountRequestService{db: database.GetDB()}
}

func (s *HeadcountRequestService) Create(requesterID uint, req CreateRequestRequest) (*model.HeadcountRequest, error) {
	var budget model.HeadcountBudget
	err := s.db.
		Where("department_id = ? AND year = ?", req.DepartmentID, time.Now().Year()).
		First(&budget).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("该部门没有编制预算")
		}
		return nil, err
	}

	if budget.RemainingCount < req.ExpectedHeadcount {
		return nil, errors.New("剩余编制不足")
	}

	var position model.Position
	if err := s.db.First(&position, req.PositionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("岗位不存在")
		}
		return nil, err
	}

	requestNo := fmt.Sprintf("HC%s", time.Now().Format("20060102150405"))

	request := &model.HeadcountRequest{
		RequestNo:         requestNo,
		DepartmentID:      req.DepartmentID,
		PositionID:        req.PositionID,
		RequesterID:       requesterID,
		Reason:            req.Reason,
		ExpectedHeadcount: req.ExpectedHeadcount,
		Status:            model.RequestStatusSubmitted,
	}

	if err := s.db.Create(request).Error; err != nil {
		return nil, err
	}

	auditLog := &model.AuditLog{
		RequestID: &request.ID,
		UserID:    requesterID,
		Action:    "submit",
		ToStatus:  model.RequestStatusSubmitted,
		Details:   fmt.Sprintf("提交占编申请: %s", request.RequestNo),
	}
	s.db.Create(auditLog)

	return request, nil
}

func (s *HeadcountRequestService) GetMyRequests(requesterID uint, status string, page, pageSize int) ([]model.HeadcountRequest, int64, error) {
	var requests []model.HeadcountRequest
	var total int64

	query := s.db.Model(&model.HeadcountRequest{}).
		Preload("Department").
		Preload("Position").
		Preload("Requester").
		Where("requester_id = ?", requesterID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&requests).Error
	if err != nil {
		return nil, 0, err
	}

	return requests, total, nil
}

func (s *HeadcountRequestService) GetApprovalList(status string, page, pageSize int) ([]model.HeadcountRequest, int64, error) {
	var requests []model.HeadcountRequest
	var total int64

	query := s.db.Model(&model.HeadcountRequest{}).
		Preload("Department").
		Preload("Position").
		Preload("Requester").
		Preload("Approver")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&requests).Error
	if err != nil {
		return nil, 0, err
	}

	return requests, total, nil
}

func (s *HeadcountRequestService) GetByID(id uint) (*model.HeadcountRequest, error) {
	var request model.HeadcountRequest
	err := s.db.
		Preload("Department").
		Preload("Position").
		Preload("Requester").
		Preload("Approver").
		First(&request, id).Error
	if err != nil {
		return nil, err
	}
	return &request, nil
}

type ApproveRequest struct {
	Comment string `json:"comment"`
}

func (s *HeadcountRequestService) Approve(id uint, approverID uint, req ApproveRequest) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var request model.HeadcountRequest
		if err := tx.First(&request, id).Error; err != nil {
			return errors.New("申请不存在")
		}

		if !request.CanApprove() {
			return errors.New("该申请无法审批")
		}

		var budget model.HeadcountBudget
		err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("department_id = ? AND year = ?", request.DepartmentID, time.Now().Year()).
			First(&budget).Error
		if err != nil {
			return errors.New("未找到编制预算")
		}

		if budget.RemainingCount < request.ExpectedHeadcount {
			return errors.New("剩余编制不足，无法审批通过")
		}

		now := time.Now()
		request.Status = model.RequestStatusApproved
		request.ApproverID = &approverID
		request.ApprovalComment = req.Comment
		request.ApprovedAt = &now

		if err := tx.Save(&request).Error; err != nil {
			return err
		}

		budget.UsedCount += request.ExpectedHeadcount
		if err := tx.Save(&budget).Error; err != nil {
			return err
		}

		auditLog := &model.AuditLog{
			RequestID:  &request.ID,
			UserID:     approverID,
			Action:     "approve",
			FromStatus: model.RequestStatusSubmitted,
			ToStatus:   model.RequestStatusApproved,
			Details:    fmt.Sprintf("审批通过占编申请: %s", request.RequestNo),
		}
		if err := tx.Create(auditLog).Error; err != nil {
			return err
		}

		return nil
	})
}

func (s *HeadcountRequestService) Reject(id uint, approverID uint, req ApproveRequest) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var request model.HeadcountRequest
		if err := tx.First(&request, id).Error; err != nil {
			return errors.New("申请不存在")
		}

		if !request.CanReject() {
			return errors.New("该申请无法驳回")
		}

		now := time.Now()
		request.Status = model.RequestStatusRejected
		request.ApproverID = &approverID
		request.ApprovalComment = req.Comment
		request.ApprovedAt = &now

		if err := tx.Save(&request).Error; err != nil {
			return err
		}

		auditLog := &model.AuditLog{
			RequestID:  &request.ID,
			UserID:     approverID,
			Action:     "reject",
			FromStatus: model.RequestStatusSubmitted,
			ToStatus:   model.RequestStatusRejected,
			Details:    fmt.Sprintf("驳回占编申请: %s", request.RequestNo),
		}
		if err := tx.Create(auditLog).Error; err != nil {
			return err
		}

		return nil
	})
}

func (s *HeadcountRequestService) Release(id uint, operatorID uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var request model.HeadcountRequest
		if err := tx.First(&request, id).Error; err != nil {
			return errors.New("申请不存在")
		}

		if !request.CanRelease() {
			return errors.New("该申请无法释放")
		}

		var budget model.HeadcountBudget
		err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("department_id = ? AND year = ?", request.DepartmentID, time.Now().Year()).
			First(&budget).Error
		if err != nil {
			return errors.New("未找到编制预算")
		}

		request.Status = model.RequestStatusReleased

		if err := tx.Save(&request).Error; err != nil {
			return err
		}

		budget.UsedCount -= request.ExpectedHeadcount
		if budget.UsedCount < 0 {
			budget.UsedCount = 0
		}
		if err := tx.Save(&budget).Error; err != nil {
			return err
		}

		auditLog := &model.AuditLog{
			RequestID:  &request.ID,
			UserID:     operatorID,
			Action:     "release",
			FromStatus: model.RequestStatusApproved,
			ToStatus:   model.RequestStatusReleased,
			Details:    fmt.Sprintf("释放占编: %s", request.RequestNo),
		}
		if err := tx.Create(auditLog).Error; err != nil {
			return err
		}

		return nil
	})
}

type AuditLogService struct {
	db *gorm.DB
}

func NewAuditLogService() *AuditLogService {
	return &AuditLogService{db: database.GetDB()}
}

func (s *AuditLogService) List(requestID uint, page, pageSize int) ([]model.AuditLog, int64, error) {
	var logs []model.AuditLog
	var total int64

	query := s.db.Model(&model.AuditLog{}).
		Preload("User").
		Preload("Request")

	if requestID > 0 {
		query = query.Where("request_id = ?", requestID)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&logs).Error
	if err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}
