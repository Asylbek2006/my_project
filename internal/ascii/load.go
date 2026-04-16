package ascii

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const CharHeight = 8

var (
	bannerCache  sync.Map
	validBanners = map[string]struct{}{
		"standard":   {},
		"shadow":     {},
		"thinkertoy": {},
	}
)

func IsValidBanner(name string) bool {
	_, ok := validBanners[name]
	return ok
}

func LoadBanner(name string) (map[rune][]string, error) {
	if !IsValidBanner(name) {
		return nil, fmt.Errorf("invalid banner %q", name)
	}

	if cached, ok := bannerCache.Load(name); ok {
		return cached.(map[rune][]string), nil
	}

	filename, err := resolveBannerPath(name)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	charMap := make(map[rune][]string, 95)

	for i := 0; i < 95; i++ {
		ch := rune(32 + i)
		start := 1 + i*(CharHeight+1)
		end := start + CharHeight
		if end > len(lines) {
			return nil, fmt.Errorf("banner %q is malformed", name)
		}
		charMap[ch] = lines[start:end]
	}

	bannerCache.Store(name, charMap)
	return charMap, nil
}

func resolveBannerPath(name string) (string, error) {
	relative := filepath.Join("banners", name+".txt")
	candidates := []string{
		relative,
		filepath.Join("..", "..", relative),
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("banner %q not found", name)
}
