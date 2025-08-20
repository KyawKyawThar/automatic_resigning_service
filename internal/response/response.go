package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Code: 0,
		Msg:  "操作成功",
		Data: data,
	})
}

func Fail(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, Response{
		Code: 500,
		Msg:  msg,
		Data: nil,
	})
}

func Error(c *gin.Context, msg string, data any) {
	c.JSON(http.StatusInternalServerError, Response{
		Code: 500,
		Msg:  msg,
		Data: data,
	})
}

// BadRequest returns a 400 Bad Request response
func BadRequest(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, Response{
		Code: 400,
		Msg:  msg,
		Data: nil,
	})
}

// Unauthorized returns a 401 Unauthorized response
func Unauthorized(c *gin.Context, msg string) {
	c.JSON(http.StatusUnauthorized, Response{
		Code: 401,
		Msg:  msg,
		Data: nil,
	})
}

// SuccessWithCode returns a success response with custom code
func SuccessWithCode(c *gin.Context, code int, data any) {
	c.JSON(http.StatusOK, Response{
		Code: code,
		Msg:  "操作成功",
		Data: data,
	})
}

// ErrorWithCode returns an error response with custom code
func ErrorWithCode(c *gin.Context, code int, msg string, data any) {
	c.JSON(http.StatusOK, Response{
		Code: code,
		Msg:  msg,
		Data: data,
	})
}
