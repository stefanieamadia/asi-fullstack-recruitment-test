package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

// menyimpan semua konfigurasi aplikasi yang diambil dari environment variables
type Config struct {
	Port          string
	RedisAddr     string
	RedisPass     string
	RedisDB       int
	JWTSecret     []byte
	UserKeyPrefix string
}

type AppServer struct {
	redisClient *redis.Client
	config      *Config
}

type UserData struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// konfigurasi .env
func newConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("gagal memuat file .env: %w", err)
	}

	redisDBStr := os.Getenv("REDIS_DB")
	redisDB, err := strconv.Atoi(redisDBStr)
	if err != nil {
		log.Printf("Peringatan: REDIS_DB tidak valid ('%s'), menggunakan default 0.", redisDBStr)
		redisDB = 0
	}

	return &Config{
		Port:          os.Getenv("PORT"),
		RedisAddr:     os.Getenv("REDIS_ADDR"),
		RedisPass:     os.Getenv("REDIS_PASSWORD"),
		RedisDB:       redisDB,
		JWTSecret:     []byte(os.Getenv("JWT_SECRET")),
		UserKeyPrefix: os.Getenv("USER_KEY_PREFIX"),
	}, nil
}

// membuat dan menguji koneksi baru ke Redis
func newRedisClient(cfg *Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPass,
		DB:       cfg.RedisDB,
	})

	if _, err := rdb.Ping(context.Background()).Result(); err != nil {
		return nil, fmt.Errorf("tidak dapat terhubung ke Redis: %w", err)
	}
	return rdb, nil
}

// membuat hash
func hashPasswordSHA1(password string) string {
	hasher := sha1.New()
	hasher.Write([]byte(password))
	return hex.EncodeToString(hasher.Sum(nil))
}

// handler login
func (s *AppServer) handleLogin(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Request body tidak valid"})
	}

	if req.Username == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Username dan password tidak boleh kosong"})
	}

	ctx := context.Background()
	redisKey := s.config.UserKeyPrefix + req.Username
	val, err := s.redisClient.Get(ctx, redisKey).Result()
	if err != nil {
		if err == redis.Nil {
			log.Printf("Gagal login: username '%s' tidak ditemukan.", req.Username)
		} else {
			log.Printf("Error saat mengakses Redis untuk user '%s': %v", req.Username, err)
		}
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Username atau password salah"})
	}

	var storedUser UserData
	if err := json.Unmarshal([]byte(val), &storedUser); err != nil {
		log.Printf("Error unmarshal JSON untuk user '%s': %v", req.Username, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Terjadi kesalahan internal"})
	}

	if hashPasswordSHA1(req.Password) != storedUser.Password {
		log.Printf("Gagal login: password salah untuk username '%s'.", req.Username)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Username atau password salah"})
	}

	claims := jwt.MapClaims{
		"username":  req.Username,
		"real_name": storedUser.Realname,
		"exp":       time.Now().Add(time.Hour * 72).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString(s.config.JWTSecret)
	if err != nil {
		log.Printf("Error saat membuat JWT untuk user '%s': %v", req.Username, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal memproses login"})
	}

	return c.JSON(fiber.Map{
		"message":   "Login berhasil!",
		"real_name": storedUser.Realname,
		"token":     t,
	})
}

func main() {
	cfg, err := newConfig()
	if err != nil {
		log.Fatal(err)
	}

	//koneksi Redis
	rdb, err := newRedisClient(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Berhasil terhubung ke Redis.")

	server := &AppServer{
		redisClient: rdb,
		config:      cfg,
	}

	app := fiber.New()
	app.Post("/login", server.handleLogin)
	serverAddr := fmt.Sprintf(":%s", cfg.Port)

	log.Printf("Server berjalan di port %s", cfg.Port)
	log.Fatal(app.Listen(serverAddr))
}
