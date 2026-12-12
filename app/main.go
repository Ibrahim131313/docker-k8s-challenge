
package main

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "os"

    "github.com/go-redis/redis/v8"
    "github.com/gorilla/mux"
)

var ctx = context.Background()
var rdb *redis.Client

func main() {

    // Redis configuration
    redisHost := os.Getenv("REDIS_HOST")
    redisPort := os.Getenv("REDIS_PORT")
    appPort := os.Getenv("APP_PORT")

    if redisHost == "" {
        redisHost = "redis"
    }

    if redisPort == "" {
        redisPort = "6379"
    }

    if appPort == "" {
        appPort = "80"
    }

    // Initialize Redis client
    rdb = redis.NewClient(&redis.Options{
        Addr:     fmt.Sprintf("%s:%s", redisHost, redisPort),
        Password: "",
        DB:       0,
    })

    // Check Redis connection
    if err := rdb.Ping(ctx).Err(); err != nil {
        log.Fatal("Redis connection failed: ", err)
    }

    log.Println("Redis connected successfully!")

    // HTTP routes
    router := mux.NewRouter()
    router.HandleFunc("/", hello).Methods("GET")

    log.Println("Server running on port ", appPort)

    log.Fatal(http.ListenAndServe(":"+appPort, router))
}

func hello(w http.ResponseWriter, r *http.Request) {

    log.Println("A new visitor!")

    // Increment visitors counter
    visits, err := rdb.Incr(ctx, "visits").Result()

    if err != nil {
        log.Println("Redis error:", err)
        http.Error(w, "Redis error", http.StatusServiceUnavailable)
        return
    }

    fmt.Fprintf(w, "Hello, World! You are visitor number %d.", visits)
}
