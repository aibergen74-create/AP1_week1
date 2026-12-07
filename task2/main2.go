package main

import "fmt"

func main() {
	var (
		title  string = "The Go Programming Language"
		author string = "A. Gopher"
		year   int    = 2026
	)
	pages := 352
	price := 7490.50
	available := true

	var borrower string
	var copies int

	const MaxLoanDays = 30

	readingTime := float64(pages) / 40.0
	fullHours := int(readingTime)

	fmt.Println("=== Book card ===")
	fmt.Printf("Title:        %s\n", title)
	fmt.Printf("Author:       %s\n", author)
	fmt.Printf("Year:         %d\n", year)
	fmt.Printf("Pages:        %d\n", pages)
	fmt.Printf("Price:        %.2f KZT\n", price)
	fmt.Printf("Available:    %t\n", available)
	fmt.Printf("Borrower:     %q\n", borrower)
	fmt.Printf("Copies:       %d\n", copies)
	fmt.Printf("Max loan:     %d days\n", MaxLoanDays)
	fmt.Printf("Reading time: %.1f h (%d full hours)\n", readingTime, fullHours)
	fmt.Printf("Types: %T %T %T %T\n", title, pages, price, available)
}
