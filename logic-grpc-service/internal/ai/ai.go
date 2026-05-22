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

	// always include: my received count
	myCount, _ := s.appRepo.CountByHR(hrID)
	parts = append(parts, fmt.Sprintf("您收到的投递总数: %d", myCount))

	// always include: per-job breakdown
	jobs, jobTotal, err := s.jobRepo.ListByHR(hrID, 1, 50)
	if err == nil {
		parts = append(parts, fmt.Sprintf("您共有 %d 个岗位（含上架和下架）", jobTotal))
		for _, j := range jobs {
			count, _ := s.appRepo.CountByJob(j.ID)
			statusStr := "上架"
			if j.Status == 2 {
				statusStr = "下架"
			}
			parts = append(parts, fmt.Sprintf("- [%s] %s (ID:%d): %d 人投递", statusStr, j.Title, j.ID, count))
		}
	} else {
		parts = append(parts, "岗位数据: 查询出错")
	}

	// total platform stats
	if strings.Contains(q, "全部") || strings.Contains(q, "所有") || strings.Contains(q, "总") || strings.Contains(q, "平台") {
		total, err := s.appRepo.TotalCount()
		if err == nil {
			parts = append(parts, fmt.Sprintf("全平台投递总人数: %d", total))
		}
	}

	// hot jobs
	if strings.Contains(q, "热门") || strings.Contains(q, "热度") {
		pubJobs, _, err := s.jobRepo.ListPublished(1, 50)
		if err == nil {
			type jobHot struct{ title string; count int64 }
			var hots []jobHot
			for _, j := range pubJobs {
				c, _ := s.appRepo.CountByJob(j.ID)
				hots = append(hots, jobHot{j.Title, c})
			}
			parts = append(parts, "全平台热门岗位排行:")
			for i, h := range hots {
				parts = append(parts, fmt.Sprintf("%d. %s: %d 人投递", i+1, h.title, h.count))
			}
		}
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
