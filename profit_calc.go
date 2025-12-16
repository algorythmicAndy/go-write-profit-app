package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)


func main() {
	revenue := input("revenue for the year: ")
	expenses := input("expenses for the year: ")
	taxRate:= input("your tax rate: ")
	outputTaxStatement(revenue, expenses, taxRate)
}

func outputTaxStatement(revenue, expenses, taxRate float64) () {
	profitBeforeTax := ebt(revenue, expenses)
	profitAftertax := calcTaxAmount(taxRate, profitBeforeTax)
	ratio := profitBeforeTax / profitAftertax
	fmtPrintEach([]float64{profitBeforeTax, profitAftertax, ratio})
}

func input(prompt string) float64 {
	var pointer float64
	var err error = nil
	sentence := fmt.Sprintf("Insert %v", prompt)
	fmt.Print(sentence)
	fmt.Scan(&pointer)
	if pointer < 0 {
		err = errors.New("input value cannot be negative")
	}
	if pointer == 0.0 {
		err = errors.New("input value cannot be 0")
	}
	if err != nil {
		fmt.Println("ERROR - INVALID")
		fmt.Println(err.Error())
		fmt.Println("----------------")
		panic(err)
	}
	return pointer
}

func ebt(revenue float64, expenses float64) float64 {
	return revenue - expenses
}

func calcTaxAmount(taxRate float64, pbt float64) float64 {
	return pbt * (1 - taxRate/100)
}

func fmtPrintEach(inputs []float64) {
	var accumulated []string
	 for _, num := range inputs {
		 accumulated = append(accumulated, fmt.Sprintf("%.2f", num))
	}	
	writeToFile(accumulated...)

}

func writeToFile(preformatted ...string){
	stream := strings.Join(preformatted, "\n")
	os.WriteFile("profitCalculations.txt", []byte(stream), 0644)
}