package db

import (
	"context"
	"errors"
	"fmt"
	"terrariadle-backend/internal/domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDB struct {
	client *mongo.Client
	dbName string
}

type Filter map[string]any

func Connect(uri, dbName string) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Optimized pool initialization for 1 vCPU environments and strict cloud firewalls
	opts := options.Client().
		ApplyURI(uri).
		SetMinPoolSize(2).
		SetMaxPoolSize(15).
		SetMaxConnIdleTime(2 * time.Minute).
		SetTimeout(10 * time.Second)

	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("connect to MongoDB: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("ping MongoDB: %w", err)
	}

	return &MongoDB{client: client, dbName: dbName}, nil
}

func FindOne[T any](ctx context.Context, m *MongoDB, collectionName string, filter Filter) (*T, error) {
	collection := m.client.Database(m.dbName).Collection(collectionName)

	var result T

	err := collection.FindOne(ctx, bson.M(filter)).Decode(&result)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("%w: %w", domain.ErrUserNotFound, err)
		}
		return nil, fmt.Errorf("find one from %s with the filter %v: %w", collectionName, filter, err)
	}

	return &result, nil
}

func GetAll[T any](ctx context.Context, m *MongoDB, collectionName string) ([]T, error) {
	collection := m.client.Database(m.dbName).Collection(collectionName)

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, fmt.Errorf("get all in %s: %w", collectionName, err)
	}
	defer cursor.Close(ctx)

	var result []T
	if err := cursor.All(ctx, &result); err != nil {
		return nil, fmt.Errorf("decode %s into %T: %w", collectionName, result, err)
	}

	return result, nil
}

func Upsert(ctx context.Context, m *MongoDB, collectionName string, filter Filter, update any) error {
	collection := m.client.Database(m.dbName).Collection(collectionName)

	opts := options.Update().SetUpsert(true)

	_, err := collection.UpdateOne(ctx, bson.M(filter), bson.M{"$set": update}, opts)
	if err != nil {
		return fmt.Errorf("upsert %v into document with filter %v: %w", update, filter, err)
	}

	return nil
}

func Increment[T any](ctx context.Context, m *MongoDB, collectionName string, filter Filter, field string) (*T, error) {
	collection := m.client.Database(m.dbName).Collection(collectionName)

	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)

	var result T

	err := collection.FindOneAndUpdate(ctx, bson.M(filter), bson.M{"$inc": bson.M{field: 1}}, opts).Decode(&result)
	if err != nil {
		return nil, fmt.Errorf("increment %s.%s: %w", collectionName, field, err)
	}

	return &result, nil
}

func DeleteAll(ctx context.Context, m *MongoDB, collectionName string) error {
	collection := m.client.Database(m.dbName).Collection(collectionName)
	if _, err := collection.DeleteMany(ctx, bson.D{}); err != nil {
		return fmt.Errorf("delete all documents from %s: %w", collectionName, err)
	}
	return nil
}

func Close(ctx context.Context, m *MongoDB) error {
	return m.client.Disconnect(ctx)
}
