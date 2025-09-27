package main

import (
	"bufio"
	"fmt"
	"os"

	utility "github.com/guruorgoru/pokedex/utils"
)

const EXIT = "exit\n"

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		input, _ := reader.ReadString('\n')
		if input == EXIT {
			break
		}
		cleanInput := utility.CleanInput(input)

		fmt.Printf("Your command was: %v\n", cleanInput[0])
	}
}
