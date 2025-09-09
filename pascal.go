package main

import (
	"flag"
	"fmt"
	"strconv"
	"strings"
	"os"
)

// Print a helpful message.
func printHelp() {
	fmt.Printf("Usage of %s:\n", os.Args[0])
	fmt.Println("Generates a Pascal's Triangle based on a root number and number of rows.")
	fmt.Println("Usage:")
	flag.PrintDefaults()
}

// Calculate values for Pascal's Triangle.
func calcTri(root int, rows int) [][]int {
	triangle := [][]int{}
	var row []int

	for i := 0; i <= rows - 1; i++ {
		// Create first row.
		if i == 0 {
			row = []int{root}
		// Create second row.
		} else if i == 1 {
			row = []int{root, root}
		// Create all other rows.
		} else {
			row = make([]int, i + 1)

			j := 0
			for j <= i {
				if j == 0 || j == i {
					row[j] = root
				} else {
					row[j] = triangle[i-1][j-1] + triangle[i-1][j]
				}

				j++
			}
		}

		// Append row to whole triangle.
		triangle = append(triangle, row)
	}

	return triangle
}

// Print Pascal's Triangle.
func printTri(values [][]int) {
	// Find length of number with most digits.
	greatestLength := 0
	for _, slice := range values {
		for _, value := range slice {
			length := len(strconv.Itoa(value))
			if length > greatestLength {
				greatestLength = length
			}
		}
	}

	// Determine number of spaces between each number based on most digits value.
	padding := greatestLength + 2

	// Determine number of chars in last row.
	var lastRow strings.Builder

	for i := 0; i <= len(values[len(values)-1])-1; i++ {
		lastRow.WriteString(fmt.Sprintf("%d", values[len(values)-1][i]))

		if i < len(values[len(values)-1])-1 {
			lastRow.WriteString(strings.Repeat(" ", padding))
		}
	}

	lastRowStr := lastRow.String()
	lenLastRow := len(lastRowStr)

	// Print rows.
	for i := 0; i < len(values); i++ {
		var row strings.Builder

		for j := 0; j < len(values[i]); j++ {
			// Add the current number to the row.
			row.WriteString(fmt.Sprintf("%d", values[i][j]))

			// Add padding if it's not the last element in the row.
			if j < len(values[i])-1 {
				row.WriteString(strings.Repeat(" ", padding))
			}
		}

		// Calculate the length of the current row for centering
		rowStr := row.String()
		lenRow := len(rowStr)

		// Print leading spaces for centering the row
		for k := 0; k < (lenLastRow-lenRow)/2; k++ {
			fmt.Print(" ")
		}
		fmt.Println(rowStr)
	}
}

func main() {
	var root int
	var rows int

	// Command line arguments.
	flag.Usage = printHelp
	flag.IntVar(&root, "n", 1, "Set root number")
	flag.IntVar(&rows, "r", 4, "Set number of rows")
	flag.Parse()

	printTri(calcTri(root, rows))
}
