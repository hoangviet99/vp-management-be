package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/hoangviet99/vp-management-be/services/databaseService"
	"gorm.io/gorm"
)

type Department struct {
	ClientId       uuid.UUID      `gorm:"type:uuid;" json:"client_id"`
	ID             int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	DepartmentCd   string         `gorm:"type:varchar(20);not null;index;unique" json:"department_cd"`
	DepartmentName string         `gorm:"type:varchar(255)" json:"department_name"`
	CompanyCd      string         `gorm:"type:varchar(20)" json:"company_cd"`
	StartDate      time.Time      `gorm:"type:timestamptz;default:CURRENT_TIMESTAMP" json:"start_date"`
	EndDate        time.Time      `gorm:"type:timestamptz;default:CURRENT_TIMESTAMP" json:"end_date"`
	Level          int            `gorm:"type:int;not null" json:"level"`
	ParentCd       string         `gorm:"type:varchar(20)" json:"parent_cd"`
	CreatedAt      time.Time      `gorm:"type:timestamp;default:current_timestamp" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"type:timestamp;default:current_timestamp" json:"updated_at"`
	CreatedBy      string         `gorm:"type:varchar(50)" json:"created_by"`
	UpdatedBy      string         `gorm:"type:varchar(50)" json:"updated_by"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty" swaggertype:"primitive,string"`
}

func (Department) TableName() string {
	return "m_departments"
}

func NewDepartment(db *gorm.DB) databaseService.Repository[Department] {
	return databaseService.NewPostgresRepository[Department](db)
}
