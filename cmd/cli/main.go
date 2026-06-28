package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
)

func main() {
	fmt.Println(`
╔══════════════════════════════════════════╗
║       Redis Sentinel Demo Suite          ║
╚══════════════════════════════════════════╝`)

	for {
		fmt.Println()
		fmt.Println("Available demos:")
		fmt.Println("  1. Sentinel Failover  — writes via sentinel, manually kill the master")
		fmt.Println("  2. Fencing Tokens     — runs process A & B concurrently (stale lock safety)")
		fmt.Println("  q  Quit")
		fmt.Print("\nChoose: ")

		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			runFailoverDemo()
		case "2":
			runFencingDemo()
		case "q", "Q":
			fmt.Println("bye.")
			return
		default:
			fmt.Println("invalid option")
		}
	}
}

func runFailoverDemo() {
	fmt.Println()
	fmt.Println("=== Sentinel Failover Demo ===")
	fmt.Println("The app writes a counter to Redis through the sentinel cluster.")
	fmt.Println()
	fmt.Println("Open another terminal and run:")
	fmt.Println("  docker compose stop redis-master")
	fmt.Println()
	fmt.Println("Watch Sentinel detect the failure and promote a replica.")
	fmt.Println("The app will reconnect to the new master automatically.")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop.")

	cmd := exec.Command("docker", "compose", "run", "--rm", "app")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	go func() {
		<-stop
		cmd.Process.Signal(os.Interrupt)
	}()

	cmd.Run()
}

func runFencingDemo() {
	fmt.Println()
	fmt.Println("=== Fencing Token Demo ===")
	fmt.Println("Two processes race for the same lock:")
	fmt.Println("  A acquires it first, then stalls for 7s (lock TTL is 5s).")
	fmt.Println("  B polls, acquires the lock after A's lock expires (fencing token 2).")
	fmt.Println("  A wakes up and tries to write with its stale token 1.")
	fmt.Println("  Redis rejects A's write: token 1 <= last_seen 2.")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop.")

	cmd := exec.Command("docker", "compose", "up", "process-a", "process-b")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	go func() {
		<-stop
		cmd.Process.Signal(os.Interrupt)
	}()

	cmd.Run()

	exec.Command("docker", "compose", "stop", "process-a", "process-b").Run()
}
