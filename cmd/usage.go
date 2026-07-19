package main

import (
	"fmt"
	"time"

	circuitbreaker "dev.steamedeo/circuitbreaker"
)

var callCount int

func callExternalService() error {
	callCount++
	if callCount <= 5 {
		return fmt.Errorf("service unavailable (call #%d)", callCount)
	}
	return nil
}

func main() {
	cb := circuitbreaker.New(3, 2*time.Second)

	for i := 1; i <= 10; i++ {
		err := cb.Execute(callExternalService)

		if err != nil {
			fmt.Printf("Attempt %d: ERROR -> %v\n", i, err)
		} else {
			fmt.Printf("Attempt %d: OK\n", i)
		}

		time.Sleep(1 * time.Second)
	}
}
