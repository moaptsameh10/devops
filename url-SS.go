package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

// ScreenshotURL takes a URL and saves a screenshot as PNG.
func ScreenshotURL(url string, filename string) error {
	// Create Chrome context
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	// Set timeout
	ctx, cancel = context.WithTimeout(ctx, 40*time.Second)
	defer cancel()

	// Ensure filename
	if filename == "" {
		domain := strings.ReplaceAll(strings.ReplaceAll(url, "https://", ""), "http://", "")
		domain = strings.Split(domain, "/")[0]
		filename = fmt.Sprintf("%s.png", domain)
	}

	// Ensure output directory exists
	if err := os.MkdirAll("screenshots", 0755); err != nil {
		return fmt.Errorf("failed to create screenshots folder: %w", err)
	}

	path := filepath.Join("screenshots", filename)

	var buf []byte
	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(2*time.Second), // wait for any animations / lazy loading
		chromedp.FullScreenshot(&buf, 95),
	)
	if err != nil {
		return fmt.Errorf("screenshot failed for %s: %w", url, err)
	}

	if err := os.WriteFile(path, buf, 0644); err != nil {
		return fmt.Errorf("saving screenshot failed: %w", err)
	}

	fmt.Printf("✅ Screenshot saved: %s\n", path)
	return nil
}

func main() {
	// Example list of URLs
	urls := []string{
		"https://www.example.com",
	}

	for _, u := range urls {
		fmt.Printf("📸 Taking screenshot of: %s\n", u)
		if err := ScreenshotURL(u, ""); err != nil {
			fmt.Println("❌ Error:", err)
		}
	}
}
