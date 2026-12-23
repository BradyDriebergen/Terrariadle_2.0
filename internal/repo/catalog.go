package repo

import (
	"context"
	"fmt"
	"terrariadle-backend/internal/db"
	"terrariadle-backend/internal/domain"
)

type CatalogRepo interface {
	GetWeapons(ctx context.Context) ([]domain.Weapon, error)
	GetCategories(ctx context.Context) ([]domain.Category, error)
	GetNpcs(ctx context.Context) ([]domain.Npc, error)
	GetEnemies(ctx context.Context) ([]domain.Enemy, error)
	GetTriviaQuestions(ctx context.Context) ([]domain.TriviaQuestion, error)
}

type MongoCatalogRepo struct {
	database *db.MongoDB
}

func NewCatalogRepo(db *db.MongoDB) *MongoCatalogRepo {
	return &MongoCatalogRepo{
		database: db,
	}
}

func (r *MongoCatalogRepo) GetWeapons(ctx context.Context) ([]domain.Weapon, error) {
	weaponCatalog, err := db.GetAll[weapon](ctx, r.database, "daily_slash_weapons")
	if err != nil {
		return []domain.Weapon{}, fmt.Errorf("get weapons: %w", err)
	}

	return toDomainWeapons(weaponCatalog), nil
}

func (r *MongoCatalogRepo) GetCategories(ctx context.Context) ([]domain.Category, error) {
	categoryCatalog, err := db.GetAll[category](ctx, r.database, "connections_categories")
	if err != nil {
		return []domain.Category{}, fmt.Errorf("get categories: %w", err)
	}

	return toDomainCategories(categoryCatalog), nil
}

func (r *MongoCatalogRepo) GetNpcs(ctx context.Context) ([]domain.Npc, error) {
	npcCatalog, err := db.GetAll[npc](ctx, r.database, "guess_the_npc_npcs")
	if err != nil {
		return []domain.Npc{}, fmt.Errorf("get npcs: %w", err)
	}

	return toDomainNpcs(npcCatalog), nil
}

func (r *MongoCatalogRepo) GetEnemies(ctx context.Context) ([]domain.Enemy, error) {
	enemyCatalog, err := db.GetAll[enemy](ctx, r.database, "hangman_enemies")
	if err != nil {
		return []domain.Enemy{}, fmt.Errorf("get enemies: %w", err)
	}

	return toDomainEnemies(enemyCatalog), nil
}

func (r *MongoCatalogRepo) GetTriviaQuestions(ctx context.Context) ([]domain.TriviaQuestion, error) {
	triviaCatalog, err := db.GetAll[triviaQuestion](ctx, r.database, "terratrivia_questions")
	if err != nil {
		return []domain.TriviaQuestion{}, fmt.Errorf("get trivia questions: %w", err)
	}

	return toDomainTriviaQuestions(triviaCatalog), nil
}
