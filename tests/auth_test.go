package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/aidilfitra08/go-chat-back-end/models"
	"github.com/aidilfitra08/go-chat-back-end/routes"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() {
    db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
    if err != nil {
        panic("failed to connect to test database")
    }
    _ = db.AutoMigrate(&models.User{})
    models.DB = db
}

func TestAuthRoutes(t *testing.T) {
    // Set up in-memory SQLite DB
    setupTestDB()

    // Set JWT secret for testing
    os.Setenv("JWT_SECRET_KEY", "test_secret")

    // Set Gin to test mode
    gin.SetMode(gin.TestMode)
    r := gin.Default()
    api := r.Group("/api")
		v1 := api.Group("/v1")
		routes.AuthRoutes(v1)

    // Test registration
    t.Run("Register", func(t *testing.T) {
        body := map[string]string{
            "username": "testuser",
            "password": "testpass",
        }
        jsonBody, _ := json.Marshal(body)
        w := httptest.NewRecorder()
        req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(jsonBody))
        req.Header.Set("Content-Type", "application/json")
        r.ServeHTTP(w, req)

        assert.Equal(t, http.StatusOK, w.Code)
    })

    // Test login
    t.Run("Login", func(t *testing.T) {
        body := map[string]string{
            "username": "testuser",
            "password": "testpass",
        }
        jsonBody, _ := json.Marshal(body)
        w := httptest.NewRecorder()
        req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
        req.Header.Set("Content-Type", "application/json")
        r.ServeHTTP(w, req)

        assert.Equal(t, http.StatusOK, w.Code)
    })

		// Test failed login (wrong password)
    t.Run("Login_Failed_WrongPassword", func(t *testing.T) {
        body := map[string]string{
            "username": "testuser",
            "password": "wrongpass",
        }
        jsonBody, _ := json.Marshal(body)
        w := httptest.NewRecorder()
        req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
        req.Header.Set("Content-Type", "application/json")
        r.ServeHTTP(w, req)

        assert.Equal(t, http.StatusUnauthorized, w.Code)
    })

    // Test failed login (non-existent user)
    t.Run("Login_Failed_NoUser", func(t *testing.T) {
        body := map[string]string{
            "username": "nouser",
            "password": "any",
        }
        jsonBody, _ := json.Marshal(body)
        w := httptest.NewRecorder()
        req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
        req.Header.Set("Content-Type", "application/json")
        r.ServeHTTP(w, req)

        assert.Equal(t, http.StatusUnauthorized, w.Code)
    })
}