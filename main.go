package main

import (
	"fmt"
	"os"

	"github.com/sprout-foundry/sprout-example"
)

func main() {
	name := "world"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println(example.Greet(name))
}
