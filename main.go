package main

import (
	"crypto/rand"
	"encoding/base64"
	"log"
	"math/big"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

// store holds the in-memory mapping of short codes to original URLs.
// It uses a RWMutex to make the map safe for concurrent access.
var (
	urlStore   = make(map[string]string)
	storeMutex sync.RWMutex
)

// requestPayload represents the expected JSON body for the /create endpoint.
type requestPayload struct {
	URL string `json:"url" binding:"required"`
}

// responsePayload represents the JSON response returned after creating a short URL.
type responsePayload struct {
	ShortURL string `json:"short_url"`
}

const (
	shortCodeLength = 6
	listenAddr      = ":8080"
	baseURL         = "http://localhost:8080"
	alphabet        = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
)

// generateShortCode creates a random 6-character alphanumeric string.
// It retries if by chance the generated code already exists (extremely unlikely initially).
func generateShortCode() string {
	for {
		code := randomString(shortCodeLength)
		storeMutex.RLock()
		_, exists := urlStore[code]
		storeMutex.RUnlock()
		if !exists {
			return code
		}
	}
}

// randomString returns a cryptographically strong pseudo-random string of the given length
// using the defined alphabet.
func randomString(n int) string {
	var sb strings.Builder
	sb.Grow(n)
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil { // fallback in the very unlikely case of failure
			b := make([]byte, n)
			if _, err2 := rand.Read(b); err2 == nil {
				return base64.RawURLEncoding.EncodeToString(b)[:n]
			}
			log.Fatalf("unable to generate random data: %v", err)
		}
		sb.WriteByte(alphabet[idx.Int64()])
	}
	return sb.String()
}

// createShortURLHandler handles POST /create.

func createShortURLHandler(c *gin.Context) {
	var payload requestPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		// Use a raw string to avoid confusing escape sequences in the example JSON.
		c.JSON(http.StatusBadRequest, gin.H{"error": `invalid request body; expected JSON {"url": "..."}`})
		return
	}

	// Basic validation that it's non-empty and has a scheme; add more validation as desired.
	if !strings.HasPrefix(payload.URL, "http://") && !strings.HasPrefix(payload.URL, "https://") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url must start with http:// or https://"})
		return
	}

	code := generateShortCode()
	storeMutex.Lock()
	urlStore[code] = payload.URL
	storeMutex.Unlock()

	c.JSON(http.StatusOK, responsePayload{ShortURL: baseURL + "/u/" + code})
}

// redirectHandler handles GET /u/:short_code.
// It looks up the original URL and issues a 302 redirect if found; otherwise 404 JSON.
func redirectHandler(c *gin.Context) {
	code := c.Param("short_code")
	storeMutex.RLock()
	original, exists := urlStore[code]
	storeMutex.RUnlock()
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "short code not found"})
		return
	}
	c.Redirect(http.StatusFound, original)
}

func indexHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "index.tmpl", gin.H{})
}

func main() {
	r := gin.Default()

	// Load HTML templates for the simple frontend.
	r.LoadHTMLGlob("templates/*")

	// Root page with a form to create short URLs.
	r.GET("/", indexHandler)

	// Route for creating a short URL.
	r.POST("/create", createShortURLHandler)

	// Route for handling redirects.
	r.GET("/u/:short_code", redirectHandler)

	log.Printf("Starting server on %s", listenAddr)
	if err := r.Run(listenAddr); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
