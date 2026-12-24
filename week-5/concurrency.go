package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// CONCURRENCY DEMOS
// Each function below demonstrates one concurrency concept with a clear,
// real-world explanation in the comments.
// ─────────────────────────────────────────────────────────────────────────────

// DemoGoroutines shows how goroutines run at the same time.
// Like a kitchen where the head chef shouts "go!" and helpers appear.
func DemoGoroutines() {
	fmt.Println("\n── Demo 1: Goroutines ────────────────────────")

	var wg sync.WaitGroup // chalkboard counting active helpers

	foods := []string{"🍚 Rice", "🫘 Beans", "🍅 Tomatoes", "🥚 Eggs"}

	for _, food := range foods {
		wg.Add(1)    // "one more helper is working"
		food := food // capture loop variable — important in Go!

		// "go!" — each food item is cooked simultaneously
		go func() {
			defer wg.Done() // when done, rub one off the chalkboard
			fmt.Printf("   Cooking %s...\n", food)
			time.Sleep(100 * time.Millisecond) // simulate cooking time
			fmt.Printf("   %s is ready!\n", food)
		}()
	}

	// Head chef waits here until ALL helpers call wg.Done()
	wg.Wait()
	fmt.Println("   🍽️  All food is ready — serving the plate!")
}

// DemoRaceCondition shows what GOES WRONG without a mutex.
// Two goroutines both read-modify-write the same counter — results are broken.
func DemoRaceCondition() {
	fmt.Println("\n── Demo 2: Race Condition (the WRONG way) ────")

	counter := 0 // shared variable — like a shared Google Doc

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // ⚠️ TWO goroutines doing this at the same time = data corruption
		}()
	}
	wg.Wait()

	// Should be 100, but race conditions may give a lower number
	fmt.Printf("   Counter (without mutex): %d  ← should be 100, may be less!\n", counter)
}

// DemoMutex shows the CORRECT way using a lock.
// The mutex is the bathroom lock — only one goroutine inside at a time.
func DemoMutex() {
	fmt.Println("\n── Demo 3: Mutex (the RIGHT way) ────────────")

	var mu sync.Mutex // the bathroom lock
	counter := 0

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()   // 🔒 lock — only I can touch counter right now
			counter++   // safe to modify
			mu.Unlock() // 🔓 unlock — next goroutine's turn
		}()
	}
	wg.Wait()

	fmt.Printf("   Counter (with mutex): %d  ← always exactly 100 ✅\n", counter)
}

// DemoAtomic shows an even simpler way for simple number operations.
// atomic is like a special pen that can only be used by one person at a time.
func DemoAtomic() {
	fmt.Println("\n── Demo 4: Atomic Operations ─────────────────")

	var counter int64 // must be int64 for atomic operations

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1) // thread-safe increment — no mutex needed
		}()
	}
	wg.Wait()

	fmt.Printf("   Atomic counter: %d  ← always exactly 100 ✅\n", atomic.LoadInt64(&counter))
}

// DemoUnbufferedChannel shows a channel with NO storage.
// Worker A must wait until Worker B is ready to receive — like a direct handshake.
func DemoUnbufferedChannel() {
	fmt.Println("\n── Demo 5: Unbuffered Channel ────────────────")

	ch := make(chan string) // belt with NO box — direct handoff only

	// Sender goroutine — puts item on the belt and WAITS until received
	go func() {
		fmt.Println("   📤 Sender: putting message on belt...")
		ch <- "Hello from goroutine!" // blocks until someone receives
		fmt.Println("   📤 Sender: message was picked up!")
	}()

	time.Sleep(50 * time.Millisecond) // small pause to show the sender is waiting
	message := <-ch                   // pick message off the belt
	fmt.Printf("   📥 Receiver got: %q\n", message)
}

// DemoBufferedChannel shows a channel WITH storage.
// Worker A can drop off items without waiting — like leaving parcels at a reception desk.
func DemoBufferedChannel() {
	fmt.Println("\n── Demo 6: Buffered Channel ──────────────────")

	ch := make(chan string, 3) // belt WITH a box that holds 3 items

	// Sender can put 3 items WITHOUT waiting for a receiver
	ch <- "Parcel 1"
	ch <- "Parcel 2"
	ch <- "Parcel 3"
	fmt.Println("   📤 Dropped off 3 parcels without waiting")

	// Receiver picks them up one by one
	fmt.Println("   📥 Picking up:", <-ch)
	fmt.Println("   📥 Picking up:", <-ch)
	fmt.Println("   📥 Picking up:", <-ch)
}

// DemoSelectStatement shows how to listen to MULTIPLE channels at once.
// Like a receptionist watching two phones — answers whichever rings first.
func DemoSelectStatement() {
	fmt.Println("\n── Demo 7: Select (listening to multiple channels) ──")

	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "Message from channel 1"
	}()
	go func() {
		time.Sleep(50 * time.Millisecond)
		ch2 <- "Message from channel 2" // this one arrives first
	}()

	// select picks whichever channel is ready first
	// If both are ready at the same time, it picks randomly — that is fine
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println("   📞 Phone 1 rang:", msg)
		case msg := <-ch2:
			fmt.Println("   📞 Phone 2 rang:", msg)
		}
	}
}
