// asosiy turlar 9 (basic types)

package main

import "fmt"

func types() {
	// integer
	var X uint8 = 225
	fmt.Println(X+1, X)
	var Y int16 = 32765
	fmt.Println(Y - 2)

	// float
	a := 20.45
	b := 34.89
	c := b - a
	fmt.Printf("Result: %f", c)
	fmt.Printf("\n types of c : %T", c)

	// complex
	var d complex128 = complex(6, 2)
	var e complex64 = complex(9, 2)
	fmt.Println(d)
	fmt.Println(e)
	fmt.Printf("types of d %T and types of e %T", d, e)

	// boolen
	str1 := "ZokirovUlug'bek"
	str2 := "zokirovUlug'bek"
	str3 := "zokirovulug'bek"
	result1 := str1 == str2
	result2 := str1 == str3
	fmt.Println(result1)
	fmt.Println(result2)
	fmt.Printf("Types of result1 %T and Types of result2 %T", result1, result2)

	//string
	str := "ZokirovUlug'bek"
	fmt.Printf("\nstr Length of string %d", len(str))
	fmt.Printf("\nText: %s", str)
	fmt.Printf("\nstr types of: %T\n", str)
	const PI = 3.14

}
