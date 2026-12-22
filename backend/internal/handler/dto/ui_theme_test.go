package dto

import (
	"fmt"
	"testing"
)

func TestNormalizeUIThemeConfig(t *testing.T) {
	if got := NormalizeUIThemeConfig(nil); got != nil {
		t.Fatalf("expected nil for nil input, got %+v", got)
	}

	in := &UIThemeConfig{
		ActiveTemplateID: "  ",
		ActiveStyle: UIThemePreset{
			ID:                 " silk-pastel ",
			Name:               "  Pastel Silk ",
			BaseStyle:          "silk-pastel",
			AccentColor:        " #5B47C9 ",
			PrimaryButtonStyle: "invalid-btn",
			RadiusScale:        "invalid-radius",
			SurfaceGradient:    true,
			GlassBlur:          true,
			DefaultColorMode:   "invalid-mode",
		},
		CustomTemplates: []UIThemePreset{
			{
				ID:                 "dup-1",
				Name:               "First",
				BaseStyle:          "silk-pure",
				AccentColor:        "not-a-color",
				PrimaryButtonStyle: "inverse",
				RadiusScale:        "silk",
				DefaultColorMode:   "light",
			},
			{
				ID:                 "dup-1",
				Name:               "Duplicate should be skipped",
				BaseStyle:          "default",
				AccentColor:        "#14b8a6",
				PrimaryButtonStyle: "accent",
				RadiusScale:        "standard",
				DefaultColorMode:   "dark",
			},
		},
	}

	got := NormalizeUIThemeConfig(in)
	if got == nil {
		t.Fatal("expected non-nil normalized config")
	}
	if got.ActiveTemplateID != "silk-pastel" {
		t.Fatalf("expected ActiveTemplateID=silk-pastel, got %q", got.ActiveTemplateID)
	}
	if got.ActiveStyle.AccentColor != "#5b47c9" {
		t.Fatalf("expected normalized lowercase hex #5b47c9, got %q", got.ActiveStyle.AccentColor)
	}
	if got.ActiveStyle.PrimaryButtonStyle != "inverse" {
		t.Fatalf("expected silk fallback button style=inverse, got %q", got.ActiveStyle.PrimaryButtonStyle)
	}
	if got.ActiveStyle.RadiusScale != "silk" {
		t.Fatalf("expected silk fallback radius=silk, got %q", got.ActiveStyle.RadiusScale)
	}
	if got.ActiveStyle.DefaultColorMode != "system" {
		t.Fatalf("expected fallback default_color_mode=system, got %q", got.ActiveStyle.DefaultColorMode)
	}
	if got.ActiveStyle.HomeLayout != "chatbot-hero" {
		t.Fatalf("expected fallback home_layout=chatbot-hero for silk-pastel, got %q", got.ActiveStyle.HomeLayout)
	}
	if got.ActiveStyle.ShellLayout != "floating" {
		t.Fatalf("expected fallback shell_layout=floating for silk-pastel, got %q", got.ActiveStyle.ShellLayout)
	}
	if got.ActiveStyle.AuthLayout != "split" {
		t.Fatalf("expected fallback auth_layout=split for silk-pastel, got %q", got.ActiveStyle.AuthLayout)
	}
	if got.ActiveStyle.ContentWidth != "contained" {
		t.Fatalf("expected fallback content_width=contained for silk-pastel, got %q", got.ActiveStyle.ContentWidth)
	}
	if len(got.CustomTemplates) != 1 {
		t.Fatalf("expected 1 deduplicated custom template, got %d", len(got.CustomTemplates))
	}
	if got.CustomTemplates[0].AccentColor != "#5b47c9" {
		t.Fatalf("expected invalid hex under silk-pure to fall back to #5b47c9, got %q", got.CustomTemplates[0].AccentColor)
	}
}

func TestNormalizeUIThemeConfigMaxCustomTemplates(t *testing.T) {
	many := make([]UIThemePreset, 0, 25)
	for i := 0; i < 25; i++ {
		many = append(many, UIThemePreset{
			ID:                 fmt.Sprintf("custom-%d", i),
			Name:               fmt.Sprintf("Custom %d", i),
			BaseStyle:          "default",
			AccentColor:        "#14b8a6",
			PrimaryButtonStyle: "accent",
			RadiusScale:        "standard",
			DefaultColorMode:   "system",
		})
	}
	got := NormalizeUIThemeConfig(&UIThemeConfig{
		ActiveTemplateID: "default",
		ActiveStyle:      UIThemePreset{BaseStyle: "default"},
		CustomTemplates:  many,
	})
	if len(got.CustomTemplates) != 20 {
		t.Fatalf("expected max 20 custom templates, got %d", len(got.CustomTemplates))
	}
}

func TestParseUIThemeConfig(t *testing.T) {
	if got := ParseUIThemeConfig(""); got != nil {
		t.Fatalf("expected nil for empty string, got %+v", got)
	}
	if got := ParseUIThemeConfig("{bad json"); got != nil {
		t.Fatalf("expected nil for invalid json, got %+v", got)
	}
	raw := `{"active_template_id":"silk-pastel","active_style":{"id":"silk-pastel","name":"Silk","base_style":"silk-pastel","accent_color":"#5b47c9","primary_button_style":"inverse","radius_scale":"silk","surface_gradient":true,"glass_blur":true,"default_color_mode":"light"},"custom_templates":[]}`
	got := ParseUIThemeConfig(raw)
	if got == nil || got.ActiveTemplateID != "silk-pastel" || got.ActiveStyle.BaseStyle != "silk-pastel" {
		t.Fatalf("unexpected parsed result: %+v", got)
	}
}
