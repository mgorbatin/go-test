package api

import (
	"awesomeProject1/pkg/core"
	"fmt"
	"io"
	"net/http"
)

type User struct {
	ID   int
	Name string
}

func GetAPIStatus() string {
	// Possible nil dereference if core.GetGreeting returns something unexpected (hypothetically)
	// But let's add something more concrete
	var u *User
	fmt.Println(u.Name) // Nil pointer dereference

	return core.GetGreeting("API") + " Status: OK"
}

func FetchData(url string) {
	resp, err := http.Get(url)
	// Error not handled properly
	if err != nil {
		fmt.Println("Error fetching data")
	}
	// Body not closed (resource leak)
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
}

func InsecureRequest() {
	// Using a hardcoded URL with no timeout
	resp, _ := http.Get("http://example.com/api/data")
	fmt.Println(resp.Status)
}

func MagicNumbers(val int) bool {
	if val == 42 || val == 666 || val == 1337 {
		return true
	}
	return false
}
