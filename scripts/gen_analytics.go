package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type SDKEvaluationEvent struct {
	FlagKey   string    `json:"flagKey"`
	Variation string    `json:"variation"`
	Reason    string    `json:"reason"`
	Timestamp time.Time `json:"timestamp"`
}

type SDKEventBatch struct {
	Events []SDKEvaluationEvent `json:"events"`
}

func main() {
	url := "http://localhost:8080/sdk/v1/analytics/events"
	sdkKey := "sdk_test-env_7d991d1f8cd8ffead629a9757756cfdd52f70a059d17543e"
	flagKey := "test-flag"

	events := []SDKEvaluationEvent{}
	// Generate events across last 3 hours
	now := time.Now()
	for h := 0; h < 3; h++ {
		ts := now.Add(time.Duration(-h) * time.Hour)
		for i := 0; i < 10; i++ {
			variation := "true"
			if i%3 == 0 {
				variation = "false"
			}
			events = append(events, SDKEvaluationEvent{
				FlagKey:   flagKey,
				Variation: variation,
				Reason:    "RULE_MATCH",
				Timestamp: ts,
			})
		}
	}

	batch := SDKEventBatch{Events: events}
	jsonData, _ := json.Marshal(batch)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-SDK-Key", sdkKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("Response Status: %s\n", resp.Status)
}
