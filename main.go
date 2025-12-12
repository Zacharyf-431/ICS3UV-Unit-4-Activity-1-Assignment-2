/*
	* Author: Zachary Fowler
	* Version: 1.0.0
	* Date: 2025-12-9
	* This file create a pattern of numbers in a triangle
	*/

package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

func main() {
		// create variables 
    var reader = bufio.NewReader(os.Stdin)

    // prompt user for number of rows 
    fmt.Print("How many rows would you like? ")
    input, _ := reader.ReadString('\n')
		// removes unwated parts of the input 
    input = strings.TrimSpace(input)
		// convert input to integer
    rows, _ := strconv.Atoi(input) 

    // PROCESS
    for i := 1; i <= rows; i++ {
        line := "" 
        for j := 1; j <= i; j++ {
            line += fmt.Sprintf("%d ", j)
        }
				// OUTPUT
        fmt.Println(line)
				
    }
		fmt.Println("\nDone.")
}