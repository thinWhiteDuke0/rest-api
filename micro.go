package main

import "fmt"

func Hello() string {
	return "Hello from microservice"
}

func main() {
	fmt.Println(Hello())
}
