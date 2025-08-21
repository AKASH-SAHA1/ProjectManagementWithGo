package routes

import (
	"project-management/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	// Project routes
	r.GET("/projects", controllers.GetProjects)
	r.POST("/projects", controllers.CreateProject)
	r.GET("/projects/:id", controllers.GetProjectByID)
	r.PUT("/projects/:id", controllers.UpdateProject)
	r.DELETE("/projects/:id", controllers.DeleteProject)
	r.PUT("/projects/:id/employees", controllers.AssignEmployeesToProject)
	// Employee routes
	r.GET("/employees", controllers.GetEmployees)
	r.POST("/employees", controllers.CreateEmployee)

	r.GET("/employees/:id", controllers.GetEmployeeByID)
	r.PUT("/employees/:id", controllers.UpdateEmployee)
	r.DELETE("/employees/:id", controllers.DeleteEmployee)

	return r
}
