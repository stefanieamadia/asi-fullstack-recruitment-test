package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

// struktur data pengguna.
type User struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func main() {
	//konfigurasi
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error memuat file .env: %v", err)
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	redisPass := os.Getenv("REDIS_PASSWORD")
	redisDBStr := os.Getenv("REDIS_DB")
	userKeyPrefix := os.Getenv("USER_KEY_PREFIX")
	redisDB, _ := strconv.Atoi(redisDBStr)

	//input pengguna
	username := flag.String("user", "", "Username")
	password := flag.String("pass", "", "Password")
	realname := flag.String("nama", "", "Nama lengkap")
	email := flag.String("email", "", "Alamat email")
	flag.Parse()

	if *username == "" || *password == "" {
		fmt.Println("Error: user dan password wajib diisi.")
		os.Exit(1)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPass,
		DB:       redisDB,
	})

	ctx := context.Background()
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		log.Fatalf("Tidak dapat terhubung ke Redis: %v", err)
	}

	//simpan data pengguna
	hasher := sha1.New()
	hasher.Write([]byte(*password))
	passwordHash := hex.EncodeToString(hasher.Sum(nil))

	//-user="aberto" -pass="password123" -nama="Aberto Doni S" -email="xxx@gmail.com
	user := User{
		Realname: *realname,
		Email:    *email,
		Password: passwordHash,
	}

	userJSON, err := json.Marshal(user)
	if err != nil {
		log.Fatalf("Gagal encode JSON: %v", err)
	}

	redisKey := userKeyPrefix + *username
	err = rdb.Set(ctx, redisKey, userJSON, 0).Err()
	if err != nil {
		log.Fatalf("Gagal menyimpan data ke Redis: %v", err)
	}

	fmt.Printf("Data '%s' berhasil dimasukkan ke Redis dengan key '%s'\n", *username, redisKey)
}
