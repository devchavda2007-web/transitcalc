package main

import(
	"fmt"
)


func main() {
	var c,d float64
	var op string
	fmt.Print("enter the first no")
	fmt.Scan(&c)
	fmt.Print("enter the second no")
	fmt.Scan(&d)

	fmt.Print("enter the sign")
	fmt.Scan(&op)
	result,err := calculate(c,d,op)
	if err != nil {
		fmt.Println("Erorr " ,err)
		return
	}


	fmt.Println(result)
}