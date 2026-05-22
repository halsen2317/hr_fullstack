package handler

import (
	"net/http"
	"strconv"

	"web-gin-service/internal/dto"

	"github.com/gin-gonic/gin"
)

func getInt64Param(c *gin.Context, key string) (int64, bool) {
	val := c.Param(key)
	if val == "" {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, key+" is required"))
		return 0, false
	}
	id, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "invalid "+key))
		return 0, false
	}
	return id, true
}

func getUserID(c *gin.Context) int64 {
	id, _ := c.Get("user_id")
	return id.(int64)
}
