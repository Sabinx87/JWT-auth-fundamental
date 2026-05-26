package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var SECRET_KEY = []byte("my_secret_key")

func createToken(username string, role string) (string, error) {

	//payload

	payload := jwt.MapClaims{
		"username": username,
		"role":     role,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, payload) // token created from header and payload

	tokenstring, err := token.SignedString(SECRET_KEY)

	if err != nil {
		return "", err
	}

	return tokenstring, nil
}

//verify token

func verifyToken(tokenstring string) {

	token, err := jwt.Parse(tokenstring, func(token *jwt.Token) (interface{}, error) {
		return SECRET_KEY, nil
	})

	if err != nil {
		fmt.Print("invalid token", err)
		return
	}
	if !token.Valid {
		fmt.Print("token not valid")
		return
	}

	claims := token.Claims.(jwt.MapClaims)
	fmt.Println("access  granted")
	fmt.Println("username", claims["username"])
	fmt.Println("role", claims["role"])

}

func main() {
	tokenstring, err := createToken("Sabin", "user")
	if err != nil {
		panic(err)
	}

	fmt.Println("token", tokenstring)
	fmt.Println("")

	fmt.Println("token verifying")
	verifyToken(tokenstring)
	fmt.Println("token verified")

	tamperedtoken := tokenstring + "hacker"
	verifyToken(tamperedtoken)

}
