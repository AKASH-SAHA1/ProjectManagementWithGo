package models

import "gorm.io/gorm"

type Project struct {
	gorm.Model
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Employees   []Employee `gorm:"many2many:project_employees;" json:"employees"`
}
