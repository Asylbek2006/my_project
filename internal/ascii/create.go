package ascii

import (
	"errors"
	"strings"
)

var ErrUnsupportedInput = errors.New("unsupported input")

func NormalizeInput(text string) string {
	return strings.ReplaceAll(text, "\r\n", "\n")
}

func CreateASCII(text, banner string) (string, error) {
	text = NormalizeInput(text)

	for _, r := range text {
		if r == '\n' {
			continue
		}
		if r < 32 || r > 126 {
			return "", ErrUnsupportedInput
		}
	}

	font, err := LoadBanner(banner)
	if err != nil {
		return "", err
	}

	height := CharHeight
	var output strings.Builder
	lines := strings.Split(text, "\n")

	for index, line := range lines {
		if line == "" {
			if index < len(lines)-1 {
				output.WriteByte('\n')
			}
			continue
		}

		rows := make([]string, height)
		for _, r := range line {
			glyph, ok := font[r]
			if !ok {
				return "", ErrUnsupportedInput
			}
			for i := 0; i < height; i++ {
				rows[i] += glyph[i]
			}
		}

		for i := 0; i < height; i++ {
			output.WriteString(rows[i])
			output.WriteByte('\n')
		}
	}

	return strings.TrimRight(output.String(), "\n"), nil
}
