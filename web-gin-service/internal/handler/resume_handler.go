package handler

import (
	"net/http"

	"web-gin-service/internal/dto"
	grpcclient "web-gin-service/internal/grpc"
	pb "web-gin-service/proto/resume"

	"github.com/gin-gonic/gin"
)

type ResumeHandler struct{}

func NewResumeHandler() *ResumeHandler { return &ResumeHandler{} }

type getUploadURLReq struct {
	FileName string `json:"file_name" binding:"required"`
	FileSize int64  `json:"file_size" binding:"required"`
}

func (h *ResumeHandler) GetUploadURL(c *gin.Context) {
	var req getUploadURLReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "参数错误"))
		return
	}
	resp, err := grpcclient.ResumeClient.GetUploadURL(c.Request.Context(), &pb.GetUploadURLRequest{
		UserId: getUserID(c), FileName: req.FileName, FileSize: req.FileSize,
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	if resp.Code != 0 {
		c.JSON(http.StatusOK, dto.Error(int(resp.Code), resp.Message))
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"upload_url": resp.UploadUrl, "oss_key": resp.OssKey}))
}

type saveResumeReq struct {
	OssKey   string `json:"oss_key" binding:"required"`
	FileName string `json:"file_name" binding:"required"`
	FileSize int64  `json:"file_size" binding:"required"`
}

func (h *ResumeHandler) SaveResumeRecord(c *gin.Context) {
	var req saveResumeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "参数错误"))
		return
	}
	resp, err := grpcclient.ResumeClient.SaveResumeRecord(c.Request.Context(), &pb.SaveResumeRecordRequest{
		UserId: getUserID(c), OssKey: req.OssKey, FileName: req.FileName, FileSize: req.FileSize,
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	if resp.Code != 0 {
		c.JSON(http.StatusOK, dto.Error(int(resp.Code), resp.Message))
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"resume_id": resp.ResumeId}))
}

func (h *ResumeHandler) GetDownloadURL(c *gin.Context) {
	id, ok := getInt64Param(c, "id")
	if !ok {
		return
	}
	resp, err := grpcclient.ResumeClient.GetDownloadURL(c.Request.Context(), &pb.GetDownloadURLRequest{
		ResumeId: id, UserId: getUserID(c),
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	if resp.Code != 0 {
		c.JSON(http.StatusOK, dto.Error(int(resp.Code), resp.Message))
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"download_url": resp.DownloadUrl}))
}

func (h *ResumeHandler) GetResumeInfo(c *gin.Context) {
	resp, err := grpcclient.ResumeClient.GetResumeInfo(c.Request.Context(), &pb.GetResumeInfoRequest{
		UserId: getUserID(c),
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(resp.Resume))
}

type parseResumeReq struct {
	OssKey string `json:"oss_key" binding:"required"`
}

func (h *ResumeHandler) ParseResume(c *gin.Context) {
	var req parseResumeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "参数错误"))
		return
	}
	resp, err := grpcclient.ResumeClient.ParseResume(c.Request.Context(), &pb.ParseResumeRequest{
		OssKey: req.OssKey, UserId: getUserID(c),
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	if resp.Code != 0 {
		c.JSON(http.StatusOK, dto.Error(int(resp.Code), resp.Message))
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{
		"real_name": resp.RealName, "phone": resp.Phone,
		"education": resp.Education, "university": resp.University,
		"experience": resp.Experience, "project_experience": resp.ProjectExperience,
		"skills": resp.Skills,
	}))
}
