package data

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Define a JWT signing key. For a production environment, this should be stored
// securely, for example, in an environment variable.
var jwtSecretKey = []byte("my-super-secret-key")

// Account represents a user account in the database.
type Account struct {
	ID       int64  `json:"id"`
	Site     string `json:"site"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// Claims is a custom JWT claims struct that embeds the standard claims.
// We add the account ID to the claims to identify the user.
type Claims struct {
	ID int64 `json:"id"`
	jwt.RegisteredClaims
}

// createToken generates a new JWT token for a given account.
func createToken(accountID int64) (string, error) {
	// Set the expiration time for the token to 24 hours from now.
	expirationTime := time.Now().Add(24 * time.Hour)

	// Create the claims, including the account ID and the expiration time.
	claims := &Claims{
		ID: accountID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// Declare the token with the claims and the signing method.
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign the token with the secret key.
	tokenString, err := token.SignedString(jwtSecretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// Login handles user authentication and returns a JWT token on success.
func Login(account Account) (string, error) {
	var password string
	var id int64
	// Query the database for the account's ID and hashed password.
	err := db.QueryRow("SELECT id, password FROM accounts WHERE site = ? AND name = ?", account.Site, account.Username).Scan(&id, &password)
	if err != nil {
		// If the account is not found, return an error.
		return "", err
	}

	// Compare the provided password with the hashed password from the database.
	err = bcrypt.CompareHashAndPassword([]byte(password), []byte(account.Password))
	if err != nil {
		// If the passwords do not match, return an error.
		return "", err
	}

	// If the password is correct, create and return a new JWT token.
	return createToken(id)
}

// Signin handles new user registration and returns a JWT token on success.
func Signin(account Account) (string, error) {
	// Hash the user's password before storing it.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(account.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	// Insert the new account into the database.
	res, err := db.Exec("INSERT INTO accounts (site, name, password) VALUES (?, ?, ?)", account.Site, account.Username, hashedPassword)
	if err != nil {
		// If insertion fails (e.g., duplicate username), return an error.
		return "", err
	}

	// Get the ID of the newly created account.
	id, err := res.LastInsertId()
	if err != nil {
		return "", err
	}

	// Create and return a new JWT token for the newly signed-up user.
	return createToken(id)
}
