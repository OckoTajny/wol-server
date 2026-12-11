package main

import (
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	// I know i could have just used Getenv but using os seemed more fun
	token := read_part("TOKEN")
	if token == "" {
		bad_error()
		return
	}
	println("token found:", token)
	port := read_part("PORT")
	if port == "" {
		bad_error()
		return
	}
	println("[ INFO ] Starting server now on port:", port)
	port = ":" + port
	mux := http.NewServeMux()
	mux.HandleFunc("GET /wake", handle_wake)
	log.Fatalln(http.ListenAndServe(port, mux))
}

func read_env() string {
	auth_token, err := os.ReadFile(".env")
	if err != nil {
		log.Panicln("Something failed :(")
	}
	return string(auth_token)
}

func bad_error() {
	log.Panicln("This shouldn't have happened")
}

func read_part(word string) string {
	env := read_env()
	if env == "" {
		log.Panicln("env retuned empty")
	}
	for _, line := range strings.Split(env, "\n") {
		if strings.HasPrefix(line, word) {
			token := strings.Split(line, "=")[1]
			if token == "" {
				log.Panicln("Token not found in .env")
			}
			return token
		}
	}
	log.Panicln(".env not found")
	return ""
}

func handle_wake() {
	//Will deifne late
}
