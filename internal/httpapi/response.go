package httpapi

import "github.com/gin-gonic/gin"

type response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func success(c *gin.Context, data any) {
	c.JSON(200, response{Code: 0, Message: "ok", Data: data})
}
