
// package main

// import (
// 	"fmt"
// 	"runtime"
// 	"sync"
// 	"time"
// )

// func main() {
// 	runtime.GOMAXPROCS(1)

// 	var wg sync.WaitGroup

// 	fmt.Println("Logical CPUs:", runtime.NumCPU())
// 	fmt.Println("GOMAXPROCS:", runtime.GOMAXPROCS(0))

// 	for i := 1; i <= 5; i++ {
// 		wg.Add(1)

// 		go func(id int) {
// 			defer wg.Done()

// 			for j := 0; j < 3; j++ {
// 				fmt.Printf("Goroutine %d executing\n", id)
// 				time.Sleep(300 * time.Millisecond)
// 			}
// 		}(i)
// 	}

// 	wg.Wait()

// 	fmt.Println("All goroutines completed")
// 	fmt.Println("Current goroutines:", runtime.NumGoroutine())
// }





package main

import (
    "fmt"
    "sync"
)

func main() {
    var counter int
    var wg sync.WaitGroup

    for i := 0; i < 2; i++ {
        wg.Add(1)

        go func() {
            defer wg.Done()

            for j := 0; j < 100000; j++ {
                counter++
            }
        }()
    }

    wg.Wait()

    fmt.Println("Final counter:", counter)
}
