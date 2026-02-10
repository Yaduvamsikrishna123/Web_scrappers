package storage

import (
	"context"
	"fmt"
	"time"

	"web-scraper/internal/scraper"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoStorage handles MongoDB operations
type MongoStorage struct {
	client     *mongo.Client
	database   *mongo.Database
	collection *mongo.Collection
}

// ConnectMongo establishes a connection to MongoDB and returns a new MongoStorage instance
func ConnectMongo(uri, dbName, collectionName string) (*MongoStorage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Test the connection
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	db := client.Database(dbName)
	collection := db.Collection(collectionName)

	// Create indexes
	indexModel := mongo.IndexModel{
		Keys: bson.M{"url": 1},
		Options: options.Index().SetUnique(true),
	}
	_, err = collection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		return nil, fmt.Errorf("failed to create index: %w", err)
	}

	fmt.Println("✅ Successfully connected to MongoDB")
	return &MongoStorage{
		client:     client,
		database:   db,
		collection: collection,
	}, nil
}

// Save stores a new scraped data record
func (m *MongoStorage) Save(data *scraper.ScrapedData) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data.ScrapedAt = time.Now()
	result, err := m.collection.InsertOne(ctx, data)
	if err != nil {
		return "", fmt.Errorf("failed to insert document: %w", err)
	}

	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		return oid.Hex(), nil
	}
	return "", fmt.Errorf("failed to get inserted ID")
}

// FindByURL finds a document by its URL
func (m *MongoStorage) FindByURL(url string) (*scraper.ScrapedData, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var result scraper.ScrapedData
	err := m.collection.FindOne(ctx, bson.M{"url": url}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find document: %w", err)
	}

	return &result, nil
}

// Update updates an existing document
func (m *MongoStorage) Update(data *scraper.ScrapedData) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data.ScrapedAt = time.Now()
	_, err := m.collection.ReplaceOne(
		ctx,
		bson.M{"url": data.URL},
		data,
		options.Replace().SetUpsert(true),
	)

	if err != nil {
		return fmt.Errorf("failed to update document: %w", err)
	}

	return nil
}

// ListAll retrieves all scraped data with pagination
func (m *MongoStorage) ListAll(page, limit int) ([]scraper.ScrapedData, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	opts := options.Find()
	opts.SetSkip(int64((page - 1) * limit))
	opts.SetLimit(int64(limit))

	cursor, err := m.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find documents: %w", err)
	}
	defer cursor.Close(ctx)

	var results []scraper.ScrapedData
	if err = cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("failed to decode documents: %w", err)
	}

	return results, nil
}

// Delete removes a document by URL
func (m *MongoStorage) Delete(url string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := m.collection.DeleteOne(ctx, bson.M{"url": url})
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	return nil
}

// Close closes the MongoDB connection (implements Storage interface)
func (ms *MongoStorage) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := ms.client.Disconnect(ctx); err != nil {
		return fmt.Errorf("error disconnecting from MongoDB: %w", err)
	}

	return nil
}

// Disconnect is an alias for Close for backward compatibility
func (ms *MongoStorage) Disconnect() error {
	return ms.Close()
}
