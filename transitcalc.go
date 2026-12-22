package main

import(
	"fmt"
	"errors"
)

func calculate(a,b float64, op string)(float64, error){
	switch op {
	case "+":
		return a+b,nil
	case "-":
		return a-b,nil
	case"*":
		return a*b,nil
	case "/":
		if b==0 {
			return 0, errors.New("cannot divide by zero")
		}
		return a/b,nil
	}	
	return 0, fmt.Errorf("unknown operator %q", op)
	
}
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