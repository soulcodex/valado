package main

import (
	"fmt"

	"github.com/soulcodex/valado/internal/service"
)

func main() {
	var greeter service.Greeter = service.English{}
	fmt.Println(greeter.Greet())
}
