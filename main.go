package main

import (
	"fmt"
	"incidenttracker/internal/database"
	"incidenttracker/internal/handler"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Помилка підключення до PostgreSQL: %v", err)
	}

	fmt.Println("[GORM] Connected to PostgreSQL successfully")
	fmt.Println("[GORM] Auto-migration completed: 'users', 'incidents' tables are up to date")

	incidentHandler := handler.NewIncidentHandler(db)
	authHandler := handler.NewAuthHandler(db, "super-secret-jwt-key")

	r := gin.Default()

	v1 := r.Group("/api/v1")
	{
		incidents := v1.Group("/incidents")
		{
			incidents.POST("", incidentHandler.CreateIncident)
			incidents.GET("", incidentHandler.ListIncidents)
			incidents.GET("/:id", incidentHandler.GetIncident)
			incidents.PATCH("/:id/status", incidentHandler.UpdateStatus)
			incidents.DELETE("/:id", incidentHandler.DeleteIncident)
		}

		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}
	}

	fmt.Println("[СЕРВЕР] Сервіс успішно запущено на http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Помилка запуску сервера: %v", err)
	}
}
