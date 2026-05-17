package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Success: true,
		Data:    data,
	})
}

func Error(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, Response{
		Success: false,
		Error:   message,
	})
}

func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, message)
}

func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, message)
}

func UnauthorizedError(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, message)
}

func ForbiddenError(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, message)
}

func ConflictError(c *gin.Context, message string) {
	Error(c, http.StatusConflict, message)
}

func PaymentRequiredError(c *gin.Context, message string) {
	Error(c, http.StatusPaymentRequired, message)
}

func ServiceUnavailableError(c *gin.Context, message string) {
	Error(c, http.StatusServiceUnavailable, message)
}

// MultiStatus returns 207 with detailed results (for CSV import)
func MultiStatus(c *gin.Context, data interface{}) {
	c.JSON(http.StatusMultiStatus, Response{
		Success: true,
		Data:    data,
	})
}

// Paginated adds pagination metadata
type PaginatedData struct {
	Items      interface{} `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

func SuccessWithPagination(c *gin.Context, items interface{}, total int64, page, pageSize int) {
	// Guard against div-by-zero when callers forget to default pageSize.
	if pageSize <= 0 {
		pageSize = 1
	}
	// Ceiling division: (total + pageSize - 1) / pageSize. Cleaner than mod+adjust.
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	Success(c, PaginatedData{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

func InternalError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, message)
}