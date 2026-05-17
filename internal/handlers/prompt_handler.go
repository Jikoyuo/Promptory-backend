package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"promptory-backend/pkg/response"
)

func RegisterPromptRoutes(rg *gin.RouterGroup) {
	prompts := rg.Group("")
	{
		prompts.GET("", listPrompts)
		prompts.GET("/:id", getPrompt)
		prompts.POST("", createPrompt)
		prompts.PUT("/:id", updatePrompt)
		prompts.DELETE("/:id", deletePrompt)
	}
}

func listPrompts(c *gin.Context) {
	response.Success(c, []interface{}{})
}

func getPrompt(c *gin.Context) {
	response.NotFound(c, "Prompt not found")
}

func createPrompt(c *gin.Context) {
	response.BadRequest(c, "Invalid request body")
}

func updatePrompt(c *gin.Context) {
	response.BadRequest(c, "Invalid request body")
}

func deletePrompt(c *gin.Context) {
	c.JSON(http.StatusNoContent, nil)
}