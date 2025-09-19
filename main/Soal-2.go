package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"log"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
)


var (
	ctx = context.Background()
	rdb *redis.Client
)

type UserData struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}


type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}


func setupDatabase() {
	rdb = redis.NewClient(&redis.Options{

		Addr:     "redis-16308.c322.us-east-1-2.ec2.redns.redis-cloud.com:16308", 
		Password: "o71lcQJu8FRont05FYb6fM3FWp7P436a", 
		DB:       0,
	})

	if _, err := rdb.Ping(ctx).Result(); err != nil {
		log.Fatalf("Tidak bisa terhubung ke Redis Cloud: %v", err)
	}

	userData := UserData{
		Realname: "Aberto Doni Sianturi",
		Email:    "adss@gmail.com",
		Password: "f7c3bc1d808e04732adf679965ccc34ca7ae3441",
	}

	userJSON, err := json.Marshal(userData)
	if err != nil {
		log.Fatalf("Failed to marshal user data: %v", err)
	}


	err = rdb.Set(ctx, "login_aberto", userJSON, 0).Err()
	if err != nil {
		log.Fatalf("Failed to seed Redis data: %v", err)
	}
	log.Println("Redis connected and seeded with user 'aberto'")
}


func hashPassword(password string) string {
	hasher := sha1.New()
	hasher.Write([]byte(password))
	return hex.EncodeToString(hasher.Sum(nil))
}


func loginHandler(c *fiber.Ctx) error {

	req := new(LoginRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse request body"})
	}


	redisKey := "login_" + req.Username

	val, err := rdb.Get(ctx, redisKey).Result()
	if err == redis.Nil {

		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid username or password"})
	} else if err != nil {

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error"})
	}


	var storedUser UserData
	if err := json.Unmarshal([]byte(val), &storedUser); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Corrupted user data"})
	}


	providedPasswordHash := hashPassword(req.Password)

	if providedPasswordHash != storedUser.Password {

		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid username or password"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Login successful",
		"realname": storedUser.Realname,
		"email":    storedUser.Email,
	})
}

func main() {

	setupDatabase()

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Selamat Datang di API Login! Silakan kirim request POST ke /login.")
	})

	app.Post("/login", loginHandler)

	log.Println("Server is running on port 3000")
	log.Fatal(app.Listen(":3000"))
}