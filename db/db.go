package db

import (
	"context"
	"crypto/tls"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"github.com/nipunapamuditha/contextalarm/logging"
)

type Database_config struct {
	PublicHost string
	Port       string
	DBUser     string
	DBPassword string
	DBName     string
}

type Redis_config struct {
	Host     string
	Port     string
	Password string
}

var RedisClient *redis.Client

// =======================================================
//
//	SAFE INITIALIZER
//
// =======================================================
func Initialize_database() *sql.DB {
	fmt.Println(">>> ----------------------------")
	fmt.Println(">>> STARTING AZURE DATABASE INIT...")
	fmt.Println(">>> ----------------------------")

	// Load .env file
	// Force-load .env from project root no matter where Go runs from
	projectEnv := "/home/talean/api/.env"

	if err := godotenv.Load(projectEnv); err != nil {
		fmt.Println(">>> FAILED TO LOAD .env from", projectEnv)
	} else {
		fmt.Println(">>> LOADED .env from", projectEnv)
	}

	fmt.Println(">>> DEBUG ENV DB_HOST =", os.Getenv("DB_HOST"))

	main_Database_config := Database_config{
		PublicHost: os.Getenv("DB_HOST"),
		Port:       os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
	}

	fmt.Println(">>> DB CONFIG:")
	fmt.Printf("    Host: %s\n", main_Database_config.PublicHost)
	fmt.Printf("    Port: %s\n", main_Database_config.Port)
	fmt.Printf("    User: %s\n", main_Database_config.DBUser)
	fmt.Printf("    Name: %s\n", main_Database_config.DBName)

	// Azure MySQL TLS requirement
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&tls=preferred&allowNativePasswords=true",
		main_Database_config.DBUser,
		main_Database_config.DBPassword,
		main_Database_config.PublicHost,
		main_Database_config.Port,
		main_Database_config.DBName,
	)

	fmt.Println(">>> OPENING MYSQL DRIVER (AZURE)...")

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println("❌ MYSQL DRIVER FAILED:", err)
		logging.LogError("db", "driver_init", err, nil)
		return nil
	}

	fmt.Println(">>> PINGING AZURE MYSQL...")
	if err := db.Ping(); err != nil {
		fmt.Println("❌ MYSQL CONNECTION FAILED:", err)
		fmt.Println("    FIX: Check user, password, firewall, TLS.")
		logging.LogError("db", "ping_failed", err, nil)
		return nil
	}

	fmt.Println("✅ MYSQL CONNECTED SUCCESSFULLY TO AZURE!")

	// -------- Redis (TLS required on Azure) ----------
	redis_config := Redis_config{
		Host:     os.Getenv("REDIS_HOST"),
		Port:     os.Getenv("REDIS_PORT"),
		Password: os.Getenv("REDIS_PASSWORD"),
	}

	RedisClient = redis.NewClient(&redis.Options{
		Addr:      fmt.Sprintf("%s:%s", redis_config.Host, redis_config.Port),
		Password:  redis_config.Password,
		DB:        0,
		TLSConfig: &tls.Config{}, // Required for Azure Redis
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = RedisClient.Ping(ctx).Result()
	if err != nil {
		fmt.Println("⚠️ REDIS FAILED:", err)
	} else {
		fmt.Println("✅ REDIS CONNECTED (AZURE)")
	}

	fmt.Println(">>> DATABASE INIT COMPLETE")
	return db
}
