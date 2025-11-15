/**
 * @author Bianca Boo
 * @version 1.0.0
 * @date 2025-11-14
 * @fileoverview This program will convert cents to dollars
 */

package main

import (
	"fmt"
)

func main() {
	// Input cents
	cents := 324 

	// Calculate dollars
	dollars := cents / 100
	remainingCents := cents % 100

	// Display result
	fmt.Printf("That is %d dollars and %d cents\n", dollars, remainingCents)
}