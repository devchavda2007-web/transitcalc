package main

import (
	"fmt"
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader :=bufio.NewReader(os.Stdin)
	for {
		fmt.Println("==========TransitBus===========")
		fmt.Println("1 for Admin")
		fmt.Println("2 for the Driver")
		fmt.Println("3 for the Condutor")
		fmt.Println("4 for the users")
		fmt.Println("0 for the exit")

		fmt.Println("Enter Your Choice")
		
		input,err:=reader.ReadString('\n')

		if err!=nil{
			fmt.Println("Error reading input. Please try again.")
			return
		}

		input = strings.TrimSpace(input)

		u,err :=strconv.Atoi(input)
		if err != nil {
    		fmt.Println("Invalid input! Please enter a number.")
    		continue
		}

		switch u {
		case 1:
			//select Admin
		case 2:
			//select Driver
		case 3:
			//select condutor
		case 4:
			//selece user
		case 0:
			fmt.Println("Thank for using our app ☺️☺️☺️ ")
			return

		default:
			fmt.Println("Invalid choice! Please try again.")

		}

	}
}
