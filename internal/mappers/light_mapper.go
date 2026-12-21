package mappers

import (
	"log"
	"math"
	"slices"
	"strings"

	"github.com/DarylvdBerg/go-assistant/shared/light_state"
	"github.com/DarylvdBerg/go-assistant/shared/models"
	"github.com/DarylvdBerg/go-assistant/shared/supported_color_modes"
)

const (
	LightsPart = "light."
	SwitchPart = "switch."
)

// lightKeywords mark a switch as light-like when found in its entity ID or friendly name (English and Dutch).
var lightKeywords = []string{"light", "lamp", "licht"}

// configSwitchSuffixes mark a plug's configuration switches, which Home Assistant names after the device
// and would otherwise inherit its light keyword.
var configSwitchSuffixes = []string{"_child_lock", "_indicator", "_power_on_behavior"}

// isLightLike reports whether an entity should be listed as a light: every light, plus switches whose
// object id or friendly name contains a light keyword, unless the switch is a device configuration switch.
func isLightLike(entityID, friendlyName string) bool {
	if objectID, ok := strings.CutPrefix(entityID, LightsPart); ok {
		return objectID != ""
	}

	objectID, ok := strings.CutPrefix(entityID, SwitchPart)
	if !ok {
		return false
	}

	objectID = strings.ToLower(objectID)
	for _, suffix := range configSwitchSuffixes {
		if strings.HasSuffix(objectID, suffix) {
			return false
		}
	}

	friendlyName = strings.ToLower(friendlyName)
	for _, keyword := range lightKeywords {
		if strings.Contains(objectID, keyword) || strings.Contains(friendlyName, keyword) {
			return true
		}
	}

	return false
}

func MapToLight(entity map[string]any) *models.Light {
	id, ok := entity["entity_id"].(string)
	if !ok {
		return nil
	}

	attrs, ok := entity["attributes"].(map[string]any)
	if !ok {
		return nil
	}

	name, ok := attrs["friendly_name"].(string)
	if !ok {
		return nil
	}

	if !isLightLike(id, name) {
		return nil
	}

	stateAttr, ok := entity["state"].(string)
	if !ok {
		return nil
	}

	state := light_state.EnumValue(stateAttr)

	light := &models.Light{
		EntityID:     id,
		State:        state,
		FriendlyName: name,
	}

	if supportedModes, ok := attrs["supported_color_modes"].([]any); ok {
		light.SupportedColorModes = mapSupportedColorModes(supportedModes)
	}

	light.Brightness = mapBrightness(attrs["brightness"])

	if slices.Contains(light.SupportedColorModes, supported_color_modes.ColorTemp) {
		light.ColorTemp = mapColorTemp(attrs)
	}

	return light
}

// mapSupportedColorModes maps a list of supported color modes from any type to the SupportedColorModes enum
func mapSupportedColorModes(entries []any) []supported_color_modes.SupportedColorModes {
	modes := make([]supported_color_modes.SupportedColorModes, 0)
	for _, value := range entries {
		mode, ok := value.(string)

		if !ok {
			log.Println("Invalid type assertion for mode from supported color modes.")
			continue
		}

		colorMode := supported_color_modes.EnumValue(mode)
		if colorMode == supported_color_modes.None {
			continue
		}

		modes = append(modes, colorMode)
	}

	return modes
}

// mapBrightness maps a brightness value from 0-255 to a percentage value from 0-100.
// It returns nil when Home Assistant reports no (numeric) brightness, e.g. for a light that is off.
func mapBrightness(brightnessValue any) *int {
	var raw float64
	switch v := brightnessValue.(type) {
	case float64:
		raw = v
	case int:
		raw = float64(v)
	default:
		return nil
	}

	percentage := int(math.Round(raw / 255 * 100))
	return &percentage
}

// mapColorTemp maps color temperature attributes to a ColorTemp model
func mapColorTemp(entries map[string]any) *models.ColorTemp {
	minColorTempKelvin, ok := entries["min_color_temp_kelvin"].(float64)
	if !ok {
		log.Println("Unable to determine min_color_temp_kelvin")
		return nil
	}

	maxColorTempKelvin, ok := entries["max_color_temp_kelvin"].(float64)
	if !ok {
		log.Println("Unable to determine max_color_temp_kelvin")
		return nil
	}

	temp, ok := entries["color_temp_kelvin"].(float64)
	if !ok {
		temp = minColorTempKelvin
	}

	return &models.ColorTemp{
		MinTemp: int(minColorTempKelvin),
		MaxTemp: int(maxColorTempKelvin),
		Temp:    int(temp),
	}
}
