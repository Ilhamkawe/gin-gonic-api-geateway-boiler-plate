package main

import (
	"crowdfunding-gateway/internal/config"
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/infrastructure/database"
	"log"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Connect to database
	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Run migrations first
	if err := db.Migrate(); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	log.Println("Seeding database with sample data...")

	// Create sample users
	users := []entities.User{
		{
			Email:    "admin@example.com",
			Name:     "Admin User",
			Role:     entities.UserRoleAdmin,
			IsActive: true,
		},
		{
			Email:    "john@example.com",
			Name:     "John Doe",
			Role:     entities.UserRoleUser,
			IsActive: true,
		},
		{
			Email:    "jane@example.com",
			Name:     "Jane Smith",
			Role:     entities.UserRoleUser,
			IsActive: true,
		},
	}

	for _, user := range users {
		if err := db.GetDB().FirstOrCreate(&user, entities.User{Email: user.Email}).Error; err != nil {
			log.Printf("Failed to create user %s: %v", user.Email, err)
		} else {
			log.Printf("Created user: %s", user.Email)
		}
	}

	// Create sample projects
	projects := []entities.Project{
		{
			Title:        "Open Source Library",
			Description:  "A revolutionary open source library for developers",
			GoalAmount:   10000.00,
			RaisedAmount: 2500.00,
			Status:       entities.ProjectStatusActive,
			UserID:       2, // John Doe
		},
		{
			Title:        "Mobile App Development",
			Description:  "Building the next generation mobile application",
			GoalAmount:   25000.00,
			RaisedAmount: 15000.00,
			Status:       entities.ProjectStatusActive,
			UserID:       3, // Jane Smith
		},
		{
			Title:        "Community Garden",
			Description:  "Creating a sustainable community garden project",
			GoalAmount:   5000.00,
			RaisedAmount: 5000.00,
			Status:       entities.ProjectStatusCompleted,
			UserID:       2, // John Doe
		},
	}

	for _, project := range projects {
		if err := db.GetDB().FirstOrCreate(&project, entities.Project{Title: project.Title}).Error; err != nil {
			log.Printf("Failed to create project %s: %v", project.Title, err)
		} else {
			log.Printf("Created project: %s", project.Title)
		}
	}

	log.Println("Database seeding completed successfully!")
}
