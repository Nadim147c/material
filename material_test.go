package material

import (
	"fmt"
	"testing"

	"github.com/Nadim147c/material/v3/color"
)

func ExampleGenerate() {
	c := color.ARGBFromHexMust("#FF0000")
	colors, _ := Generate(
		FromColor(c),
		WithDark(true),
		WithContrast(0.5),
		WithVariant(VariantExpressive),
	)
	fmt.Println(colors.Primary)
}

func TestGenerate(t *testing.T) {
	pixels := []string{"#FF1100", "#11FF00", "#1111FF", "#3F3F11", "#007755"}

	colors, err := Generate(FromHexes(pixels), WithDark(true))
	if err != nil {
		t.Errorf("failed to generate colors: %v", err)
	}
	t.Log(colors)
}

func TestCreateCustomColorTones(t *testing.T) {
	opt := CustomColorOption{
		Color: color.ARGBFromHexMust("#2E7D32"),
	}
	primary := color.ARGBFromHexMust("#6750A4")

	light := createCustomColor(opt, false, primary)
	wantLight := CustomColor{
		Color:            color.ARGBFromHexMust("#1B6D24"),
		OnColor:          color.ARGBFromHexMust("#FFFFFF"),
		ColorContainer:   color.ARGBFromHexMust("#A3F69C"),
		OnColorContainer: color.ARGBFromHexMust("#002204"),
	}
	if light != wantLight {
		t.Errorf("light custom color mismatch:\ngot:  %+v\nwant: %+v", light, wantLight)
	}

	dark := createCustomColor(opt, true, primary)
	wantDark := CustomColor{
		Color:            color.ARGBFromHexMust("#88D982"),
		OnColor:          color.ARGBFromHexMust("#003909"),
		ColorContainer:   color.ARGBFromHexMust("#005312"),
		OnColorContainer: color.ARGBFromHexMust("#A3F69C"),
	}
	if dark != wantDark {
		t.Errorf("dark custom color mismatch:\ngot:  %+v\nwant: %+v", dark, wantDark)
	}
}
