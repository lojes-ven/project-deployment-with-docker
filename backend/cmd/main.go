package main

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type TodoItem struct {
	ID        string `json:"id" gorm:"primaryKey"`
	Name      string `json:"name"`
	Completed bool   `json:"completed"`
}

var db *gorm.DB

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=password dbname=todos port=5432 sslmode=disable"
	}
	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	db.AutoMigrate(&TodoItem{})

	r := gin.Default()
	r.Use(CORS())

	r.GET("/items", getItems)
	r.POST("/items", addItem)
	r.PUT("/items/:id", updateItem)
	r.DELETE("/items/:id", deleteItem)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func getItems(c *gin.Context) {
	var items []TodoItem
	db.Find(&items)
	c.JSON(200, items)
}

func addItem(c *gin.Context) {
	var input struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	item := TodoItem{
		ID:        uuid.New().String(),
		Name:      input.Name,
		Completed: false,
	}
	db.Create(&item)
	c.JSON(200, item)
}

func updateItem(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		Name      string `json:"name"`
		Completed bool   `json:"completed"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	var item TodoItem
	if err := db.First(&item, "id = ?", id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Item not found"})
		return
	}
	item.Name = input.Name
	item.Completed = input.Completed
	db.Save(&item)
	c.JSON(200, item)
}

func deleteItem(c *gin.Context) {
	id := c.Param("id")
	db.Delete(&TodoItem{}, "id = ?", id)
	c.JSON(200, gin.H{"message": "Item deleted"})
}
