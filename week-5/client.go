package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// CLIENT
// Think of this as picking up a phone and dialling the server's number.
// Once connected, we send messages and read back the server's replies.
// ─────────────────────────────────────────────────────────────────────────────

// RunClient connects to the server, sends a list of commands one by one,
// and prints the server's response after each one.
func RunClient(address string, commands []string) error {
	// ── DIAL: pick up the phone and call the server ───────────────────────
	// net.Dial is like dialling a phone number.
	// "tcp" = use the TCP protocol, address = the server's IP + port
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return fmt.Errorf("could not connect to server: %w", err)
	}
	defer conn.Close() // hang up when we are done

	fmt.Printf("📱 Client connected to server at %s\n", address)
	fmt.Println(strings.Repeat("─", 50))

	// ── CHANNEL: conveyor belt between the reader goroutine and main ──────
	// The reader runs in its own goroutine and puts server messages on the belt.
	// The main goroutine picks them off when it needs them.
	// This is an UNBUFFERED channel — the reader waits until main is ready.
	responseCh := make(chan string)

	// ── GOROUTINE: read server responses in the background ────────────────
	// We shout "go!" so this never blocks our main sending loop.
	// It reads every line the server sends and drops it onto the channel.
	go func() {
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			responseCh <- scanner.Text() // put response on the conveyor belt
		}
		close(responseCh) // close the belt when the connection drops
	}()

	// Read and print the server's welcome banner (first 3 lines)
	fmt.Println("📨 Server says:")
	for i := 0; i < 3; i++ {
		if line, ok := <-responseCh; ok {
			fmt.Println("   " + line)
		}
	}
	fmt.Println()

	// ── SEND COMMANDS one by one ──────────────────────────────────────────
	for _, cmd := range commands {
		fmt.Printf("📤 Sending: %q\n", cmd)

		// Write the command to the connection — like speaking into the phone
		_, err := fmt.Fprintf(conn, "%s\n", cmd)
		if err != nil {
			return fmt.Errorf("failed to send command: %w", err)
		}

		// Wait for the server's response to arrive on the channel
		// Set a timeout so we don't wait forever if the server is slow
		select {
		case response, ok := <-responseCh:
			if !ok {
				fmt.Println("📵 Server closed the connection.")
				return nil
			}
			fmt.Printf("📥 Response: %s\n\n", response)

		case <-time.After(3 * time.Second):
			// If no response in 3 seconds, move on
			fmt.Println("⏰ Timed out waiting for response.\n")
		}

		// Small pause between commands so the output is easy to read
		time.Sleep(200 * time.Millisecond)

		// Stop sending after the quit command
		if strings.ToLower(strings.TrimSpace(cmd)) == "quit" {
			break
		}
	}

	fmt.Println(strings.Repeat("─", 50))
	fmt.Println("✅ Client finished.")
	return nil
}
