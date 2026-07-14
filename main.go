package main

import (
	"fmt"
	"strings"
)

// ParseNextLink extracts the URL for the 'next' relation from a Link header.
func ParseNextLink(header string) string {
	if header == "" {
		return ""
	}

	links := strings.Split(header, ",")
	for _, link := range links {
		segments := strings.Split(strings.TrimSpace(link), ";")
		if len(segments) < 2 {
			continue
		}

		url := strings.Trim(strings.TrimSpace(segments[0]), "<>")
		isNext := false
		for _, param := range segments[1:] {
			parts := strings.SplitN(strings.TrimSpace(param), "=", 2)
			if len(parts) == 2 && strings.TrimSpace(parts[0]) == "rel" {
				relValue := strings.Trim(strings.TrimSpace(parts[1]), "\"")
				if relValue == "next" {
					isNext = true
					break
				}
			}
		}

		if isNext {
			return url
		}
	}
	return ""
}

func main() {
	fmt.Println("Hello, Bounty Hunter!")
}