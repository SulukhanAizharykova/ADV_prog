package main

import (
	"errors"
	"fmt"
	"math"
)

// Storage units: each one is 1024 times the previous.
const (
	_        = iota
	KB int64 = 1 << (10 * iota) // 1024
	MB
	GB
	TB
)

// Time units in seconds.
const (
	SecondsPerMinute int = 60
	SecondsPerHour   int = 60 * SecondsPerMinute
)

// HumanSize prints a size in bytes using the largest unit that fits.
func HumanSize(bytes int64) string {
	switch {
	case bytes < 0:
		return "invalid"
	case bytes < KB:
		return fmt.Sprintf("%d B", bytes)
	case bytes < MB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	case bytes < GB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes < TB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	default:
		return fmt.Sprintf("%.2f TB", float64(bytes)/float64(TB))
	}
}

// FormatDuration prints seconds as "2h 05m 09s", "5m 09s" or "9s".
func FormatDuration(seconds int) string {
	if seconds < 0 {
		return "invalid"
	}
	hours := seconds / SecondsPerHour
	minutes := seconds % SecondsPerHour / SecondsPerMinute
	secs := seconds % SecondsPerMinute

	switch {
	case hours > 0:
		return fmt.Sprintf("%dh %02dm %02ds", hours, minutes, secs)
	case minutes > 0:
		return fmt.Sprintf("%dm %02ds", minutes, secs)
	default:
		return fmt.Sprintf("%ds", secs)
	}
}

// ReadingTime returns how long it takes to read the pages at the given speed.
func ReadingTime(pages int, pagesPerHour float64) (string, error) {
	if pages < 0 {
		return "", errors.New("pages must not be negative")
	}
	if pagesPerHour <= 0 {
		return "", errors.New("pages per hour must be positive")
	}
	hours := float64(pages) / pagesPerHour
	seconds := int(math.Round(hours * float64(SecondsPerHour)))
	return FormatDuration(seconds), nil
}

func printReadingTime(pages int, pagesPerHour float64) {
	t, err := ReadingTime(pages, pagesPerHour)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("%d pages at %g pages/hour: %s\n", pages, pagesPerHour, t)
}

func main() {
	fmt.Println(HumanSize(0), "|", HumanSize(512), "|", HumanSize(KB+KB/2), "|", HumanSize(5*MB))
	fmt.Println(HumanSize(3*GB), "|", HumanSize(TB), "|", HumanSize(-1))

	twoHours := 2*SecondsPerHour + 5*SecondsPerMinute + 9
	fiveMinutes := 5*SecondsPerMinute + 9
	fmt.Println(FormatDuration(twoHours), "|", FormatDuration(fiveMinutes), "|", FormatDuration(9), "|", FormatDuration(-1))

	printReadingTime(352, 40)
	printReadingTime(120, 45)
	printReadingTime(100, 0)
}
