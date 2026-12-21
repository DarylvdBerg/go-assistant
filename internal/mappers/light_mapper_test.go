package mappers

import (
	"math"
	"testing"

	"github.com/DarylvdBerg/go-assistant/shared/light_state"
	"github.com/DarylvdBerg/go-assistant/shared/supported_color_modes"
)

func TestMapSupportedColorModes_NoSupportedModes_EmptyList(t *testing.T) {
	entries := []any{
		"invalid_mode",
		"another_invalid_mode",
	}

	modes := mapSupportedColorModes(entries)

	if len(modes) != 0 {
		t.Errorf("Expected 0 supported color modes, got %d", len(modes))
	}
}

func TestMapSupportedColorModes_SupportedModes_Contains_Brightness(t *testing.T) {
	entries := []any{
		"brightness",
	}

	modes := mapSupportedColorModes(entries)

	if len(modes) != 1 {
		t.Errorf("Expected 1 supported color mode, got %d", len(modes))
	}

	if modes[0] != supported_color_modes.Brightness {
		t.Errorf("Expected supported color mode to be Brightness, got %v", modes[0])
	}
}

func TestMapBrightness_NumericValues_ReturnsRoundedPercentage(t *testing.T) {
	cases := []struct {
		name  string
		input any
		want  int
	}{
		{"float 128", 128.0, 50},
		{"float 127", 127.0, 50},
		{"int 64", 64, 25},
		{"float 255", 255.0, 100},
		{"float 1", 1.0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := mapBrightness(tc.input)
			if got == nil {
				t.Fatalf("Expected brightness %d, got nil", tc.want)
			}
			if *got != tc.want {
				t.Errorf("Expected brightness %d, got %d", tc.want, *got)
			}
		})
	}
}

func TestMapBrightness_StringValue_ReturnsNil(t *testing.T) {
	if got := mapBrightness("78"); got != nil {
		t.Errorf("Expected nil for invalid type, got %d", *got)
	}
}

func TestMapBrightness_NilValue_ReturnsNil(t *testing.T) {
	if got := mapBrightness(nil); got != nil {
		t.Errorf("Expected nil for nil value, got %d", *got)
	}
}

func TestMapBrightness_RoundTrip(t *testing.T) {
	for p := 0; p <= 100; p++ {
		haValue := math.Round(float64(p) * 255 / 100)
		got := mapBrightness(haValue)
		if got == nil || *got != p {
			t.Errorf("Round trip for %d%% (HA %v) failed, got %v", p, haValue, got)
		}
	}
}

func TestMapToLight_OffLight_BrightnessNil(t *testing.T) {
	entity := map[string]any{
		"entity_id": "light.kitchen",
		"state":     "off",
		"attributes": map[string]any{
			"friendly_name":         "Kitchen",
			"brightness":            nil,
			"supported_color_modes": []any{"brightness"},
		},
	}

	light := MapToLight(entity)
	if light == nil {
		t.Fatalf("Expected a light, got nil")
	}
	if light.Brightness != nil {
		t.Errorf("Expected Brightness to be nil, got %d", *light.Brightness)
	}
}

func TestMapToLight_OnLight_BrightnessMapped(t *testing.T) {
	entity := map[string]any{
		"entity_id": "light.kitchen",
		"state":     "on",
		"attributes": map[string]any{
			"friendly_name":         "Kitchen",
			"brightness":            128.0,
			"supported_color_modes": []any{"brightness"},
		},
	}

	light := MapToLight(entity)
	if light == nil {
		t.Fatalf("Expected a light, got nil")
	}
	if light.Brightness == nil || *light.Brightness != 50 {
		t.Errorf("Expected Brightness to be 50, got %v", light.Brightness)
	}
}

func TestMapColorTemp_NoMinTemp_ReturnNil(t *testing.T) {
	attrs := map[string]any{
		"max_color_temp_kelvin": 284.4,
	}

	colorTemp := mapColorTemp(attrs)

	if colorTemp != nil {
		t.Errorf("Expected colorTemp to be nil when min_color_temp_kelvin is missing")
	}
}

