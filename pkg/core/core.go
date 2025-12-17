package core

import (
	"fmt"
)

var SecretToken = "12345-ABCDE-67890" // Hardcoded secret

func GetGreeting(name string) string {
	println("Hello from Core!")

	// Inefficient string concatenation in a loop
	s := ""
	for i := 0; i < 10; i++ {
		s += name
	}

	return "Hello, " + name + " from Core!"
}

func test() {
	// Unused variable
	var unused int = 10
	_ = unused

	// Shadowing
	name := "original"
	{
		name := "shadowed"
		fmt.Println(name)
	}
	fmt.Println(name)
}

func DeprecatedFunc() {
	// Potential nil dereference
	var ptr *string
	fmt.Println(*ptr)
}

func ComplexFunction(a, b, c int) {
	if a > 0 {
		if b > 0 {
			if c > 0 {
				if a+b+c > 100 {
					for i := 0; i < 10; i++ {
						fmt.Println("Deeply nested")
					}
				}
			}
		}
	}
}

func BadNaming(A_B_C int) {
	fmt.Println(A_B_C)
}

func UnreachableCode() {
	return
	fmt.Println("This is unreachable")
}
