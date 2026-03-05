package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// stubUserService 实现 service.UserServiceI（若有接口）或直接使用 *service.UserService
// 由于 UserService 是具体类型，handler 测试采用集成方式
func TestUserHandler_GetMe_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// 使用空 UserService（不会被调用）
	handler := NewUserHandler(&service.UserService{})
	router.GET("/users/me", handler.GetMe)

	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}


func TestParseInt64(t *testing.T) {
	id, err := ParseInt64("123")
	assert.NoError(t, err)
	assert.Equal(t, int64(123), id)

	_, err = ParseInt64("abc")
	assert.Error(t, err)
}

func TestAssetHandler_GetAssets_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	handler := NewAssetHandler(nil)
	router.GET("/assets", handler.GetAssets)

	req := httptest.NewRequest(http.MethodGet, "/assets", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	var body map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &body)
	assert.Equal(t, "unauthorized", body["error"])
}
