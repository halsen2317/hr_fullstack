package handler

import (
	"net/http"

	"web-gin-service/internal/dto"
	grpcclient "web-gin-service/internal/grpc"
	pb "web-gin-service/proto/auth"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct{}

func NewAuthHandler() *AuthHandler { return &AuthHandler{} }

type registerReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     int32  `json:"role" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "参数错误: "+err.Error()))
		return
	}
	if req.Role != 1 && req.Role != 2 {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "角色必须为1(HR)或2(候选人)"))
		return
	}

	resp, err := grpcclient.AuthClient.Register(c.Request.Context(), &pb.RegisterRequest{
		Username: req.Username,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, "服务异常: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"user_id": resp.UserId}))
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "参数错误: "+err.Error()))
		return
	}

	resp, err := grpcclient.AuthClient.Login(c.Request.Context(), &pb.LoginRequest{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, "服务异常: "+err.Error()))
		return
	}
	if resp.Code != 0 {
		c.JSON(http.StatusOK, dto.Error(int(resp.Code), resp.Message))
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{
		"token":   resp.Token,
		"user_id": resp.UserId,
		"role":    resp.Role,
	}))
}
