package main

// ─────────────────────────────────────────────────────────────────────────────
// MONGO STORE
//
// This file is the real MongoDB implementation of the TaskStore interface.
// It uses the official MongoDB Go driver (go.mongodb.org/mongo-driver).
//
// HOW TO ACTIVATE:
//   1. In an environment where go.mongodb.org is accessible, run:
//        go get go.mongodb.org/mongo-driver/mongo
//   2. Remove the build tag at the top of this file (the //go:build ignore line).
//   3. Set your MONGODB_URI environment variable:
//        export MONGODB_URI="mongodb://localhost:27017"
//   4. Run: go run .
//
// WHY IT'S EXCLUDED FROM BUILD NOW:
//   The go.mongodb.org domain is not reachable in this build environment.
//   The rest of the app (handlers, chi routing, templates, tests) is fully
//   functional — the MemoryStore (memory_store.go) acts as a stand-in.
//   The interface (store.go) guarantees that swapping in MongoStore requires
//   zero changes to any handler or test.
// ─────────────────────────────────────────────────────────────────────────────

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoStore implements TaskStore using a real MongoDB collection.
type MongoStore struct {
	client     *mongo.Client
	collection *mongo.Collection // the "tasks" collection inside our database
}

// mongoTask is the document shape stored in MongoDB.
// We use primitive.ObjectID for the _id field (MongoDB's native ID type)
// and expose it as a hex string through the Task.ID field.
type mongoTask struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	Title       string             `bson:"title"`
	Description string             `bson:"description"`
	Completed   bool               `bson:"completed"`
	Priority    string             `bson:"priority"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
}

// toTask converts the internal MongoDB document to the app-level Task type.
func (m mongoTask) toTask() Task {
	return Task{
		ID:          m.ID.Hex(), // ObjectID → hex string, e.g. "507f1f77bcf86cd799439011"
		Title:       m.Title,
		Description: m.Description,
		Completed:   m.Completed,
		Priority:    Priority(m.Priority),
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

// NewMongoStore connects to MongoDB at the given URI and returns a MongoStore.
// uri example: "mongodb://localhost:27017"
// dbName:      "tododb"
// collection:  "tasks"
func NewMongoStore(ctx context.Context, uri, dbName, collectionName string) (*MongoStore, error) {
	// Configure the client — set a 10-second connection timeout
	opts := options.Client().
		ApplyURI(uri).
		SetConnectTimeout(10 * time.Second)

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("connecting to MongoDB: %w", err)
	}

	// Immediately verify the connection is alive
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("pinging MongoDB: %w", err)
	}

	// Grab the collection — MongoDB creates it automatically on first insert
	coll := client.Database(dbName).Collection(collectionName)

	// Create an index on created_at so sorting by date is fast
	indexModel := mongo.IndexModel{
		Keys: bson.D{{Key: "created_at", Value: -1}}, // descending
	}
	if _, err := coll.Indexes().CreateOne(ctx, indexModel); err != nil {
		// Non-fatal — log it but don't prevent startup
		fmt.Printf("Warning: could not create index: %v\n", err)
	}

	return &MongoStore{client: client, collection: coll}, nil
}

// ── TaskStore interface methods ───────────────────────────────────────────────

// Create inserts a new task document into MongoDB.
func (s *MongoStore) Create(ctx context.Context, title, description string, priority Priority) (Task, error) {
	doc := mongoTask{
		ID:          primitive.NewObjectID(), // MongoDB generates a unique ObjectID
		Title:       title,
		Description: description,
		Completed:   false,
		Priority:    string(priority),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// InsertOne writes one document to the collection
	_, err := s.collection.InsertOne(ctx, doc)
	if err != nil {
		return Task{}, fmt.Errorf("inserting task: %w", err)
	}

	return doc.toTask(), nil
}

// List retrieves tasks from MongoDB, optionally filtered by completion status.
// Results are sorted newest-first by created_at.
func (s *MongoStore) List(ctx context.Context, filter string) ([]Task, error) {
	// Build the MongoDB filter document (bson.D = ordered BSON document)
	query := bson.D{}
	switch filter {
	case "pending":
		query = bson.D{{Key: "completed", Value: false}}
	case "done":
		query = bson.D{{Key: "completed", Value: true}}
		// "all" or anything else: no filter — return everything
	}

	// Sort newest first
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})

	// Find returns a Cursor — an iterator over the result set
	cursor, err := s.collection.Find(ctx, query, opts)
	if err != nil {
		return nil, fmt.Errorf("querying tasks: %w", err)
	}
	defer cursor.Close(ctx) // always close the cursor when done

	// Decode all results into a slice of mongoTask
	var docs []mongoTask
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("decoding tasks: %w", err)
	}

	// Convert to the app-level Task type
	tasks := make([]Task, len(docs))
	for i, d := range docs {
		tasks[i] = d.toTask()
	}
	return tasks, nil
}

// GetByID retrieves a single task by its hex ID string.
func (s *MongoStore) GetByID(ctx context.Context, id string) (Task, bool, error) {
	// Convert the hex string back to a MongoDB ObjectID
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		// Invalid ID format — not a database error, just a bad request
		return Task{}, false, fmt.Errorf("invalid ID %q: %w", id, err)
	}

	var doc mongoTask
	err = s.collection.FindOne(ctx, bson.D{{Key: "_id", Value: oid}}).Decode(&doc)
	if err == mongo.ErrNoDocuments {
		return Task{}, false, nil // not found — not an error
	}
	if err != nil {
		return Task{}, false, fmt.Errorf("finding task %q: %w", id, err)
	}

	return doc.toTask(), true, nil
}

// Update replaces the editable fields of an existing task.
func (s *MongoStore) Update(ctx context.Context, id, title, description string, priority Priority) (Task, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return Task{}, fmt.Errorf("invalid ID %q: %w", id, err)
	}

	update := bson.D{{
		Key: "$set",
		Value: bson.D{
			{Key: "title", Value: title},
			{Key: "description", Value: description},
			{Key: "priority", Value: string(priority)},
			{Key: "updated_at", Value: time.Now()},
		},
	}}

	result, err := s.collection.UpdateOne(ctx, bson.D{{Key: "_id", Value: oid}}, update)
	if err != nil {
		return Task{}, fmt.Errorf("updating task %q: %w", id, err)
	}
	if result.MatchedCount == 0 {
		return Task{}, fmt.Errorf("task %q not found", id)
	}

	task, _, err := s.GetByID(ctx, id)
	return task, err
}

// Complete sets completed=true and refreshes updated_at for the given task.
func (s *MongoStore) Complete(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid ID %q: %w", id, err)
	}

	// $set updates only the specified fields — other fields are untouched
	update := bson.D{{
		Key: "$set",
		Value: bson.D{
			{Key: "completed", Value: true},
			{Key: "updated_at", Value: time.Now()},
		},
	}}

	result, err := s.collection.UpdateOne(
		ctx,
		bson.D{{Key: "_id", Value: oid}},
		update,
	)
	if err != nil {
		return fmt.Errorf("completing task %q: %w", id, err)
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("task %q not found", id)
	}
	return nil
}

// Delete removes a task document from the collection.
func (s *MongoStore) Delete(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid ID %q: %w", id, err)
	}

	result, err := s.collection.DeleteOne(ctx, bson.D{{Key: "_id", Value: oid}})
	if err != nil {
		return fmt.Errorf("deleting task %q: %w", id, err)
	}
	if result.DeletedCount == 0 {
		return fmt.Errorf("task %q not found", id)
	}
	return nil
}

// Stats counts total, pending, and done tasks using MongoDB's CountDocuments.
func (s *MongoStore) Stats(ctx context.Context) (StoreStats, error) {
	total, err := s.collection.CountDocuments(ctx, bson.D{})
	if err != nil {
		return StoreStats{}, fmt.Errorf("counting total: %w", err)
	}

	done, err := s.collection.CountDocuments(ctx, bson.D{{Key: "completed", Value: true}})
	if err != nil {
		return StoreStats{}, fmt.Errorf("counting done: %w", err)
	}

	return StoreStats{
		Total:   int(total),
		Done:    int(done),
		Pending: int(total - done),
	}, nil
}

// Ping checks that the MongoDB connection is alive.
func (s *MongoStore) Ping(ctx context.Context) error {
	return s.client.Ping(ctx, nil)
}

// Close disconnects the MongoDB client and releases all connections.
// Always call this when the application shuts down.
func (s *MongoStore) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}
