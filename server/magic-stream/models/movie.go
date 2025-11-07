package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Genre struct {
	GenreId int    `bson:"genre_id" json:"genre_id" validate:"required"`
	Name    string `bson:"name" json:"name" validate:"required,min=2,max=50"`
}

type Ranking struct {
	Rank      int    `bson:"rank" json:"rank" validate:"required"`
	Sentiment string `bson:"sentiment" json:"sentiment" validate:"required"`
}

type Movie struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"_id"`
	ImdbID      string        `bson:"imdb_id" json:"imdb_id" validate:"required"`
	Title       string        `bson:"title" json:"title" validate:"required,min=2,max=250"`
	PosterPath  string        `bson:"poster_path" json:"poster_path" validate:"required,url"`
	TrailerId   string        `bson:"trailer_id" json:"trailer_id" validate:"required"`
	Genre       []Genre       `bson:"genre" json:"genre" validate:"required,dive"` // dive means validation will also affect the Genre struct
	AdminReview string        `bson:"admin_review" json:"admin_review"`
	Ranking     Ranking       `bson:"ranking" json:"ranking"`
}
