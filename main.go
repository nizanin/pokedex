package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			inputPrompt := scanner.Text()
			cleanPrompt := cleanInput(inputPrompt)
			if len(cleanPrompt) > 0 {
				if value, ok := commands[cleanPrompt[0]]; ok {
					err := value.callback(cfg, cleanPrompt[1:])
					if err != nil {
						fmt.Print(err)
					}
				} else {
					fmt.Println("Unknown command.")
				}
			} else {
				fmt.Println("No command entered.")
			}
		} else {
			break
		}
	}
}
