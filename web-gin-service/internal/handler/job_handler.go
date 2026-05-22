package handler

import (
	"net/http"
	"strconv"

	"web-gin-service/internal/dto"
	grpcclient "web-gin-service/internal/grpc"
	pb "web-gin-service/proto/job"

	"github.com/gin-gonic/gin"
)

type JobHandler struct{}

func NewJobHandler() *JobHandler { return &JobHandler{} }

type createJobReq struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

func (h *JobHandler) CreateJob(c *gin.Context) {
	var req createJobReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "参数错误"))
		return
	}
	resp, err := grpcclient.JobClient.CreateJob(c.Request.Context(), &pb.CreateJobRequest{
		HrId: getUserID(c), Title: req.Title, Description: req.Description,
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"job_id": resp.JobId}))
}

type updateJobReq struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      int32  `json:"status"`
}

func (h *JobHandler) UpdateJob(c *gin.Context) {
	id, ok := getInt64Param(c, "id")
	if !ok {
		return
	}
	var req updateJobReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "参数错误"))
		return
	}
	resp, err := grpcclient.JobClient.UpdateJob(c.Request.Context(), &pb.UpdateJobRequest{
		JobId: id, HrId: getUserID(c), Title: req.Title, Description: req.Description, Status: req.Status,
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

func (h *JobHandler) OfflineJob(c *gin.Context) {
	id, ok := getInt64Param(c, "id")
	if !ok {
		return
	}
	resp, err := grpcclient.JobClient.OfflineJob(c.Request.Context(), &pb.OfflineJobRequest{
		JobId: id, HrId: getUserID(c),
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

func (h *JobHandler) GetJobDetail(c *gin.Context) {
	id, ok := getInt64Param(c, "id")
	if !ok {
		return
	}
	resp, err := grpcclient.JobClient.GetJobDetail(c.Request.Context(), &pb.GetJobDetailRequest{JobId: id})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(resp.Job))
}

func (h *JobHandler) ListHRJobs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	resp, err := grpcclient.JobClient.ListHRJobs(c.Request.Context(), &pb.ListHRJobsRequest{
		HrId: getUserID(c), Page: int32(page), PageSize: int32(pageSize),
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(resp))
}

func (h *JobHandler) ListPublishedJobs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	resp, err := grpcclient.JobClient.ListPublishedJobs(c.Request.Context(), &pb.ListPublishedJobsRequest{
		Page: int32(page), PageSize: int32(pageSize),
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(resp))
}
