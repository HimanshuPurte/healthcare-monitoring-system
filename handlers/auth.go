package handlers

import (
	"context"
	"errors"
	"log"
	"os"
	"project/internal/database"
	"project/internal/models"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

// Register handles user registration.
func Register(c *fiber.Ctx) error {
	// Parse JSON body
	req := new(models.AuthRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Cannot parse JSON"})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Email and password are required"})
	}

	// Hash the password for secure storage.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Internal Server Error"})
	}

	// Store the new user in the database.
	var userID int
	query := "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id"
	err = database.DB.QueryRow(context.Background(), query, req.Email, string(hashedPassword)).Scan(&userID)
	if err != nil {
		var pgErr *pgconn.PgError
		// Check for unique_violation error (code 23505)
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"message": "Email already in use"})
		}
		log.Printf("Error inserting user into database: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Could not register user"})
	}

	// --- Auto-login by generating JWT ---
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   req.Email,
		"exp":     time.Now().Add(time.Hour * 72).Unix(), // Token expires in 3 days
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Println("FATAL: JWT_SECRET environment variable not set.")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Internal server configuration error"})
	}

	t, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		log.Printf("Error signing token: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Could not complete registration"})
	}

	return c.Status(fiber.StatusCreated).JSON(models.LoginResponse{
		Message: "Registration successful!",
		Token:   t,
	})
}

// Login handles user authentication.
func Login(c *fiber.Ctx) error {
	req := new(models.AuthRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Cannot parse JSON"})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Email and password are required"})
	}

	// Retrieve the user from the database by email.
	var user models.User
	query := "SELECT id, email, password_hash FROM users WHERE email = $1"
	err := database.DB.QueryRow(context.Background(), query, req.Email).Scan(&user.ID, &user.Email, &user.PasswordHash)
	if err != nil {
		// Check if the user was not found.
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "Invalid credentials"})
		}
		log.Printf("Error finding user: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Database error"})
	}

	// Compare the provided password with the stored hash.
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "Invalid credentials"})
	}

	// --- JWT Generation ---
	// Create the claims for the token.
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(time.Hour * 72).Unix(), // Token expires in 3 days
	}

	// Create a new token with the HS256 signing method.
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Get the secret key from environment variables.
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Println("FATAL: JWT_SECRET environment variable not set.")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Internal server configuration error"})
	}

	// Sign the token with the secret key to generate the encoded token string.
	t, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		log.Printf("Error signing token: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Could not log in"})
	}

	return c.Status(fiber.StatusOK).JSON(models.LoginResponse{
		Message: "Login successful!",
		Token:   t,
	})
}
