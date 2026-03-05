package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorResponse 错误响应结构
type ErrorResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// Error 错误结构
type Error struct {
	Code    int
	Message string
	Details interface{}
}

func (e *Error) Error() string {
	return e.Message
}

// NewError 创建新错误
func NewError(code int, message string, details interface{}) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Details: details,
	}
}

// ErrorHandler 错误处理中间件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 检查是否有错误发生
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			var appErr *Error
			switch e := err.(type) {
			case *Error:
				appErr = e
			default:
				appErr = NewError(http.StatusInternalServerError, "Internal server error", nil)
			}

			// 记录错误日志
			logError(c, appErr)

			// 返回错误响应
			c.JSON(appErr.Code, ErrorResponse{
				Code:    appErr.Code,
				Message: appErr.Message,
				Details: appErr.Details,
			})

			// 中止请求链
			c.Abort()
		}
	}
}

// logError 记录错误日志
func logError(c *gin.Context, err *Error) {
	// 这里可以集成日志系统
	// 例如：logrus.WithFields(logrus.Fields{"error": err}).Error(err.Message)
	// 或者写入文件、发送到监控服务等
}

// HandleError 处理错误并返回响应
func HandleError(c *gin.Context, err error) {
	var appErr *Error
	switch e := err.(type) {
	case *Error:
		appErr = e
	default:
		appErr = NewError(http.StatusInternalServerError, "Internal server error", nil)
	}

	c.Error(appErr)
}

// BadRequestError 创建400错误
func BadRequestError(message string, details interface{}) *Error {
	return NewError(http.StatusBadRequest, message, details)
}

// UnauthorizedError 创建401错误
func UnauthorizedError(message string, details interface{}) *Error {
	return NewError(http.StatusUnauthorized, message, details)
}

// ForbiddenError 创建403错误
func ForbiddenError(message string, details interface{}) *Error {
	return NewError(http.StatusForbidden, message, details)
}

// NotFoundError 创建404错误
func NotFoundError(message string, details interface{}) *Error {
	return NewError(http.StatusNotFound, message, details)
}

// ConflictError 创建409错误
func ConflictError(message string, details interface{}) *Error {
	return NewError(http.StatusConflict, message, details)
}

// ValidationErrors 验证错误
type ValidationErrors struct {
	Errors map[string]string `json:"errors"`
}

// HandleValidationErrors 处理验证错误
func HandleValidationErrors(c *gin.Context, errors map[string]string) {
	err := BadRequestError("Validation failed", ValidationErrors{Errors: errors})
	HandleError(c, err)
}
