package golangcontext

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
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

/*
Parent and Child Context

Parent & Child Relationship
- Context in Go follows a parent-child hierarchy.
- A parent context can create multiple child contexts.
- Each child context has exactly one parent.
- This is somewhat similar to inheritance in OOP.

Propagation Rules
1. Cancellation:
   - If a parent context is canceled, ALL its children 
     (and sub-children) are also canceled automatically.
   - If a child is canceled, only that child (and its sub-children) 
     are affected; the parent remains unaffected.

2. Data Sharing:
   - If data (key-value) is added to a parent context, 
     its children and sub-children can access that data.
   - If data is added to a child context, 
     only that child and its descendants can access it 
     — the parent does not inherit the data.

---------------------------------------
Immutability
- Context objects are immutable.
- Once created, a context cannot be changed.
- Adding values, deadlines, or cancellation always produces 
  a NEW child context, leaving the original untouched.

---------------------------------------
Context WithValue
- By default, a context has no values.
- You can attach key-value pairs using:
    context.WithValue(parent, key, value)
- This creates a new child context with the added value.
- The parent context remains unchanged.

Best Practice:
- Use context values only for request-scoped data 
  (e.g., user ID, auth token).
- Avoid storing large objects or optional parameters.

*/


func TestContextWithValue(t *testing.T) {
	type ctxKey string

	contextA := context.Background()

	contextB := context.WithValue(contextA, ctxKey("b"), "B")
	contextC := context.WithValue(contextA, ctxKey("c"), "C")

	contextD := context.WithValue(contextB, ctxKey("d"), "D")
	contextE := context.WithValue(contextB, ctxKey("e"), "E")

	contextF := context.WithValue(contextC, ctxKey("f"), "F")
	contextG := context.WithValue(contextF, ctxKey("g"), "G")

	fmt.Println(contextA)
	fmt.Println(contextB)
	fmt.Println(contextC)
	fmt.Println(contextD)
	fmt.Println(contextE)
	fmt.Println(contextF)
	fmt.Println(contextG)

	fmt.Println(contextF.Value(ctxKey("f"))) // Got the value from contextF
	fmt.Println(contextF.Value(ctxKey("c"))) // Got the value from its parent contextC
	fmt.Println(contextF.Value(ctxKey("b"))) // Didn't find the value (nil)
	fmt.Println(contextA.Value(ctxKey("b"))) // Didn't find the value, Can't get value from child context (nil)
}


func CreateCounterGoroutineLeak() chan int {
	destination := make(chan int)

	counter := 0
	go func() {
		defer close(destination)
		for {
			destination <- counter
			counter++
		}
	}()

	return destination
}

/*
	Goroutine Leaks

	- Check the total number of goroutines before running the program → it will be 2.  
	- After running the program → it becomes 3.  
	- The count does not go back to 2, because one goroutine keeps running in the background.  

	This situation is called a goroutine leak, 
	where unused goroutines stay alive and consume resources.
*/

func TestGoroutineLeak(t *testing.T) {
	// check total goroutines before run the program
	fmt.Println("Total Goroutines:", runtime.NumGoroutine())

	destination := CreateCounterGoroutineLeak()

	for n := range destination {
		fmt.Println("Counter", n)
		if n == 10 {
			break
		}
	}
	// check total goroutines after run the program
	fmt.Println("Total Goroutines:", runtime.NumGoroutine())
}

/*
	To fix the goroutine leak, we can use the context.WithCancel function.

	Context WithCancel

	- This function creates a new context that has a cancel function.
	- When is a cancel signal needed in a context?
	  Usually when we run another process and want to be able to send a cancel
	  signal to stop that process.
	- Often, this process runs in a separate goroutine. By using cancel,
	  we can easily stop the goroutine execution.
	- However, remember: the goroutine using the context must still check
	  the context state. If it doesn’t, the cancel signal has no effect.
	- To create a context with a cancel signal, we use:
	    context.WithCancel(parent)
*/

