package database

import (
	"fmt"
	"log"
	"time"

	"github.com/react-go-mvp/backend/internal/config"
	"github.com/react-go-mvp/backend/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(cfg *config.Config) error {
	dsn := cfg.Database.DSN()
	var err error

	logMode := logger.Silent
	if cfg.Server.Mode == "dev" {
		logMode = logger.Info
	}

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logMode),
	}

	for i := 0; i < 10; i++ {
		DB, err = gorm.Open(postgres.Open(dsn), gormConfig)
		if err == nil {
			break
		}
		log.Printf("Failed to connect to database (attempt %d/10): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	err = autoMigrate()
	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	err = seedData()
	if err != nil {
		return fmt.Errorf("failed to seed data: %w", err)
	}

	return nil
}

func autoMigrate() error {
	err := DB.AutoMigrate(
		&model.User{},
		&model.Department{},
		&model.Position{},
		&model.HeadcountBudget{},
		&model.HeadcountRequest{},
		&model.AuditLog{},
	)
	if err != nil {
		return err
	}
	return nil
}

func seedData() error {
	var count int64
	DB.Model(&model.Department{}).Count(&count)
	if count > 0 {
		return nil
	}

	return DB.Transaction(func(tx *gorm.DB) error {
		departments := []model.Department{
			{Code: "HQ", Name: "总部", ParentID: nil, Description: "公司总部"},
			{Code: "HR", Name: "人力资源部", ParentID: uintPtr(1), Description: "人力资源管理部门"},
			{Code: "OP", Name: "运营部", ParentID: uintPtr(1), Description: "运营管理部门"},
			{Code: "OP_E", Name: "华东运营中心", ParentID: uintPtr(3), Description: "华东区域运营中心"},
			{Code: "OP_S", Name: "华南运营中心", ParentID: uintPtr(3), Description: "华南区域运营中心"},
		}
		for i := range departments {
			if err := tx.Create(&departments[i]).Error; err != nil {
				return err
			}
		}

		positions := []model.Position{
			{Code: "HR_MGR", Name: "人力资源经理", DepartmentID: 2, Level: "M3", Description: "人力资源经理岗位"},
			{Code: "HR_BP", Name: "HRBP", DepartmentID: 2, Level: "M2", Description: "人力资源业务伙伴"},
			{Code: "OP_MGR", Name: "运营经理", DepartmentID: 3, Level: "M3", Description: "运营经理"},
			{Code: "OP_SUP", Name: "运营主管", DepartmentID: 4, Level: "M2", Description: "华东运营主管"},
			{Code: "OP_DRV", Name: "司机", DepartmentID: 4, Level: "P1", Description: "货车司机"},
			{Code: "OP_WHS", Name: "仓管员", DepartmentID: 5, Level: "P1", Description: "仓库管理员"},
		}
		for i := range positions {
			if err := tx.Create(&positions[i]).Error; err != nil {
				return err
			}
		}

		currentYear := time.Now().Year()
		budgets := []model.HeadcountBudget{
			{DepartmentID: 2, Year: currentYear, TotalCount: 8, UsedCount: 3, RemainingCount: 5},
			{DepartmentID: 3, Year: currentYear, TotalCount: 20, UsedCount: 12, RemainingCount: 8},
			{DepartmentID: 4, Year: currentYear, TotalCount: 50, UsedCount: 35, RemainingCount: 15},
			{DepartmentID: 5, Year: currentYear, TotalCount: 30, UsedCount: 20, RemainingCount: 10},
		}
		for i := range budgets {
			if err := tx.Create(&budgets[i]).Error; err != nil {
				return err
			}
		}

		hrd := &model.User{
			Username: "hrd_zhang",
			RealName: "张HRD",
			Role:     model.RoleHRD,
			Email:    "hrd@logistics.com",
		}
		if err := hrd.SetPassword("hrd123"); err != nil {
			return err
		}
		if err := tx.Create(hrd).Error; err != nil {
			return err
		}

		hrbp := &model.User{
			Username: "hrbp_li",
			RealName: "李HRBP",
			Role:     model.RoleHRBP,
			Email:    "hrbp@logistics.com",
		}
		if err := hrbp.SetPassword("hrbp123"); err != nil {
			return err
		}
		if err := tx.Create(hrbp).Error; err != nil {
			return err
		}

		return nil
	})
}

func uintPtr(u uint) *uint {
	return &u
}

func GetDB() *gorm.DB {
	return DB
}
