package utils

import (
	"fmt"
	"sync"
	"time"
)

func WaitandFinishWaitGroup(wg *sync.WaitGroup, customTimeout ...time.Duration) {
	defer PanicHandler(true, false, "Panic in WaitandFinishWaitGroup function!")

	var timeout time.Duration = 3 // Default Timeout after 3 seconds
	if len(customTimeout) > 0 {
		timeout = customTimeout[0]
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("All go routines finished.")
	case <-time.After(time.Second * timeout):
		fmt.Println("Timed out waiting for go routines.")
	}

}

func WaitandFinishWaitGroupDynamic(wg *sync.WaitGroup, val time.Duration, timeout ...*bool) {
	defer PanicHandler(true, false, "Panic in WaitandFinishWaitGroupDynamic function!")

	done := make(chan struct{})

	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("All go routines finished.")
	case <-time.After(time.Second * val): // Timeout after val seconds
		if len(timeout) > 0 {
			*timeout[0] = true
		}
		fmt.Println("Timed out waiting for go routines.")
	}

}
