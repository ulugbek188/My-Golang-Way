// about for loop

package main

import (
	"fmt"
	"strconv"
	"time"
)

func main() {
	// Method 1, simple for loop:
	for i := 1; i < 8; i++ {
		fmt.Println(i)
	}

	// Method 2, infinite loop
	for {
		fmt.Println("Alhamdulillah " + strconv.Itoa(time.Now().Second()))
		time.Sleep(1 * time.Second)
		if time.Now().Second() == 59 {
			break //break - stops the for loop and exits the program
		}
	}

	// Method 3, while loop:
	j := 1
	for j < 10 {
		fmt.Println(j)
		j++
	}

	// Method 4, Traversing collections using for range

	// Iterating through array elements using for range:
	mymap := map[int]string{
		1: "c#",
		2: "typescript",
		3: "go",
	}
	for key, value := range mymap {
		fmt.Println("key:", key, "value:", value)
	}
}
