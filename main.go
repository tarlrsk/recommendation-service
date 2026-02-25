package main

import (
	"flag"
	"log"

	"github.com/joho/godotenv"
	"github.com/tarlrsk/rec-service/httpserv"
	"github.com/tarlrsk/rec-service/infrastructure"
	"github.com/tarlrsk/rec-service/internal/seeder"
)

func main() {
	runSeeder := flag.Bool("seed", false, "set to true to run the database seeder")
	flag.Parse()

	godotenv.Load()

	err := infrastructure.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer infrastructure.DB.Close()

	err = infrastructure.InitRedis()
	if err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer infrastructure.RDB.Close()

	if *runSeeder {
		log.Println("Starting deterministic seeding...")
		if err := seeder.Run(infrastructure.DB, infrastructure.RDB); err != nil {
			log.Fatalf("Seeding failed: %v", err)
		}
		log.Println("Seeding completed successfully!")
		return
	}

	httpserv.Run()
}
