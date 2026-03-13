package main

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/go-redis/redis/v8"
)

// Category struct
type Category struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

// Dummy database function
func getCategoriesFromDB() []Category {
    return []Category{
        {ID: 1, Name: "Electronics"},
        {ID: 2, Name: "Books"},
        {ID: 3, Name: "Fashion"},
    }
}

var ctx = context.Background()

func main() {
    // Redis client
    rdb := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })

    r := gin.Default()

    r.GET("/categories", func(c *gin.Context) {
        // Redis check
        val, err := rdb.Get(ctx, "categories:all").Result()
        if err == redis.Nil {
            // Cache miss → fetch from DB
            categories := getCategoriesFromDB()
            jsonData, _ := json.Marshal(categories)

            // Save to Redis with TTL 1 hour
            rdb.Set(ctx, "categories:all", jsonData, time.Hour)

            c.JSON(http.StatusOK, categories)
        } else if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        } else {
            // Cache hit → return cached data
            var categories []Category
            json.Unmarshal([]byte(val), &categories)
            c.JSON(http.StatusOK, categories)
        }
    })

    fmt.Println("Server running at http://localhost:8080")
    r.Run(":8080")
}