func TestMapColorTemp_NoMaxTemp_ReturnNil(t *testing.T) {
	attrs := map[string]any{
		"min_color_temp_kelvin": 184.4,
	}

	colorTemp := mapColorTemp(attrs)

	if colorTemp != nil {
		t.Errorf("Expected colorTemp to be nil when max_color_temp_kelvin is missing")
	}
}

func TestIsLightLike(t *testing.T) {
	tests := []struct {
		id   string
		name string
		want bool
	}{
		{"light.kitchen", "Kitchen", true},
		{"light.", "x", false},
		{"switch.christmas_light", "Christmas tree", true},
		{"switch.ikea_of_sweden_grillplats_plug", "Living room lamp", true},
		{"switch.ikea_of_sweden_grillplats_plug", "IKEA of Sweden GRILLPLATS plug", false},
		{"switch.kerst", "Kerst LICHT", true},
		{"switch.hal", "Hal Verlichting", true},
		{"switch.woonkamer", "Staande Lampen", true},
		{"switch.ikea_of_sweden_grillplats_plug_child_lock", "Grillplats plug Child lock", false},
		{"switch.ikea_of_sweden_grillplats_plug_child_lock", "Living room lamp Child lock", false},
		{"switch.christmas_light_child_lock", "Christmas light Child lock", false},
		{"switch.christmas_light_led", "Christmas light LED", true},
		{"switch.christmas_light_led_indicator", "Christmas light LED indicator", false},
		{"switch.coffee_machine", "Coffee machine", false},
		{"sensor.lamp_power", "Lamp power", false},
		{"binary_sensor.light_motion", "Light motion", false},
		{"automation.lights_off", "Lights off", false},
	}

	for _, tt := range tests {
		t.Run(tt.id+"/"+tt.name, func(t *testing.T) {
			if got := isLightLike(tt.id, tt.name); got != tt.want {
				t.Errorf("isLightLike(%q, %q) = %v, want %v", tt.id, tt.name, got, tt.want)
			}
		})
	}
}

func TestMapToLight_LightLikeSwitch_Mapped(t *testing.T) {
	entity := map[string]any{
		"entity_id": "switch.christmas_light",
		"state":     "on",
		"attributes": map[string]any{
			"friendly_name": "Christmas light",
		},
	}

	light := MapToLight(entity)

	if light == nil {
		t.Fatal("Expected light-like switch to be mapped, got nil")
	}
	if light.State != light_state.On {
		t.Errorf("Expected state to be On, got %v", light.State)
	}
	if !light.IsSwitch() {
		t.Errorf("Expected IsSwitch to be true for %s", light.EntityID)
	}
	if len(light.SupportedColorModes) != 0 {
		t.Errorf("Expected no supported color modes, got %d", len(light.SupportedColorModes))
	}
	if light.ColorTemp != nil {
		t.Errorf("Expected ColorTemp to be nil for a switch")
	}
}

func TestMapToLight_PlainSwitch_Nil(t *testing.T) {
	entity := map[string]any{
		"entity_id": "switch.coffee_machine",
		"state":     "on",
		"attributes": map[string]any{
			"friendly_name": "Coffee machine",
		},
	}

	if light := MapToLight(entity); light != nil {
		t.Errorf("Expected plain switch to be skipped, got %+v", light)
	}
}

func TestMapToLight_Light_StillMapped(t *testing.T) {
	entity := map[string]any{
		"entity_id": "light.kitchen",
		"state":     "off",
		"attributes": map[string]any{
			"friendly_name": "Kitchen",
		},
	}

	light := MapToLight(entity)

	if light == nil {
		t.Fatal("Expected light to be mapped, got nil")
	}
	if light.EntityID != "light.kitchen" {
		t.Errorf("Expected entity id light.kitchen, got %s", light.EntityID)
	}
	if light.IsSwitch() {
		t.Errorf("Expected IsSwitch to be false for a light")
	}
}
