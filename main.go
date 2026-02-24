package main

import (
	"log"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID        uint      `gorm:"primarykey"`
	Email     string    `gorm:"uniqueIndex;size:255"`
	Phone     string    `gorm:"size:20"`
	Password  string    `gorm:"size:255"`
	CreatedAt time.Time
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type AuthResponse struct {
	Success bool              `json:"success"`
	Message string            `json:"message,omitempty"`
	Errors  []ValidationError `json:"errors,omitempty"`
	Redirect string           `json:"redirect,omitempty"`
}

var db *gorm.DB

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("thunder_auth.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	db.AutoMigrate(&User{})
	seedDemoUser()

	engine := html.New("./templates", ".html")
	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/login")
	})

	app.Get("/login", func(c *fiber.Ctx) error {
		return c.Render("login", fiber.Map{})
	})

	app.Get("/register", func(c *fiber.Ctx) error {
		return c.Render("register", fiber.Map{})
	})

	app.Post("/api/login", handleLogin)
	app.Post("/api/register", handleRegister)
	app.Post("/api/validate", handleValidation)
	app.Get("/dashboard", handleDashboard)
	app.Post("/logout", handleLogout)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("⚡ Thunder Auth running on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func seedDemoUser() {
	var count int64
	db.Model(&User{}).Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("demo123456"), bcrypt.DefaultCost)
		demoUser := User{
			Email:    "demo@thunder.io",
			Phone:    "+1 (555) 867-5309",
			Password: string(hashedPassword),
		}
		db.Create(&demoUser)
		log.Println("⚡ Demo user created: demo@thunder.io / demo123456")
	}
}

func handleLogin(c *fiber.Ctx) error {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Invalid request format"})
	}

	var errors []ValidationError

	email := strings.TrimSpace(strings.ToLower(req.Email))
	if email == "" {
		errors = append(errors, ValidationError{Field: "email", Message: "Email is required"})
	} else if !isValidEmail(email) {
		errors = append(errors, ValidationError{Field: "email", Message: "Invalid email format"})
	}

	if req.Password == "" {
		errors = append(errors, ValidationError{Field: "password", Message: "Password is required"})
	}

	if len(errors) > 0 {
		return c.JSON(AuthResponse{Success: false, Errors: errors})
	}

	var user User
	result := db.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Errors:  []ValidationError{{Field: "email", Message: "No account found with this email"}},
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Errors:  []ValidationError{{Field: "password", Message: "Incorrect password"}},
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "thunder_session",
		Value:    user.Email,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
	})

	return c.JSON(AuthResponse{Success: true, Message: "Welcome back!", Redirect: "/dashboard"})
}

func handleRegister(c *fiber.Ctx) error {
	type RegisterRequest struct {
		Email           string `json:"email"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirmPassword"`
	}

	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Invalid request format"})
	}

	var errors []ValidationError

	email := strings.TrimSpace(strings.ToLower(req.Email))
	if email == "" {
		errors = append(errors, ValidationError{Field: "email", Message: "Email is required"})
	} else if !isValidEmail(email) {
		errors = append(errors, ValidationError{Field: "email", Message: "Please enter a valid email address"})
	} else {
		var existing User
		if db.Where("email = ?", email).First(&existing).Error == nil {
			errors = append(errors, ValidationError{Field: "email", Message: "This email is already registered"})
		}
	}

	passwordErrors := validatePassword(req.Password)
	if len(passwordErrors) > 0 {
		errors = append(errors, ValidationError{Field: "password", Message: passwordErrors[0]})
	}

	if req.ConfirmPassword == "" {
		errors = append(errors, ValidationError{Field: "confirmPassword", Message: "Please confirm your password"})
	} else if req.Password != req.ConfirmPassword {
		errors = append(errors, ValidationError{Field: "confirmPassword", Message: "Passwords do not match"})
	}

	if len(errors) > 0 {
		return c.JSON(AuthResponse{Success: false, Errors: errors})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Server error occurred"})
	}

	user := User{
		Email:    email,
		Password: string(hashedPassword),
	}

	if result := db.Create(&user); result.Error != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Could not create account"})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "thunder_session",
		Value:    user.Email,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
	})

	return c.JSON(AuthResponse{Success: true, Message: "Account created!", Redirect: "/dashboard"})
}

func handleValidation(c *fiber.Ctx) error {
	type ValidateRequest struct {
		Field string `json:"field"`
		Value string `json:"value"`
	}

	var req ValidateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(fiber.Map{"valid": false, "message": "Invalid request"})
	}

	switch req.Field {
	case "email":
		email := strings.TrimSpace(strings.ToLower(req.Value))
		if email == "" {
			return c.JSON(fiber.Map{"valid": false, "message": "Email is required"})
		}
		if !isValidEmail(email) {
			return c.JSON(fiber.Map{"valid": false, "message": "Invalid email format"})
		}
		var existing User
		if db.Where("email = ?", email).First(&existing).Error == nil {
			return c.JSON(fiber.Map{"valid": false, "message": "Email already registered"})
		}
		return c.JSON(fiber.Map{"valid": true, "message": "Email available"})

	case "password":
		errors := validatePassword(req.Value)
		if len(errors) > 0 {
			return c.JSON(fiber.Map{"valid": false, "message": errors[0], "strength": getPasswordStrength(req.Value)})
		}
		return c.JSON(fiber.Map{"valid": true, "message": "Strong password", "strength": getPasswordStrength(req.Value)})

	default:
		return c.JSON(fiber.Map{"valid": true})
	}
}

func handleDashboard(c *fiber.Ctx) error {
	session := c.Cookies("thunder_session")
	if session == "" {
		return c.Redirect("/login")
	}

	var user User
	if db.Where("email = ?", session).First(&user).Error != nil {
		return c.Redirect("/login")
	}

	return c.Render("dashboard", fiber.Map{
		"Email": user.Email,
		"Phone": user.Phone,
	})
}

func handleLogout(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "thunder_session",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HTTPOnly: true,
	})
	return c.Redirect("/login")
}

func isValidEmail(email string) bool {
	if len(email) < 5 || len(email) > 254 {
		return false
	}
	atIndex := strings.LastIndex(email, "@")
	if atIndex < 1 || atIndex > len(email)-4 {
		return false
	}
	domain := email[atIndex+1:]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return false
	}
	return true
}

func validatePassword(password string) []string {
	var errors []string
	if len(password) < 8 {
		errors = append(errors, "Password must be at least 8 characters")
		return errors
	}
	
	var hasUpper, hasLower, hasDigit bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		}
	}
	
	if !hasUpper {
		errors = append(errors, "Include at least one uppercase letter")
	}
	if !hasLower {
		errors = append(errors, "Include at least one lowercase letter")
	}
	if !hasDigit {
		errors = append(errors, "Include at least one number")
	}
	return errors
}

func getPasswordStrength(password string) int {
	strength := 0
	if len(password) >= 8 { strength++ }
	if len(password) >= 12 { strength++ }
	
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}
	
	if hasUpper { strength++ }
	if hasLower { strength++ }
	if hasDigit { strength++ }
	if hasSpecial { strength++ }
	
	if strength > 5 { strength = 5 }
	return strength
}
