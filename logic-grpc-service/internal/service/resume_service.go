package service

import (
	"fmt"
	"path/filepath"
	"strings"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/internal/oss"
	"logic-grpc-service/internal/repository"
)

const (
	uploadExpireSec   = 1800
	downloadExpireSec = 3600
)

type ResumeService struct {
	resumeRepo *repository.ResumeRepository
}

func NewResumeService() *ResumeService {
	return &ResumeService{resumeRepo: repository.NewResumeRepository()}
}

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
