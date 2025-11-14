package controllers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/tmc/langchaingo/llms/openai"
	database "github.com/virtuality0/magic-stream/server/magic-stream/db"
	model "github.com/virtuality0/magic-stream/server/magic-stream/models"
	"github.com/virtuality0/magic-stream/server/magic-stream/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var movieCollection *mongo.Collection = database.OpenCollection("movies")
var rankingCollection *mongo.Collection = database.OpenCollection("rankings")
var validate = validator.New()

func GetMovies() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c, 15*time.Second)
		// to ensure context resources are cleaned up when function exits
		defer cancel()

		var movies []model.Movie

		cursor, err := movieCollection.Find(ctx, bson.M{})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong!"})
			return
		}
		// ensures cursor is closed to free db resources
		defer cursor.Close(ctx)

		if err = cursor.All(ctx, &movies); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get movies"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"movies": movies})
	}
}

func GetMovieByImdbId() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c, 15*time.Second)
		defer cancel()

		movieId := c.Param("imdb_id")

		if movieId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No movie id passed"})
			return
		}

		var movie model.Movie
		err := movieCollection.FindOne(ctx, bson.M{"imdb_id": movieId}).Decode(&movie)

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"movie": movie})
	}
}

func AddMovie() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c, 15*time.Second)
		defer cancel()

		var movie model.Movie
		//  converting request body in json to struct object
		if err := c.ShouldBindJSON(&movie); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		if err := validate.Struct(movie); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
			return
		}

		result, err := movieCollection.InsertOne(ctx, movie)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error!"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Movie added", "movie_id": result.InsertedID})
	}
}

func UpdateMovieReview() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, err := utils.GetRoleFromContext(c)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No role found in context"})
			return
		}

		if role != "Admin" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Admin operation"})
			return
		}

		movieId := c.Param("imdb_id")

		if movieId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No movie id provided"})
			return
		}

		var req struct {
			AdminReview string `json:"admin_review"`
		}

		var res struct {
			Sentiment   string `json:"sentiment"`
			AdminReview string `json:"admin_review"`
		}

		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		sentiment, rankValue, err := GetReviewRanking(req.AdminReview)
		fmt.Println("values : ", sentiment, rankValue)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Error getting movie ranking"})
			return
		}

		filter := bson.M{"imdb_id": movieId}
		update := bson.M{
			"$set": bson.M{
				"admin_review": req.AdminReview,
				"ranking": bson.M{
					"rank":      rankValue,
					"sentiment": sentiment,
				},
			},
		}

		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		result, err := movieCollection.UpdateOne(ctx, filter, update)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating movie riview"})
			return
		}

		if result.MatchedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
			return
		}

		res.AdminReview = req.AdminReview
		res.Sentiment = sentiment
		c.JSON(http.StatusOK, gin.H{"message": "Movie review updated"})
	}
}

func GetReviewRanking(admin_review string) (string, int, error) {
	rankings, err := GetRankings()
	if err != nil {
		return "", 0, err
	}

	sentiment := ""

	for _, ranking := range rankings {
		if ranking.Rank != 0 {
			sentiment = sentiment + ranking.Sentiment + ","
		}
	}

	sentiment = strings.Trim(sentiment, ",")

	err = godotenv.Load(".env")

	if err != nil {
		log.Println("Env file not found")
	}

	openApiKey := os.Getenv("OPENAI_API_KEY")

	if openApiKey == "" {
		return "", 0, errors.New("Open api key not found")
	}

	llm, err := openai.New(openai.WithToken(openApiKey))
	if err != nil {
		return "", 0, err
	}

	// read base prompt
	basePromptTemplate := os.Getenv("BASE_PROMPT")
	basePrompt := strings.Replace(basePromptTemplate, "{rankings}", sentiment, 1)

	fmt.Println("here")
	reponse, err := llm.Call(context.Background(), basePrompt)
	if err != nil {
		return "", 0, err
	}

	fmt.Println("after llm call")

	rankVal := 0
	for _, ranking := range rankings {
		if ranking.Sentiment == reponse {
			rankVal = ranking.Rank
			break
		}
	}

	fmt.Println("rank_value", rankVal)
	return reponse, rankVal, nil
}

func GetRankings() ([]model.Ranking, error) {
	var rankings []model.Ranking

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cursor, err := rankingCollection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &rankings); err != nil {
		return nil, err
	}

	fmt.Println("rankings : ", rankings)
	return rankings, nil
}

func GetRecommendedMovies() gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, err := utils.GetUserIdFromContext(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": "UserId not found"})
			return
		}

		genres, err := GetUserFavoriteGenres(userId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		err = godotenv.Load(".env")
		if err != nil {
			log.Println("Warning: .env file not found")
		}

		var recommendedMovieLimit int64 = 5
		recommendedMovieLimitStr := os.Getenv("RECOMMENDED_MOVIE_LIMIT")
		if recommendedMovieLimitStr != "" {
			recommendedMovieLimit, _ = strconv.ParseInt(recommendedMovieLimitStr, 10, 32)
		}

		findOptions := options.Find()
		findOptions.SetSort(bson.D{{Key: "ranking.rank", Value: 1}})
		findOptions.SetLimit(recommendedMovieLimit)
		filter := bson.M{"genre.name": bson.M{"$in": genres}}

		var ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		cursor, err := movieCollection.Find(ctx, filter, findOptions)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching movies"})
			return
		}

		defer cursor.Close(ctx)
		var recommendedMovies []model.Movie
		if err := cursor.All(ctx, &recommendedMovies); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching movies"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"movies": recommendedMovies})
	}
}

func GetUserFavoriteGenres(userId string) ([]string, error) {
	var ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println(userId)
	filter := bson.M{"user_id": userId}
	projection := bson.M{
		"favorite_genres": 1,
		"_id":             0,
	}

	var result bson.M
	opts := options.FindOne().SetProjection(projection)
	err := users.FindOne(ctx, filter, opts).Decode(&result)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return []string{}, nil
		}
	}

	favoriteGenres, ok := result["favorite_genres"].(bson.A)

	if !ok {
		return []string{}, errors.New("Unable to retreive favorite genres")
	}

	var genres []string
	for _, item := range favoriteGenres {
		if genreMap, ok := item.(bson.D); ok {
			for _, elem := range genreMap {
				if elem.Key == "name" {
					if name, ok := elem.Value.(string); ok {
						genres = append(genres, name)
					}
				}
			}
		}
	}
	return genres, nil
}
