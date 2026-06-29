package main

import (
	"fmt"
	"log"
	"os"

	"golang.org/x/image/font"
)

func glyphExists(f font.Face, r rune) bool {
	_, ok := f.GlyphAdvance(r)
	return ok
}

func verifyEmojiGlyphs(f font.Face, chars []rune) {
	for _, r := range chars {
		if !glyphExists(f, r) {
			msg := fmt.Sprintf("emoji U+%04X (%c) not found in NotoEmoji font", r, r)
			os.WriteFile("emoji_error.log", []byte(msg+"\n"), 0644)
			log.Fatal(msg)
		}
	}
}
