package models

import (
	"time"
)

type Department struct {
	ID        uint         `gorm:"primaryKey" json:"id"`
	Name      string       `gorm:"size:200;not null" json:"name" validate:"required,min=1,max=200"`
	ParentID  *uint        `json:"parent_id"`
	CreatedAt time.Time    `json:"created_at"`
	Employees []Employee   `gorm:"foreignKey:DepartmentID" json:"employees,omitempty"`
	Children  []Department `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

type Employee struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	DepartmentID uint       `gorm:"not null" json:"department_id"`
	FullName     string     `gorm:"size:200;not null" json:"full_name" validate:"required,min=1,max=200"`
	Position     string     `gorm:"size:200;not null" json:"position" validate:"required,min=1,max=200"`
	HiredAt      *time.Time `json:"hired_at"`
	CreatedAt    time.Time  `json:"created_at"`
}
