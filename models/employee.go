package models

import "gorm.io/gorm"

type Employee struct {
	gorm.Model
	Name      string    `json:"name"`
	ContactNo string    `json:"contact_no"`
	Email     string    `json:"email"`
	Projects  []Project `gorm:"many2many:project_employees;" json:"projects"`
}
