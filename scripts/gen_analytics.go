package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"time"
)

type SDKEvaluationEvent struct {
	FlagKey   string    `json:"flagKey"`
	Variation string    `json:"variation"`
	Reason    string    `json:"reason"`
	Timestamp time.Time `json:"timestamp"`
	UserKey   string    `json:"userKey,omitempty"`
}

type SDKEventBatch struct {
	Events []SDKEvaluationEvent `json:"events"`
}

func main() {
	sdkKey := flag.String("sdk-key", os.Getenv("LITEGATE_SDK_KEY"), "SDK Key (or set LITEGATE_SDK_KEY env var)")
	flagKey := flag.String("flag-key", "test-flag", "Flag Key to generate events for")
	host := flag.String("host", "http://localhost:8080", "LiteGate Server Host")
	hours := flag.Int("hours", 3, "Number of hours of history to generate")
	count := flag.Int("count", 10, "Number of events per hour")
	flag.Parse()

	if *sdkKey == "" {
		fmt.Println("Error: --sdk-key or LITEGATE_SDK_KEY is required")
		flag.Usage()
		os.Exit(1)
	}

	if _, err := url.ParseRequestURI(*host); err != nil {
		fmt.Printf("Error: Invalid host URL: %v\n", err)
		os.Exit(1)
	}

	checkServer(*host)

	url := fmt.Sprintf("%s/sdk/v1/analytics/events", *host)
	fmt.Printf("Generating analytics for flag '%s' to %s\n", *flagKey, url)
	fmt.Printf("History: %d hours, Rate: %d events/hour\n", *hours, *count)

	var events []SDKEvaluationEvent
	now := time.Now()

	stats := map[string]int{}

	// Generate events
	for h := 0; h < *hours; h++ {
		// Distribute events randomly within the hour
		baseTime := now.Add(time.Duration(-h) * time.Hour)

		for i := 0; i < *count; i++ {
			// Random time offset within the hour
			offset := time.Duration(rand.Intn(3600)) * time.Second
			ts := baseTime.Add(-offset)

			variation := "true"
			if rand.Float32() < 0.3 {
				variation = "false"
			}

			userKey := fmt.Sprintf("user-%d", rand.Intn(100))

			events = append(events, SDKEvaluationEvent{
				FlagKey:   *flagKey,
				Variation: variation,
				Reason:    "RULE_MATCH",
				Timestamp: ts,
				UserKey:   userKey,
			})
			stats[variation]++
		}
	}

	fmt.Printf("Prepared %d events. Sending batch...\n", len(events))

	batch := SDKEventBatch{Events: events}
	jsonData, err := json.Marshal(batch)
	if err != nil {
		fmt.Printf("Error marshaling batch: %v\n", err)
		return
	}

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-SDK-Key", *sdkKey)
	req.Header.Set("Authorization", *sdkKey) // Some endpoints might use Auth header

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		fmt.Printf("✅ Successfully sent %d events.\n", len(events))
		fmt.Println("Variation Stats:")
		for v, c := range stats {
			fmt.Printf("  %s: %d\n", v, c)
		}
	} else {
		fmt.Printf("❌ Failed to send events. Status: %s\n", resp.Status)
		// Try to read body for more info
		buf := new(bytes.Buffer)
		buf.ReadFrom(resp.Body)
		fmt.Printf("Response: %s\n", buf.String())
	}
}

func checkServer(host string) {
	healthURL := fmt.Sprintf("%s/health/ready", host)
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(healthURL)
	if err != nil {
		fmt.Printf("⚠️  Warning: Could not connect to %s (%v)\n", healthURL, err)
		fmt.Println("   Proceeding anyway, but request might fail...")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("⚠️  Warning: Server returned status %s at %s\n", resp.Status, healthURL)
	} else {
		fmt.Println("✅ Server reachable")
	}
}
