package cmd

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func Memorize() {
	file, err := os.OpenFile(Filename, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		fmt.Printf("Error opening csv file: %v\n", err)
		return
	}

	csvFile := csv.NewReader(file)
	data, err := csvFile.ReadAll()
	if err != nil {
		fmt.Printf("Error reading csv file: %v\n", err)
		return
	}
	file.Close()

	var input string
	scanner := bufio.NewScanner(os.Stdin)

	for {
		index1 := rand.Intn(24) + 97
		index2 := rand.Intn(24) + 97
		for index1 == index2 {
			index1 = rand.Intn(24) + 97
			index2 = rand.Intn(24) + 97
		}

		letterPair := string(index1) + string(index2)
		fmt.Println(letterPair)
		word := strings.Trim(strings.ToLower(data[index1 - 96][index2 - 96]), " ")

		for {
			fmt.Print("> ")
			scanner.Scan()
			input = strings.Trim(strings.ToLower(scanner.Text()), " ")

			if (input == "") {
				continue
			}

			if (input == word) {
				fmt.Println("Right answer!!!")
				break
			}

			if (input == "exit") {
				os.Exit(0)
			}

			if (input == "skip") {
				fmt.Println("The answer was", word)
				break
			}
			
			fmt.Println("Wrong answer")
		}
	}

}

var memorizeCmd = &cobra.Command{
	Use:     "memorize",
	Aliases: []string{"m"},
	Short:   "get a letter pair",
	Run: func(cmd *cobra.Command, args []string) {
		Memorize()
	},
}

func init() {
	rootCmd.AddCommand(memorizeCmd)
}
