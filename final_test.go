package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	// Test the Google News API directly
	url := "https://google-news13.p.rapidapi.com/business?lr=en-ZA"
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}
	
	req.Header.Add("x-rapidapi-key", "9e3c362234msh82f82b2975093c9p19a713jsn8c7c37be92e0")
	req.Header.Add("x-rapidapi-host", "google-news13.p.rapidapi.com")
	
	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return
	}
	defer res.Body.Close()
	
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return
	}
	
	fmt.Printf("Status Code: %d\n", res.StatusCode)
	
	// Parse the response
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		return
	}
	
	// Extract articles
	if items, ok := response["items"].([]interface{}); ok {
		fmt.Printf("Found %d items\n", len(items))
		for i, item := range items {
			if i >= 3 { // Only show first 3
				break
			}
			if itemMap, ok := item.(map[string]interface{}); ok {
				title := ""
				description := ""
				url := ""
				source := ""
				
				if t, ok := itemMap["title"].(string); ok {
					title = t
				}
				if s, ok := itemMap["snippet"].(string); ok {
					description = s
				}
				if u, ok := itemMap["newsUrl"].(string); ok {
					url = u
				}
				if p, ok := itemMap["publisher"].(string); ok {
					source = p
				}
				
				fmt.Printf("\n%d. %s\n", i+1, title)
				fmt.Printf("   Source: %s\n", source)
				fmt.Printf("   URL: %s\n", url)
				fmt.Printf("   Description: %s\n", description)
			}
		}
	} else {
		fmt.Println("No items found in response")
	}
}
