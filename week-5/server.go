package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// SERVER
// Think of this as setting up the phone on the table and waiting for it to ring.
// Every time a new caller connects, we shout "go!" and a new goroutine (helper)
// handles that caller — so many clients can talk to us at the same time.
// ─────────────────────────────────────────────────────────────────────────────

// clientCount tracks how many clients are currently connected.
// We use a Mutex to protect it — like a bathroom lock — so two goroutines
// never update the number at the same time (that would be a race condition).
var (
	clientCount int
	mu          sync.Mutex // protects clientCount from race conditions
)

// StartServer opens a TCP socket on the given address and listens for clients.
// It never returns unless the listener fails.
func StartServer(address string) error {
	// net.Listen is like plugging in the telephone and putting it on the table.
	// "tcp" = use the TCP protocol, address = which port to listen on
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("could not start server: %w", err)
	}
	defer listener.Close() // hang up the phone when we're done

	fmt.Printf("🖥️  Server is listening on %s\n", address)
	fmt.Println("   Waiting for clients to connect...")

	// Infinite loop — the server always waits for the next caller
	for {
		// Accept blocks here until a new client connects
		// It is like waiting for the phone to ring
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("   Error accepting connection:", err)
			continue // skip this one, wait for the next caller
		}

		// ── GOROUTINE ─────────────────────────────────────────────────────
		// Shout "go!" — a new helper goroutine handles this client.
		// The server loop immediately goes back to waiting for the next caller.
		// This is how Go handles many clients at the same time.
		go handleClient(conn)
	}
}

// handleClient manages one connected client from start to finish.
// It runs in its own goroutine so it never blocks the server.
func handleClient(conn net.Conn) {
	// Always close the connection when this function exits
	defer conn.Close()

	// ── MUTEX: update the shared client counter safely ────────────────────
	mu.Lock()
	clientCount++
	id := clientCount // give this client a unique ID
	mu.Unlock()

	fmt.Printf("   [+] Client #%d connected from %s\n", id, conn.RemoteAddr())

	// Send a welcome message to the client
	fmt.Fprintf(conn, "Welcome to Go TCP Server! You are client #%d\n", id)
	fmt.Fprintf(conn, "Commands: hello | time | echo <message> | quit\n")
	fmt.Fprintf(conn, "---\n")

	// Read messages from the client line by line
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		message := strings.TrimSpace(scanner.Text())
		fmt.Printf("   [Client #%d] → %s\n", id, message)

		// Build a response based on what the client sent
		response := processCommand(message)
		fmt.Fprintf(conn, "%s\n", response)

		// If the client says "quit", close the connection
		if strings.ToLower(message) == "quit" {
			break
		}
	}

	fmt.Printf("   [-] Client #%d disconnected\n", id)
}

// processCommand reads what the client sent and returns the right response.
// This is the "brain" of the server — like a receptionist deciding what to say.
func processCommand(input string) string {
	parts := strings.SplitN(input, " ", 2) // split "echo hello" into ["echo", "hello"]
	command := strings.ToLower(parts[0])

	switch command {
	case "hello":
		return "👋 Hello from the server! Nice to meet you."

	case "time":
		// Return the current server time
		return fmt.Sprintf("🕐 Server time: %s", time.Now().Format("02 Jan 2006, 15:04:05"))

	case "echo":
		// Send back whatever the client sent after "echo"
		if len(parts) < 2 || strings.TrimSpace(parts[1]) == "" {
			return "Usage: echo <your message>"
		}
		return fmt.Sprintf("🔁 Echo: %s", parts[1])

	case "quit":
		return "👋 Goodbye! Closing connection."

	default:
		return fmt.Sprintf("❓ Unknown command: %q — try: hello | time | echo <msg> | quit", input)
	}
}
