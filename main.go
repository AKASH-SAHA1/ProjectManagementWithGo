package main

import (
	"project-management/config"
	"project-management/models"
	"project-management/routes"
)

func main() {
	config.ConnectDatabase()

	config.DB.AutoMigrate(&models.Employee{}, &models.Project{})

	r := routes.SetupRoutes()
	r.Run(":8080")
}
