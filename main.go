package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

/*
urlStore: simulate a database
key   -> short code
value -> original long URL
*/
var urlStore = make(map[string]string)

/*
visitCount: store number of visits for each short URL
*/
var visitCount = make(map[string]int)

/*
Request body structure for POST /shorten
*/
type ShortenRequest struct {
	URL string `json:"url"`
}

/*
Response structure for POST /shorten
*/
type ShortenResponse struct {
	ShortURL string `json:"short_url"`
}

/*
generateCode generates a random string for short URL
*/
func generateCode(length int) string {
	const characters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())

	code := make([]byte, length)
	for i := range code {
		code[i] = characters[rand.Intn(len(characters))]
	}
	return string(code)
}

/*
shortenHandler handles POST /shorten
- receive long URL
- generate short code
- store mapping
- return short URL
*/
func shortenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ShortenRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.URL == "" {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	code := generateCode(6)
	urlStore[code] = req.URL
	visitCount[code] = 0

	resp := ShortenResponse{
		ShortURL: fmt.Sprintf("http://localhost:8080/%s", code),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

/*
redirectHandler handles GET /{code}
- find original URL
- increase visit count
- redirect user
*/
func redirectHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[1:] // remove "/" from path

	originalURL, exists := urlStore[code]
	if !exists {
		http.NotFound(w, r)
		return
	}

	visitCount[code]++
	log.Printf("Short URL %s visited %d times", code, visitCount[code])

	http.Redirect(w, r, originalURL, http.StatusFound)
}

func main() {
	http.HandleFunc("/shorten", shortenHandler)
	http.HandleFunc("/", redirectHandler)

	log.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
