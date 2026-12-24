package main

import (
	"fmt"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// MAIN
// Boot sequence:
//   1. Run all concurrency demos (no network needed)
//   2. Start the TCP server in a goroutine (runs in background)
//   3. Wait a moment for the server to be ready
//   4. Run two clients simultaneously (shows concurrent connections)
// ─────────────────────────────────────────────────────────────────────────────

const serverAddr = "localhost:9000"

func main() {
	fmt.Println("═══════════════════════════════════════════════════")
	fmt.Println("  Networking & Concurrency in Go")
	fmt.Println("═══════════════════════════════════════════════════")

	// ── PART 1: Concurrency Demos ─────────────────────────────────────────
	fmt.Println("\n🔀 PART 1: Concurrency Demos")

	DemoGoroutines()
	DemoRaceCondition()
	DemoMutex()
	DemoAtomic()
	DemoUnbufferedChannel()
	DemoBufferedChannel()
	DemoSelectStatement()

	// ── PART 2: TCP Server + Clients ─────────────────────────────────────
	fmt.Println("\n\n🌐 PART 2: TCP Server & Clients")
	fmt.Println("═══════════════════════════════════════════════════")

	// Start the server in a goroutine — "go!" so it doesn't block main
	// The server runs forever in the background, waiting for callers
	go func() {
		if err := StartServer(serverAddr); err != nil {
			fmt.Println("Server error:", err)
		}
	}()

	// Give the server a moment to start up before clients try to connect
	time.Sleep(100 * time.Millisecond)

	// ── Run two clients at the same time using a WaitGroup ───────────────
	// This proves the server can handle multiple clients concurrently
	fmt.Println("\n📱 Connecting TWO clients simultaneously...\n")

	// Client 1's commands
	client1Commands := []string{
		"hello",
		"time",
		"echo I am client ONE",
		"quit",
	}

	// Client 2's commands
	client2Commands := []string{
		"hello",
		"echo I am client TWO",
		"time",
		"quit",
	}

	// Channel to signal when both clients are done
	done := make(chan bool, 2) // buffered — both clients write without blocking

	// Launch Client 1 in a goroutine
	go func() {
		fmt.Println("─── Client 1 ──────────────────────────────────────")
		if err := RunClient(serverAddr, client1Commands); err != nil {
			fmt.Println("Client 1 error:", err)
		}
		done <- true // signal: client 1 is finished
	}()

	// Launch Client 2 in a goroutine (slight delay so output is readable)
	go func() {
		time.Sleep(50 * time.Millisecond)
		fmt.Println("─── Client 2 ──────────────────────────────────────")
		if err := RunClient(serverAddr, client2Commands); err != nil {
			fmt.Println("Client 2 error:", err)
		}
		done <- true // signal: client 2 is finished
	}()

	// Wait for BOTH clients to finish before exiting
	<-done
	<-done

	fmt.Println("\n═══════════════════════════════════════════════════")
	fmt.Println("  All done! Both clients finished.")
	fmt.Println("═══════════════════════════════════════════════════")
}
