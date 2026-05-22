package handler

import (
	"net/http"

	"web-gin-service/internal/dto"
	grpcclient "web-gin-service/internal/grpc"
	pb "web-gin-service/proto/ai"

	"github.com/gin-gonic/gin"
)

type AIHandler struct{}

func NewAIHandler() *AIHandler { return &AIHandler{} }

type chatReq struct {
	Question string `json:"question" binding:"required"`
}

func (h *AIHandler) Chat(c *gin.Context) {
	var req chatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "请输入问题"))
		return
	}
	resp, err := grpcclient.AIClient.Chat(c.Request.Context(), &pb.AIChatRequest{
		HrId: getUserID(c), Question: req.Question,
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	if resp.Code != 0 {
		c.JSON(http.StatusOK, dto.Error(int(resp.Code), resp.Message))
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"answer": resp.Answer}))
}

func (h *AIHandler) GetHistory(c *gin.Context) {
	resp, err := grpcclient.AIClient.GetHistory(c.Request.Context(), &pb.GetHistoryRequest{
		HrId: getUserID(c),
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(resp.Records))
}