func CreateCounterWithCancel(ctx context.Context, group *sync.WaitGroup) chan int {
	destination := make(chan int)

	group.Go(func() {
		defer close(destination)
		counter := 1
		for {
			select {
			case <-ctx.Done():
				return
			default:
				destination <- counter
				counter++
				// to simulate a long running process
				time.Sleep(1 * time.Second)
			}
		}
	})

	return destination
}

/*
	Context WithTimeout

	- Besides adding values and manual cancel signals, we can also add 
	  an automatic cancel signal with a timeout.
	- With a timeout, we don’t need to call cancel manually. 
	  The context will automatically be canceled once the specified 
	  duration has passed.
	- This is especially useful when performing operations such as 
	  database queries or HTTP API calls, where we want to enforce 
	  a maximum time limit.
	- If the operation exceeds the timeout, the context is canceled 
	  automatically, preventing resource leaks or hanging goroutines.
	- To create a context with a timeout, we use:
	    context.WithTimeout(parent, duration)
*/

func TestContextWithCancel(t *testing.T) {
	// check total goroutines before run the program
	fmt.Println("(Before) Goroutines:", runtime.NumGoroutine())

	group := &sync.WaitGroup{}
	parent := context.Background()
	ctx, cancel := context.WithCancel(parent)

	destination := CreateCounterWithCancel(ctx, group)

	// check total goroutines when the program is running
	fmt.Println("(Running) Goroutines:", runtime.NumGoroutine())

	for n := range destination {
		fmt.Println("Counter", n)
		if n == 10 {
			break
		}
	}

	cancel() // send cancel signal to context

	group.Wait()

	// check total goroutines after run the program
	fmt.Println("(After) Goroutines:", runtime.NumGoroutine())
}


func TestContextWithTimeout(t *testing.T) {
	// check total goroutines before run the program
	fmt.Println("(Before) Goroutines:", runtime.NumGoroutine())

	group := &sync.WaitGroup{}
	parent := context.Background()
	ctx, cancel := context.WithTimeout(parent, 5 * time.Second)
	defer cancel()

	destination := CreateCounterWithCancel(ctx, group)

	// check total goroutines when the program is running
	fmt.Println("(Running) Goroutines:", runtime.NumGoroutine())

	for n := range destination {
		fmt.Println("Counter", n)
	}

	group.Wait()

	// check total goroutines after run the program
	fmt.Println("(After) Goroutines:", runtime.NumGoroutine())
}

/*
	Context WithDeadline

	- Similar to timeout, we can also automatically cancel a context 
	  using a deadline.
	- The difference is:
	    • Timeout: specifies a duration from now (e.g., 5 seconds).  
	    • Deadline: specifies an exact point in time (e.g., today at 12 PM).
	- Once the deadline is reached, the context is automatically canceled.
	- This is useful when we want all operations to stop at a fixed time, 
	  regardless of when they started.
	- If the deadline is exceeded, any goroutines using the context 
	  should stop to avoid wasted resources.
	- To create a context with a deadline, we use:
	    context.WithDeadline(parent, time)
*/

func TestContextWithDeadline(t *testing.T) {
	// check total goroutines before run the program
	fmt.Println("(Before) Goroutines:", runtime.NumGoroutine())

	group := &sync.WaitGroup{}
	parent := context.Background()
	ctx, cancel := context.WithDeadline(parent, time.Now().Add(5 * time.Second))
	defer cancel()

	destination := CreateCounterWithCancel(ctx, group)

	// check total goroutines when the program is running
	fmt.Println("(Running) Goroutines:", runtime.NumGoroutine())

	for n := range destination {
		fmt.Println("Counter", n)
	}

	group.Wait()

	// check total goroutines after run the program
	fmt.Println("(After) Goroutines:", runtime.NumGoroutine())
}