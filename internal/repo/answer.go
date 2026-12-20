package repo

import (
	"context"
	"fmt"
	"terrariadle-backend/internal/db"
)

type AnswerRepo interface {
	GetAnswerData(ctx context.Context) (AnswerData, error)
	UpsertAnswerData(ctx context.Context, answerData *AnswerData) error
	GetGuessCounts(ctx context.Context) (PlayerGuessCounts, error)
	UpsertGuessCounts(ctx context.Context, guessCounts *PlayerGuessCounts) error
	IncrementGuessCount(ctx context.Context, field string) (PlayerGuessCounts, error)
}

// Bson field names for PlayerGuessCounts, used with IncrementGuessCount
const (
	DailySlashCountField  = "dailySlashCount"
	ConnectionsCountField = "connectionsCount"
	GuessTheNpcCountField = "guessTheNpcCount"
	HangmanCountField     = "hangmanCount"
	TerraTriviaCountField = "terratriviaCount"
)

type MongoAnswerRepo struct {
	database *db.MongoDB
}

func NewAnswerRepo(db *db.MongoDB) *MongoAnswerRepo {
	return &MongoAnswerRepo{
		database: db,
	}
}

func (r *MongoAnswerRepo) GetAnswerData(ctx context.Context) (AnswerData, error) {
	answerData, err := db.FindOne[AnswerData](ctx, r.database, "daily_solutions", db.Filter{"_id": 1})
	if err != nil {
		return AnswerData{}, fmt.Errorf("get daily solutions: %w", err)
	}

	return *answerData, nil
}

func (r *MongoAnswerRepo) UpsertAnswerData(ctx context.Context, answerData *AnswerData) error {
	err := db.Upsert(ctx, r.database, "daily_solutions", db.Filter{"_id": 1}, answerData)
	if err != nil {
		return fmt.Errorf("upserting daily solutions: %w", err)
	}

	return nil
}

func (r *MongoAnswerRepo) GetGuessCounts(ctx context.Context) (PlayerGuessCounts, error) {
	guessCounts, err := db.FindOne[PlayerGuessCounts](ctx, r.database, "player_guess_counts", db.Filter{"_id": 1})
	if err != nil {
		return PlayerGuessCounts{}, fmt.Errorf("get player guess counts: %w", err)
	}

	return *guessCounts, nil
}

func (r *MongoAnswerRepo) UpsertGuessCounts(ctx context.Context, guessCounts *PlayerGuessCounts) error {
	err := db.Upsert(ctx, r.database, "player_guess_counts", db.Filter{"_id": 1}, guessCounts)
	if err != nil {
		return fmt.Errorf("upserting player guess counts: %w", err)
	}

	return nil
}

func (r *MongoAnswerRepo) IncrementGuessCount(ctx context.Context, field string) (PlayerGuessCounts, error) {
	guessCounts, err := db.Increment[PlayerGuessCounts](ctx, r.database, "player_guess_counts", db.Filter{"_id": 1}, field)
	if err != nil {
		return PlayerGuessCounts{}, fmt.Errorf("incrementing guess count %s: %w", field, err)
	}

	return *guessCounts, nil
}
