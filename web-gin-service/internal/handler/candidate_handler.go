package handler

import (
	"net/http"

	"web-gin-service/internal/dto"
	grpcclient "web-gin-service/internal/grpc"
	pb "web-gin-service/proto/candidate"

	"github.com/gin-gonic/gin"
)

type CandidateHandler struct{}

func NewCandidateHandler() *CandidateHandler { return &CandidateHandler{} }

func (h *CandidateHandler) GetProfile(c *gin.Context) {
	resp, err := grpcclient.CandidateClient.GetProfile(c.Request.Context(), &pb.GetProfileRequest{
		UserId: getUserID(c),
	})
	if err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeSystemError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(resp.Profile))
}

type saveProfileReq struct {
	RealName          string `json:"real_name"`
	Phone             string `json:"phone"`
	Education         string `json:"education"`
	University        string `json:"university"`
	Experience        string `json:"experience"`
	ProjectExperience string `json:"project_experience"`
	Skills            string `json:"skills"`
}

func (h *CandidateHandler) SaveProfile(c *gin.Context) {
	var req saveProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, dto.Error(dto.CodeParamError, "参数错误"))
		return
	}
	resp, err := grpcclient.CandidateClient.SaveProfile(c.Request.Context(), &pb.SaveProfileRequest{
		UserId: getUserID(c), RealName: req.RealName, Phone: req.Phone,
		Education: req.Education, University: req.University,
		Experience: req.Experience, ProjectExperience: req.ProjectExperience,
		Skills: req.Skills,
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
