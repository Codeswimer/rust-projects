package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var errorMessage error = errors.New("Error: Please provide exactly one input file and one output file")
var fileError error = errors.New("Error: cannot read input file ")

func main() {
	inputArgs := os.Args[1:]

	inputFileName, _, err := ParseArgs(inputArgs)
	if err != nil {
		fmt.Println(err)
		return

	}

	inputFileContent, fileErr := ParseInputFileContent(inputFileName)

	if fileErr != nil {
		fmt.Println(fileError)
		return
	}


	inputFileContent = HexHandler(inputFileContent)

	inputFileContent = BinHandler(inputFileContent)

	inputFileContent = OctHandler(inputFileContent)

	fmt.Println(inputFileContent)

}

func HexHandler(inputFileContent string) string {
	inputSlice := strings.Fields(inputFileContent)
	for i := 1; i <  len(inputSlice); i++ {
		if inputSlice[i] == "(hex)" {
			decimalValue, _ := strconv.ParseInt(inputSlice[i-1], 16, 64)

			inputSlice[i-1] = strconv.Itoa(int(decimalValue))

			inputSlice = append(inputSlice[:i], inputSlice[i+1:]...)

		}
	}
	return strings.Join(inputSlice, " ")

}


func OctHandler(input string) string {
	inputSlice := strings.Fields(input)
	for i := 1; i <  len(inputSlice); i++ {
		if inputSlice[i] == "(oct)" {
			decimalValue, _ := strconv.ParseInt(inputSlice[i-1], 8, 64)

			inputSlice[i-1] = strconv.Itoa(int(decimalValue))

			inputSlice = append(inputSlice[:i], inputSlice[i+1:]...)

			input = strings.Join(inputSlice, " ")

		}
	}
	return input
}

func BinHandler(input string) string{

	inputSlice := strings.Fields(input)
	for i := 1; i <  len(inputSlice); i++ {
		if inputSlice[i] == "(bin)" {
			decimalValue, _ := strconv.ParseInt(inputSlice[i-1], 2, 64)

			inputSlice[i-1] = strconv.Itoa(int(decimalValue))

			inputSlice = append(inputSlice[:i], inputSlice[i+1:]...)

			input = strings.Join(inputSlice, " ")

		}
	}
	return input
}
