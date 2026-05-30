package response

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PageData struct {
	Items     interface{} `json:"items"`
	Total     int64       `json:"total"`
	Page      int         `json:"page"`
	PageSize  int         `json:"page_size"`
	TotalPage int         `json:"total_page"`
}

func Success(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

func SuccessWithPage(c echo.Context, items interface{}, total int64, page, pageSize int) error {
	totalPage := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPage++
	}

	return c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: PageData{
			Items:     items,
			Total:     total,
			Page:      page,
			PageSize:  pageSize,
			TotalPage: totalPage,
		},
	})
}

func Error(c echo.Context, code int, message string) error {
	return c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
		Data:    nil,
	})
}

func BadRequest(c echo.Context, message string) error {
	return Error(c, 400, message)
}

func Unauthorized(c echo.Context) error {
	return Error(c, 401, "未授权，请登录")
}

func Forbidden(c echo.Context) error {
	return Error(c, 403, "权限不足")
}

func NotFound(c echo.Context, message string) error {
	if message == "" {
		message = "资源不存在"
	}
	return Error(c, 404, message)
}

func InternalServerError(c echo.Context, message string) error {
	if message == "" {
		message = "服务器内部错误"
	}
	return Error(c, 500, message)
}
