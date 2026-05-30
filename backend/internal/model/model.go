package model

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	RoleHRBP = "hrbp"
	RoleHRD  = "hrd"
)

const (
	RequestStatusSubmitted  = "submitted"
	RequestStatusApproved   = "approved"
	RequestStatusRejected   = "rejected"
	RequestStatusReleased   = "released"
)

type User struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	Username     string         `json:"username" gorm:"uniqueIndex;not null;size:50"`
	PasswordHash string         `json:"-" gorm:"not null;size:255"`
	RealName     string         `json:"real_name" gorm:"size:50"`
	Role         string         `json:"role" gorm:"size:20;not null"`
	Email        string         `json:"email" gorm:"size:100"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

func (u *User) SetPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

func (u *User) IsHRD() bool {
	return u.Role == RoleHRD
}

func (u *User) IsHRBP() bool {
	return u.Role == RoleHRBP
}

type Department struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Code        string         `json:"code" gorm:"uniqueIndex;not null;size:20"`
	Name        string         `json:"name" gorm:"not null;size:100"`
	ParentID    *uint          `json:"parent_id" gorm:"index"`
	ManagerID   *uint          `json:"manager_id" gorm:"index"`
	Description string         `json:"description" gorm:"size:500"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Parent      *Department    `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
}

type Position struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	Code         string         `json:"code" gorm:"uniqueIndex;not null;size:20"`
	Name         string         `json:"name" gorm:"not null;size:100"`
	DepartmentID uint           `json:"department_id" gorm:"index;not null"`
	Level        string         `json:"level" gorm:"size:20"`
	Description  string         `json:"description" gorm:"size:500"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
	Department   Department     `json:"department,omitempty" gorm:"foreignKey:DepartmentID"`
}

type HeadcountBudget struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	DepartmentID   uint           `json:"department_id" gorm:"uniqueIndex:idx_dept_year;not null"`
	Year           int            `json:"year" gorm:"uniqueIndex:idx_dept_year;not null"`
	TotalCount     int            `json:"total_count" gorm:"not null;default:0"`
	UsedCount      int            `json:"used_count" gorm:"not null;default:0"`
	RemainingCount int            `json:"remaining_count" gorm:"not null;default:0"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
	Department     Department     `json:"department,omitempty" gorm:"foreignKey:DepartmentID"`
}

func (hb *HeadcountBudget) BeforeSave(tx *gorm.DB) error {
	hb.RemainingCount = hb.TotalCount - hb.UsedCount
	return nil
}

type HeadcountRequest struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	RequestNo        string         `json:"request_no" gorm:"uniqueIndex;not null;size:50"`
	DepartmentID     uint           `json:"department_id" gorm:"index;not null"`
	PositionID       uint           `json:"position_id" gorm:"index;not null"`
	RequesterID      uint           `json:"requester_id" gorm:"index;not null"`
	Reason           string         `json:"reason" gorm:"size:1000"`
	ExpectedHeadcount int            `json:"expected_headcount" gorm:"not null;default:1"`
	Status           string         `json:"status" gorm:"size:20;not null;default:submitted"`
	ApproverID       *uint          `json:"approver_id" gorm:"index"`
	ApprovalComment  string         `json:"approval_comment" gorm:"size:500"`
	ApprovedAt       *time.Time     `json:"approved_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
	Department       Department     `json:"department,omitempty" gorm:"foreignKey:DepartmentID"`
	Position         Position       `json:"position,omitempty" gorm:"foreignKey:PositionID"`
	Requester        User           `json:"requester,omitempty" gorm:"foreignKey:RequesterID"`
	Approver         *User          `json:"approver,omitempty" gorm:"foreignKey:ApproverID"`
}

func (r *HeadcountRequest) IsEditable() bool {
	return r.Status == RequestStatusSubmitted
}

func (r *HeadcountRequest) CanApprove() bool {
	return r.Status == RequestStatusSubmitted
}

func (r *HeadcountRequest) CanReject() bool {
	return r.Status == RequestStatusSubmitted
}

func (r *HeadcountRequest) CanRelease() bool {
	return r.Status == RequestStatusApproved
}

type AuditLog struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	RequestID   *uint          `json:"request_id" gorm:"index"`
	UserID      uint           `json:"user_id" gorm:"index;not null"`
	Action      string         `json:"action" gorm:"size:50;not null"`
	FromStatus  string         `json:"from_status" gorm:"size:20"`
	ToStatus    string         `json:"to_status" gorm:"size:20"`
	Details     string         `json:"details" gorm:"size:1000"`
	IPAddress   string         `json:"ip_address" gorm:"size:50"`
	CreatedAt   time.Time      `json:"created_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Request     *HeadcountRequest `json:"request,omitempty" gorm:"foreignKey:RequestID"`
	User        User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
}
