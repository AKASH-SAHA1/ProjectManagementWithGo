package controllers

import (
	"net/http"
	"project-management/config"
	"project-management/models"

	"github.com/gin-gonic/gin"
)

func GetProjects(c *gin.Context) {
	var projects []models.Project

	err := config.DB.Preload("Employees").Find(&projects).Error
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, projects)
}

func CreateProject(c *gin.Context) {
	var project models.Project
	if err := c.ShouldBindJSON(&project); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Create(&project)
	c.JSON(http.StatusOK, project)
}

func GetProjectByID(c *gin.Context) {
	id := c.Param("id")
	var project models.Project
	if err := config.DB.First(&project, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		return
	}
	c.JSON(http.StatusOK, project)
}

func UpdateProject(c *gin.Context) {
	id := c.Param("id")
	var project models.Project
	if err := config.DB.First(&project, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		return
	}

	if err := c.ShouldBindJSON(&project); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Save(&project)
	c.JSON(http.StatusOK, project)
}

func DeleteProject(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Project{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Project deleted"})
}
func AssignEmployeesToProject(c *gin.Context) {
	var project models.Project
	id := c.Param("id")

	if err := config.DB.First(&project, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		return
	}

	var employeeIDs struct {
		Employees []uint `json:"employees"`
	}

	if err := c.ShouldBindJSON(&employeeIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var employees []models.Employee
	if err := config.DB.Find(&employees, employeeIDs.Employees).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to find employees"})
		return
	}

	config.DB.Model(&project).Association("Employees").Replace(employees)

	c.JSON(http.StatusOK, gin.H{"message": "Employees assigned successfully"})
}
