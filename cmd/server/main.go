package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"rate-limiter-challenge/internal/config"
	"rate-limiter-challenge/internal/infra/storage"
	"rate-limiter-challenge/internal/limiter"
	"rate-limiter-challenge/internal/web/middleware"

	"github.com/go-redis/redis/v8"
)

func main() {
	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Erro ao carregar configuração: %v", err)
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	if _, err := redisClient.Ping(ctx).Result(); err != nil {
		log.Fatalf("Não foi possível conectar ao Redis: %v", err)
	}
	defer redisClient.Close()
	log.Println("Conectado ao Redis com sucesso!")

	redisStorage := storage.NewRedisStorage(redisClient)

	rateLimiter := limiter.NewRateLimiter(redisStorage)

	limiterMiddleware := middleware.NewLimiterMiddleware(rateLimiter, cfg)

	mux := http.NewServeMux()

	helloHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	mux.Handle("/", limiterMiddleware.Handle(helloHandler))

	serverAddr := ":" + cfg.ServerPort
	log.Printf("Servidor web rodando na porta %s", cfg.ServerPort)
	if err := http.ListenAndServe(serverAddr, mux); err != nil {
		log.Fatalf("Erro ao iniciar o servidor: %v", err)
	}
}
