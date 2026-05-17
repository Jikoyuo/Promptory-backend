package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"promptory-backend/pkg/response"
)

func RegisterUserRoutes(rg *gin.RouterGroup) {
	users := rg.Group("")
	{
		users.GET("", listUsers)
		users.GET("/:id", getUser)
		users.POST("", createUser)
		users.PUT("/:id", updateUser)
		users.DELETE("/:id", deleteUser)
	}
}

func listUsers(c *gin.Context) {
	response.Success(c, []interface{}{})
}

func getUser(c *gin.Context) {
	response.NotFound(c, "User not found")
}

func createUser(c *gin.Context) {
	response.BadRequest(c, "Invalid request body")
}

func updateUser(c *gin.Context) {
	response.BadRequest(c, "Invalid request body")
}

func deleteUser(c *gin.Context) {
	c.JSON(http.StatusNoContent, nil)
}