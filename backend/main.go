package main

import (
	"fmt"
	"net/http"
	"time"

	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Глобальная переменная для секрета
var jwtSecret []byte

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Name     string `json:"name"`
	Email    string `json:"email" gorm:"unique"`
	Password string `json:"password"`
	Role     string `json:"role"`
	Position string `json:"position"` // ← НОВАЯ ДОЛЖНОСТЬ
}

func main() {
	// === JWT SECRET ===
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) == 0 {
		jwtSecret = []byte("my-super-secret-key-2025")
		fmt.Println("JWT_SECRET не задан — используем запасной")
	}

	// === База ===
	//dsn := "host=localhost user=postgres password=1816577 dbname=staffpanel port=5432 sslmode=disable"
	dsn := "host=localhost user=postgres password=1816577 dbname=staffpanel port=5432 sslmode=disable client_encoding=UTF8"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Не удалось подключиться к базе данных")
	}
	fmt.Println("Подключение к базе успешно!")

	db.AutoMigrate(&User{})

	// === Gin ===
	r := gin.Default()

	// === CORS ===
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// === РЕГИСТРАЦИЯ ===
	r.POST("/api/register", func(c *gin.Context) {
		var input struct {
			Name     string `json:"name" binding:"required"`
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=6"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var exists User
		if db.Where("email = ?", input.Email).First(&exists).Error == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Email уже используется"})
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка шифрования"})
			return
		}

		user := User{
			Name:     input.Name,
			Email:    input.Email,
			Password: string(hash),
			Role:     "it",
		}
		db.Create(&user)
		c.JSON(http.StatusOK, gin.H{"message": "Регистрация успешна!"})
	})

	// === ЛОГИН ===
	r.POST("/api/login", func(c *gin.Context) {
		var input struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные"})
			return
		}

		var user User
		if err := db.Where("email = ?", input.Email).First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверный email или пароль"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверный email или пароль"})
			return
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": user.ID,
			"role":    user.Role,
			"exp":     time.Now().Add(time.Hour * 24).Unix(),
		})

		tokenString, err := token.SignedString(jwtSecret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка создания токена"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Вход успешен!",
			"token":   tokenString,
			"user": gin.H{
				"id":    user.ID,
				"name":  user.Name,
				"email": user.Email,
				"role":  user.Role,
			},
		})
	})

	// === MIDDLEWARE ===
	authMiddleware := func(c *gin.Context) {
		tokenStr := c.GetHeader("Authorization")
		if tokenStr == "" || !strings.HasPrefix(tokenStr, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Токен требуется"})
			c.Abort()
			return
		}
		tokenStr = tokenStr[7:]

		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверный токен"})
			c.Abort()
			return
		}

		claims := token.Claims.(jwt.MapClaims)
		c.Set("user_id", uint(claims["user_id"].(float64)))
		c.Set("role", claims["role"].(string))
		c.Next()
	}

	// === ЗАЩИЩЁННЫЕ РОУТЫ ===
	protected := r.Group("/api")
	protected.Use(authMiddleware)

	protected.GET("/me", func(c *gin.Context) {
		userID := c.GetUint("user_id")
		var user User
		db.First(&user, userID)
		c.JSON(http.StatusOK, gin.H{
			"message": "Привет, " + user.Name + "!",
			"user": gin.H{
				"id":    user.ID,
				"name":  user.Name,
				"email": user.Email,
				"role":  user.Role,
			},
		})
	})
	// === СПИСОК ВСЕХ СОТРУДНИКОВ (только админ) ===
	protected.GET("/users", func(c *gin.Context) {
		if c.GetString("role") != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Только для администратора"})
			return
		}

		var users []User
		db.Find(&users)

		type SafeUser struct {
			ID       uint   `json:"id"`
			Name     string `json:"name"`
			Email    string `json:"email"`
			Role     string `json:"role"`
			Position string `json:"position"`
		}

		var safeUsers []SafeUser
		for _, u := range users {
			safeUsers = append(safeUsers, SafeUser{
				ID:       u.ID,
				Name:     u.Name,
				Email:    u.Email,
				Role:     u.Role,
				Position: u.Position,
			})
		}

		c.JSON(http.StatusOK, safeUsers)
	})
	// === МАССОВАЯ РЕГИСТРАЦИЯ (только админ) ===
	protected.POST("/bulk-register", func(c *gin.Context) {
		if c.GetString("role") != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Только для администратора"})
			return
		}

		type BulkUser struct {
			Name     string `json:"name"`
			Email    string `json:"email"`
			Password string `json:"password"`
			Role     string `json:"role"`
			Position string `json:"position"`
		}

		var users []BulkUser
		if err := c.ShouldBindJSON(&users); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		created := 0
		for _, u := range users {
			// Проверяем, существует ли email
			var exists User
			if db.Where("email = ?", u.Email).First(&exists).Error == nil {
				continue // Пропускаем существующих
			}

			// Хэшируем пароль
			hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
			if err != nil {
				continue
			}

			user := User{
				Name:     u.Name,
				Email:    u.Email,
				Password: string(hash),
				Role:     u.Role,
				Position: u.Position,
			}
			if db.Create(&user).Error == nil {
				created++
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Массовый импорт завершён!",
			"created": created,
			"total":   len(users),
		})
	})

	// === ЗАПУСК ===
	fmt.Println("Сервер запущен на http://localhost:8080")
	r.Run(":8080")
}
