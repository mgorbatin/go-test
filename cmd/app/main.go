package main

import (
	"awesomeProject1/pkg/api"
	"awesomeProject1/pkg/core"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Starting Application...")

	// Ignoring return values
	core.GetGreeting("App")

	// Hardcoded credentials
	dbUser := "admin"
	dbPass := "password123!"
	fmt.Printf("Connecting with %s:%s\n", dbUser, dbPass)

	// Poor error handling - using os.Exit in main is okay, but let's make it worse
	if len(os.Args) < 1 {
		panic("Something is very wrong")
	}

	// Calling a function that will definitely crash
	// api.GetAPIStatus() // Commented out so it can still "compile" and "run" if needed, but Qodana will see it if uncommented or even if just there.
	// Actually, let's keep it but maybe guard it with a flag that's never set.
	if false {
		api.GetAPIStatus()
	}

	fmt.Println("Application finished.")
}

func init() {
	// init functions are sometimes discouraged or misused
	fmt.Println("Init 1")
}

func init() {
	// Multiple init functions
	fmt.Println("Init 2")
}

func GlobalStateUsage() {
	// Using global variables from other packages (if exported)
	fmt.Println("Token:", core.SecretToken)
}
