package home

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/1995parham-teaching/fandogh/internal/fs"
	"github.com/1995parham-teaching/fandogh/internal/model"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.opentelemetry.io/otel/trace"
)

var (
	ErrIDNotFound = errors.New("home id does not exist")
	ErrIDNotEmpty = errors.New("home id must be empty")
)

// MongoHome communicate with homes collection in MongoDB.
type MongoHome struct {
	DB     *mongo.Database
	S3     *s3.Client
	Tracer trace.Tracer
}

const (
	// Collection is a name of the MongoDB collection for homes.
	Collection = "homes"

	// Bucket for storing photos.
	Bucket = "photos"

	idField = "_id"
)

// NewMongoHome creates new Home store.
func NewMongoHome(db *mongo.Database, client *s3.Client, tracer trace.Tracer) *MongoHome {
	return &MongoHome{
		DB:     db,
		Tracer: tracer,
		S3:     client,
	}
}

// Provide creates new Home store for dependency injection.
func Provide(db *mongo.Database, client *s3.Client, tracer trace.Tracer) *MongoHome {
	return NewMongoHome(db, client, tracer)
}

// Set saves given home in database and returns its id.
func (s *MongoHome) Set(ctx context.Context, home *model.Home, photos []model.Photo) error {
	ctx, span := s.Tracer.Start(ctx, "store.home.set")
	defer span.End()

	err := fs.Bucket(ctx, s.S3, Bucket)
	if err != nil {
		span.RecordError(err)

		return fmt.Errorf("s3 bucket creation/checking failed: %w", err)
	}

	if home.ID != "" {
		span.RecordError(ErrIDNotEmpty)

		return ErrIDNotEmpty
	}

	home.ID = bson.NewObjectID().Hex()

	if home.Photos == nil {
		home.Photos = make(map[string]string)
	}

	for _, photo := range photos {
		home.Photos[photo.Name] = fs.Generate(home.ID, photo.Name)

		// nolint: exhaustruct_v5
		_, err = s.S3.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(Bucket),
			Key:         aws.String(home.Photos[photo.Name]),
			Body:        bytes.NewReader(photo.Content),
			ContentType: aws.String(photo.ContentType),
		})
		if err != nil {
			span.RecordError(err)

			return fmt.Errorf("s3 object creation failed: %w", err)
		}
	}

	users := s.DB.Collection(Collection)

	_, err = users.InsertOne(ctx, home)
	if err != nil {
		span.RecordError(err)

		return fmt.Errorf("mongodb failed: %w", err)
	}

	return nil
}

// Get retrieves home of the given id if it exists.
func (s *MongoHome) Get(ctx context.Context, id string) (model.Home, error) {
	ctx, span := s.Tracer.Start(ctx, "store.home.get")
	defer span.End()

	record := s.DB.Collection(Collection).FindOne(ctx, bson.M{
		idField: id,
	})

	var home model.Home

	err := record.Decode(&home)
	if err != nil {
		span.RecordError(err)

		if errors.Is(err, mongo.ErrNoDocuments) {
			return home, ErrIDNotFound
		}

		return home, fmt.Errorf("mongodb failed: %w", err)
	}

	return home, nil
}

// List retrieves homes with pagination.
func (s *MongoHome) List(ctx context.Context, skip, limit int64) (ListResult, error) {
	ctx, span := s.Tracer.Start(ctx, "store.home.list")
	defer span.End()

	collection := s.DB.Collection(Collection)

	total, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		span.RecordError(err)

		return ListResult{}, fmt.Errorf("mongodb count failed: %w", err)
	}

	// without an order, pages can repeat a home or miss one.
	// nolint: exhaustruct_v5
	opts := options.Find().SetSort(bson.M{idField: 1}).SetSkip(skip).SetLimit(limit)

	cursor, err := collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		span.RecordError(err)

		return ListResult{}, fmt.Errorf("mongodb find failed: %w", err)
	}

	defer func() { _ = cursor.Close(ctx) }()

	var homes []model.Home

	if err := cursor.All(ctx, &homes); err != nil {
		span.RecordError(err)

		return ListResult{}, fmt.Errorf("mongodb cursor decode failed: %w", err)
	}

	if homes == nil {
		homes = []model.Home{}
	}

	return ListResult{
		Homes: homes,
		Total: total,
		Skip:  skip,
		Limit: limit,
	}, nil
}

// Update modifies an existing home by its ID.
func (s *MongoHome) Update(ctx context.Context, id string, home model.Home) error {
	ctx, span := s.Tracer.Start(ctx, "store.home.update")
	defer span.End()

	collection := s.DB.Collection(Collection)

	result, err := collection.UpdateOne(ctx, bson.M{idField: id}, bson.M{
		"$set": bson.M{
			"title":            home.Title,
			"location":         home.Location,
			"description":      home.Description,
			"peoples":          home.Peoples,
			"room":             home.Room,
			"bed":              home.Bed,
			"rooms":            home.Rooms,
			"bathrooms":        home.Bathrooms,
			"smoking":          home.Smoking,
			"guest":            home.Guest,
			"pet":              home.Pet,
			"bills_included":   home.BillsIncluded,
			"contract":         home.Contract,
			"security_deposit": home.SecurityDeposit,
			"price":            home.Price,
		},
	})
	if err != nil {
		span.RecordError(err)

		return fmt.Errorf("mongodb update failed: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrIDNotFound
	}

	return nil
}
