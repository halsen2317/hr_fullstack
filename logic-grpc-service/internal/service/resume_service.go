package service

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/internal/oss"
	"logic-grpc-service/internal/repository"
	"logic-grpc-service/internal/resume"

	"github.com/cloudwego/eino/schema"
	openai "github.com/cloudwego/eino-ext/components/model/openai"
)

const (
	uploadExpireSec   = 1800
	downloadExpireSec = 3600
)

type ResumeService struct {
	resumeRepo *repository.ResumeRepository
	chatModel  *openai.ChatModel
}

func NewResumeService() *ResumeService {
	return &ResumeService{resumeRepo: repository.NewResumeRepository()}
}

func (s *ResumeService) SetChatModel(m *openai.ChatModel) { s.chatModel = m }

func (s *ResumeService) GetUploadURL(userID int64, fileName string, fileSize int64) (string, string, error) {
	if err := oss.ValidateExtension(fileName); err != nil {
		return "", "", err
	}
	ossKey := oss.GenerateOSSKey(userID, fileName)
	url, err := oss.GenerateUploadURL(ossKey, uploadExpireSec)
	if err != nil {
		return "", "", fmt.Errorf("生成上传URL失败: %w", err)
	}
	return url, ossKey, nil
}

func (s *ResumeService) SaveRecord(userID int64, ossKey, fileName string, fileSize int64) (int64, error) {
	ext := strings.ToLower(filepath.Ext(fileName))

	header, err := oss.ReadFirstBytes(ossKey, 16)
	if err != nil {
		return 0, fmt.Errorf("读取文件头失败，请确认文件已上传: %w", err)
	}
	if err := oss.ValidateFileHeader(ext, header); err != nil {
		return 0, err
	}

	resume := &model.Resume{
		UserID: userID, OSSKey: ossKey,
		FileName: fileName, FileSize: fileSize,
	}
	if err := s.resumeRepo.Create(resume); err != nil {
		return 0, err
	}
	return resume.ID, nil
}

func (s *ResumeService) GetDownloadURL(resumeID, userID int64) (string, error) {
	resume, err := s.resumeRepo.FindByID(resumeID)
	if err != nil {
		return "", fmt.Errorf("简历记录不存在")
	}
	if resume.UserID != userID {
		return "", fmt.Errorf("无权访问此简历")
	}
	url, err := oss.GenerateDownloadURL(resume.OSSKey, downloadExpireSec)
	if err != nil {
		return "", fmt.Errorf("生成下载URL失败: %w", err)
	}
	return url, nil
}

func (s *ResumeService) GetInfo(userID int64) (*model.Resume, error) {
	return s.resumeRepo.FindByUserID(userID)
}

type ParsedFields struct {
	RealName          string `json:"real_name"`
	Phone             string `json:"phone"`
	Education         string `json:"education"`
	University        string `json:"university"`
	Experience        string `json:"experience"`
	ProjectExperience string `json:"project_experience"`
	Skills            string `json:"skills"`
}

func (s *ResumeService) ParseResume(ossKey string) (*ParsedFields, error) {
	if s.chatModel == nil {
		return nil, fmt.Errorf("AI 服务未配置，无法解析简历")
	}

	fileBytes, err := oss.ReadFullObject(ossKey)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	text, err := resume.ExtractText(fileBytes, ossKey)
	if err != nil {
		return nil, err
	}
	if len(text) > 4000 {
		text = text[:4000]
	}

	messages := []*schema.Message{
		{Role: schema.System, Content: `你是一个简历解析助手。从简历文本中提取以下字段，以 JSON 格式返回：
{
  "real_name": "姓名",
  "phone": "手机号",
  "education": "最高学历（本科/硕士/博士/其它）",
  "university": "毕业院校",
  "experience": "工作经历简述",
  "project_experience": "项目经历简述",
  "skills": "技能标签（逗号分隔）"
}
仅返回 JSON，不要其他内容。如果某个字段无法提取，设为空字符串。`},
		{Role: schema.User, Content: text},
	}

	ctx := context.Background()
	resp, err := s.chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("AI 解析失败: %w", err)
	}

	var fields ParsedFields
	content := strings.TrimSpace(resp.Content)
	if idx := strings.Index(content, "{"); idx >= 0 {
		content = content[idx:]
	}
	if idx := strings.LastIndex(content, "}"); idx >= 0 {
		content = content[:idx+1]
	}
	if err := json.Unmarshal([]byte(content), &fields); err != nil {
		return nil, fmt.Errorf("解析AI返回失败: %w, raw: %s", err, resp.Content)
	}
	return &fields, nil
}

