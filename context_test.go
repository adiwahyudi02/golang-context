package golangcontext

import (
	"context"
	"fmt"
	"testing"
)

/*
	What is Context?
	- In Go, `context` is an interface.
	- It is commonly used to control deadlines, cancel signals,
		and pass request-scoped values across API boundaries.

	How do we create a Context?
	- Since Context is just an interface, we don’t create it manually.
	- Instead, Go provides built-in functions inside the `context` package.

	Common functions to create Context:
	1. context.Background()
		- Returns an empty context, often used as the root of all contexts.
		- Example: useful in main() or init() functions.

	2. context.TODO()
		- Similar to Background(), but used when it’s unclear
			which context to use yet (a placeholder).
*/

func TestContext(t *testing.T) {
	background := context.Background()
	fmt.Println(background)

	todo := context.TODO()
	fmt.Println(todo)
}