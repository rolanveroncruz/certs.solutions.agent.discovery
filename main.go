package main

import (
	"fmt"
	"log"

	"github.com/rolanveroncruz/certs.solutions.agent.discovery/internal/service"
)

func main() {
	fmt.Println("--- Agent Discovery Tool Started ---")

	// 1. Get the scanner (Magic happens here via build tags)
	scanner := service.NewScanner()

	// 2. Run the discovery
	services, err := scanner.ListServices()
	if err != nil {
		log.Fatalf("Error discovering services: %v", err)
	}

	// 3. Output results
	fmt.Printf("Found %d services:\n", len(services))
	for _, s := range services {
		fmt.Println(s)
	}
}
