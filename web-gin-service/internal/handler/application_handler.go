package handler

import (
	"net/http"
	"strconv"

	"web-gin-service/internal/dto"
	grpcclient "web-gin-service/internal/grpc"
	pb "web-gin-service/proto/application"

	"github.com/gin-gonic/gin"
)

type ApplicationHandler struct{}

func NewApplicationHandler() *ApplicationHandler { return &ApplicationHandler{} }

type applyReq struct {
	JobID int64 `json:"job_id" binding:"required"`
}

func (h *ApplicationHandler) Apply(c *gin.Context) {
	var req applyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "参数错误"))
		return
	}
	resp, err := grpcclient.ApplicationClient.Apply(c.Request.Context(), &pb.ApplyRequest{
		JobId: req.JobID, CandidateId: getUserID(c),
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	if resp.Code != 0 {
		c.JSON(http.StatusOK, dto.Error(int(resp.Code), resp.Message))
		return
	}
	c.JSON(http.StatusOK, dto.Success(nil))
}

func (h *ApplicationHandler) ListByHR(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	jobID, _ := strconv.ParseInt(c.DefaultQuery("job_id", "0"), 10, 64)

	resp, err := grpcclient.ApplicationClient.ListByHR(c.Request.Context(), &pb.ListByHRRequest{
		HrId: getUserID(c), JobId: jobID, Page: int32(page), PageSize: int32(pageSize),
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(resp))
}

func (h *ApplicationHandler) CheckApplied(c *gin.Context) {
	jobID, ok := getInt64Param(c, "job_id")
	if !ok {
		return
	}
	resp, err := grpcclient.ApplicationClient.CheckApplied(c.Request.Context(), &pb.CheckAppliedRequest{
		JobId: jobID, CandidateId: getUserID(c),
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"applied": resp.Applied}))
}
