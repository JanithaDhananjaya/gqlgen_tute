package database

import (
	"context"
	"errors"
	"gqlden_tute/graph/model"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type DB struct {
	client *mongo.Client
}

func Connect() *DB {
	connectionString := os.Getenv("MONGO_URI")
	if connectionString == "" {
		log.Fatal(errors.New("MONGODB_URL not set in environment"))
	}

	client, err := mongo.Connect(options.Client().ApplyURI(connectionString))

	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err = client.Ping(ctx, readpref.Primary())
	if err != nil {
		log.Fatal(err)
	}

	return &DB{client: client}
}

func (db *DB) GetJob(id string) *model.JobListing {
	jobCollection := db.client.Database("tute").Collection("jobs")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_id, err := bson.ObjectIDFromHex(id)
	if err != nil {
		log.Fatalf("Invalid ObjectID: %v", err)
	}
	filter := bson.M{"_id": _id}
	var jobListing model.JobListing
	err = jobCollection.FindOne(ctx, filter).Decode(&jobListing)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			log.Printf("No job found with id: %s", id)
			return nil
		}
		log.Fatal(err)
	}
	return &jobListing
}
func (db *DB) GetJobs() []*model.JobListing {
	jobCollection := db.client.Database("tute").Collection("jobs")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var jobListing []*model.JobListing
	cursor, err := jobCollection.Find(ctx, bson.D{})
	if err != nil {
		log.Fatal(err)
	}
	if err = cursor.All(context.TODO(), &jobListing); err != nil {
		panic(err)
	}

	return jobListing
}

func (db *DB) CreateJobListing(jobInfo model.CreateJobListingInput) *model.JobListing {
	jobCollection := db.client.Database("tute").Collection("jobs")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	inserted, err := jobCollection.InsertOne(ctx, bson.M{
		"title":       jobInfo.Title,
		"description": jobInfo.Description,
		"url":         jobInfo.URL,
		"company":     jobInfo.Company,
	})

	if err != nil {
		log.Fatal(err)
	}
	insertedID := inserted.InsertedID.(bson.ObjectID).Hex()
	returnJobListing := model.JobListing{
		ID:          insertedID,
		Title:       jobInfo.Title,
		URL:         jobInfo.URL,
		Company:     jobInfo.Company,
		Description: jobInfo.Description,
	}
	return &returnJobListing
}

func (db *DB) UpdateJobListing(id string, jobInfo model.UpdateJobListing) *model.JobListing {
	jobCollection := db.client.Database("tute").Collection("jobs")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	updateJobInfo := bson.M{}

	if jobInfo.Title != nil {
		updateJobInfo["title"] = *jobInfo.Title
	}
	if jobInfo.Description != nil {
		updateJobInfo["description"] = *jobInfo.Description
	}
	if jobInfo.URL != nil {
		updateJobInfo["url"] = *jobInfo.URL
	}

	_id, _ := bson.ObjectIDFromHex(id)
	filter := bson.M{"_id": _id}
	update := bson.M{"$set": updateJobInfo}
	result := jobCollection.FindOneAndUpdate(ctx, filter, update, options.FindOneAndUpdate().SetReturnDocument(1))

	var jobListing model.JobListing
	if err := result.Decode(&jobListing); err != nil {
		log.Fatal(err)
	}
	return &jobListing
}

func (db *DB) DeleteJobListing(id string) *model.DeleteJobResponse {
	jobCollection := db.client.Database("tute").Collection("jobs")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_id, _ := bson.ObjectIDFromHex(id)
	filter := bson.M{"_id": _id}
	_, err := jobCollection.DeleteOne(ctx, filter)
	if err != nil {
		log.Fatal(err)
	}

	return &model.DeleteJobResponse{DeleteJobID: id}
}
