package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/adambrett/go-fyne/pkg/editor"
	"github.com/adambrett/go-fyne/pkg/highlight"
)

func palette(spans []highlight.Span) []editor.Decoration {
	ink := map[highlight.Kind]color.Color{
		highlight.Structure:   theme.Color(theme.ColorNameDisabled),
		highlight.Noun:        color.NRGBA{R: 164, G: 59, B: 70, A: 255},
		highlight.Verb:        color.NRGBA{R: 53, G: 91, B: 171, A: 255},
		highlight.Adjective:   color.NRGBA{R: 148, G: 90, B: 44, A: 255},
		highlight.Adverb:      color.NRGBA{R: 128, G: 68, B: 146, A: 255},
		highlight.Conjunction: color.NRGBA{R: 35, G: 110, B: 82, A: 255},
	}
	if fyne.CurrentApp().Settings().ThemeVariant() == theme.VariantDark {
		ink[highlight.Noun] = color.NRGBA{R: 246, G: 143, B: 150, A: 255}
		ink[highlight.Verb] = color.NRGBA{R: 137, G: 171, B: 239, A: 255}
		ink[highlight.Adjective] = color.NRGBA{R: 220, G: 165, B: 108, A: 255}
		ink[highlight.Adverb] = color.NRGBA{R: 210, G: 157, B: 226, A: 255}
		ink[highlight.Conjunction] = color.NRGBA{R: 126, G: 204, B: 165, A: 255}
	}
	out := make([]editor.Decoration, 0, len(spans))
	for _, span := range spans {
		d := editor.Decoration{Range: editor.Range{Start: span.Start, End: span.End}}
		if span.Kind == highlight.Filler {
			d.Squiggle = color.NRGBA{R: 105, G: 168, B: 229, A: 255}
		} else {
			d.Foreground = ink[span.Kind]
		}
		out = append(out, d)
	}
	return out
}
