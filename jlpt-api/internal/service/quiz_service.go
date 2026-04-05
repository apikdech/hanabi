package service

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	generated "github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	"github.com/redis/go-redis/v9"
)

type QuizService struct {
	db         *generated.Queries
	redis      *redis.Client
	srsService *SRSService
}

func NewQuizService(db *generated.Queries, redis *redis.Client, srs *SRSService) *QuizService {
	return &QuizService{db: db, redis: redis, srsService: srs}
}

func (s *QuizService) GetNextQuestion(ctx context.Context, userID string, level int, mode string) (generated.Question, error) {
	return s.db.GetRandomQuestionByLevel(ctx, int16(level))
}

type AnswerResult struct {
	IsCorrect     bool   `json:"is_correct"`
	CorrectAnswer string `json:"correct_answer"`
	AnswerID      string `json:"answer_id"`
}

func (s *QuizService) SubmitAnswer(ctx context.Context, userID string, questionID string, chosenIdx int, timeTakenMs int) (*AnswerResult, error) {
	var questionUUID pgtype.UUID
	if err := questionUUID.Scan(questionID); err != nil {
		return nil, fmt.Errorf("invalid question ID: %w", err)
	}

	question, err := s.db.GetQuestion(ctx, questionUUID)
	if err != nil {
		return nil, fmt.Errorf("question not found: %w", err)
	}

	isCorrect := int(question.CorrectIdx) == chosenIdx

	var userUUID pgtype.UUID
	if err := userUUID.Scan(userID); err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	answer, err := s.db.CreateUserAnswer(ctx, generated.CreateUserAnswerParams{
		UserID:     userUUID,
		QuestionID: questionUUID,
		ChosenIdx:  int16(chosenIdx),
		IsCorrect:  isCorrect,
		TimeTakenMs: pgtype.Int4{
			Int32: int32(timeTakenMs),
			Valid: true,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to save answer: %w", err)
	}

	s.updateWeaknessScore(ctx, userID, int(question.JlptLevel), questionID, isCorrect)

	if s.srsService != nil {
		s.srsService.OnAnswer(ctx, userID, questionID, isCorrect, timeTakenMs)
	}

	return &AnswerResult{
		IsCorrect:     isCorrect,
		CorrectAnswer: fmt.Sprintf("Option %d", question.CorrectIdx),
		AnswerID:      answer.ID.String(),
	}, nil
}

func (s *QuizService) updateWeaknessScore(ctx context.Context, userID string, level int, questionID string, isCorrect bool) {
	key := fmt.Sprintf("weakness:%s:%d", userID, level)
	alpha := 0.3

	current, _ := s.redis.ZScore(ctx, key, questionID).Result()
	var next float64
	if isCorrect {
		next = current * (1 - alpha)
	} else {
		next = current*(1-alpha) + 1.0*alpha
	}
	s.redis.ZAdd(ctx, key, redis.Z{Score: next, Member: questionID})
}
