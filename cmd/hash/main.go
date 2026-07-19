package main

import (
	"fmt"
	"library-app/utils"
)

func main() {

	hash, _ := utils.HashPassword("admin123")

	fmt.Println(hash)

}
