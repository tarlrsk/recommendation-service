package main

import (
	"flag"
	"log"

	"github.com/joho/godotenv"
	"github.com/tarlrsk/rec-service/infrastructure"
	"github.com/tarlrsk/rec-service/internal/seeder"
)

func main() {
	runSeeder := flag.Bool("seed", false, "set to true to run the database seeder")
	flag.Parse()

	godotenv.Load()

	dbPool, err := infrastructure.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbPool.Close()

	redisClient, err := infrastructure.InitRedis()
	if err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer redisClient.Close()

	if *runSeeder {
		log.Println("Starting deterministic seeding...")
		if err := seeder.Run(dbPool); err != nil {
			log.Fatalf("Seeding failed: %v", err)
		}
		log.Println("Seeding completed successfully!")
		return
	}

}
