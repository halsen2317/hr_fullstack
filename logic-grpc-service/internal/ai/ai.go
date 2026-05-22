package ai

import (
	"context"
	"fmt"
	"log"
	"strings"

	"logic-grpc-service/config"
	"logic-grpc-service/internal/model"
	"logic-grpc-service/internal/repository"

	"github.com/cloudwego/eino/schema"

	openai "github.com/cloudwego/eino-ext/components/model/openai"
)

type AIService struct {
	chatRecordRepo *repository.AIChatRecordRepository
	appRepo        *repository.JobApplicationRepository
	jobRepo        *repository.JobRepository
	chatModel      *openai.ChatModel
}

func NewAIService(cfg *config.AIConfig) (*AIService, error) {
	ctx := context.Background()
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		BaseURL: cfg.BaseURL,
		Model:   cfg.Model,
	})
	if err != nil {
		return nil, fmt.Errorf("create chat model: %w", err)
	}

	return &AIService{
		chatRecordRepo: repository.NewAIChatRecordRepository(),
		appRepo:        repository.NewJobApplicationRepository(),
		jobRepo:        repository.NewJobRepository(),
		chatModel:      chatModel,
	}, nil
}

func (s *AIService) Chat(hrID int64, question string) (string, error) {
	ctx := context.Background()

	// 1. save user question
	userRecord := &model.AIChatRecord{HRID: hrID, Role: "user", Content: question}
	if err := s.chatRecordRepo.Create(userRecord); err != nil {
		log.Printf("save user chat record: %v", err)
	}

	// 2. parse intent & query MySQL
	bizContext := s.queryBusinessData(hrID, question)

	// 3. build message with history context
	messages, err := s.buildMessages(hrID, bizContext, question)
	if err != nil {
		return "", fmt.Errorf("build messages: %w", err)
	}

	// 4. call Eino ChatModel
	resp, err := s.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("generate: %w", err)
	}
	answer := resp.Content

	// 5. save AI answer
	assistantRecord := &model.AIChatRecord{HRID: hrID, Role: "assistant", Content: answer}
	if err := s.chatRecordRepo.Create(assistantRecord); err != nil {
		log.Printf("save assistant chat record: %v", err)
	}

	return answer, nil
}

func (s *AIService) GetChatModel() *openai.ChatModel { return s.chatModel }

func (s *AIService) GetHistory(hrID int64) ([]model.AIChatRecord, error) {
	return s.chatRecordRepo.ListByHR(hrID)
}

func (s *AIService) queryBusinessData(hrID int64, question string) string {
	var parts []string
	q := strings.ToLower(question)

	// total applications across platform
	if strings.Contains(q, "总投递") || strings.Contains(q, "一共") && strings.Contains(q, "投递") {
		total, err := s.appRepo.TotalCount()
		if err == nil {
			parts = append(parts, fmt.Sprintf("全平台投递总人数: %d", total))
		}
	}

	// my received applications
	if strings.Contains(q, "我的") || strings.Contains(q, "我") || strings.Contains(q, "收到") {
		count, err := s.appRepo.CountByHR(hrID)
		if err == nil {
			parts = append(parts, fmt.Sprintf("您收到的投递总数: %d", count))
		}
	}

	// per-job statistics
	if strings.Contains(q, "岗位") || strings.Contains(q, "职位") || strings.Contains(q, "招聘") {
		jobs, total, err := s.jobRepo.ListByHR(hrID, 1, 50)
		if err == nil {
			parts = append(parts, fmt.Sprintf("您共有 %d 个岗位", total))
			for _, j := range jobs {
				count, _ := s.appRepo.CountByJob(j.ID)
				statusStr := "上架"
				if j.Status == 2 {
					statusStr = "下架"
				}
				parts = append(parts, fmt.Sprintf("- [%s] %s: 投递 %d 人", statusStr, j.Title, count))
			}
		}
	}

	// hot jobs (published jobs sorted by applications)
	if strings.Contains(q, "热门") || strings.Contains(q, "热度") {
		jobs, _, err := s.jobRepo.ListPublished(1, 50)
		if err == nil {
			type jobHot struct {
				title string
				count int64
			}
			var hots []jobHot
			for _, j := range jobs {
				c, _ := s.appRepo.CountByJob(j.ID)
				hots = append(hots, jobHot{j.Title, c})
			}
			parts = append(parts, "热门岗位排行 (按投递数):")
			for i, h := range hots {
				parts = append(parts, fmt.Sprintf("%d. %s: %d 人投递", i+1, h.title, h.count))
			}
		}
	}

	// total candidates
	if strings.Contains(q, "候选人") || strings.Contains(q, "用户") {
		total, err := s.appRepo.TotalCount()
		if err == nil {
			parts = append(parts, fmt.Sprintf("平台共有候选人投递记录: %d 条", total))
		}
	}

	// statistics summary as default
	if len(parts) == 0 {
		total, _ := s.appRepo.TotalCount()
		myCount, _ := s.appRepo.CountByHR(hrID)
		parts = append(parts, fmt.Sprintf("平台总投递数: %d, 您的岗位收到投递: %d", total, myCount))
	}

	return strings.Join(parts, "\n")
}

func (s *AIService) buildMessages(hrID int64, bizContext, question string) ([]*schema.Message, error) {
	history, err := s.chatRecordRepo.ListByHR(hrID)
	if err != nil {
		history = nil
	}
	if len(history) > 20 {
		history = history[len(history)-20:]
	}

	var messages []*schema.Message

	systemContent := fmt.Sprintf(`你是一个招聘系统数据分析助手。根据以下真实业务数据回答问题。

当前业务数据:
%s

规则:
1. 仅基于提供的数据库真实数据回答，不要编造任何数字。
2. 用简洁自然的中文回复，适当使用列表或表格。
3. 如果数据不足以回答问题，如实说明。
4. 回答控制在200字以内。`, bizContext)

	messages = append(messages, &schema.Message{
		Role:    schema.System,
		Content: systemContent,
	})

	for _, r := range history {
		messages = append(messages, &schema.Message{
			Role:    schema.RoleType(r.Role),
			Content: r.Content,
		})
	}

	// current user question
	messages = append(messages, &schema.Message{
		Role:    schema.User,
		Content: question,
	})

	return messages, nil
}
