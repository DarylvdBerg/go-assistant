package models

import (
	"strings"

	"github.com/DarylvdBerg/go-assistant/shared/light_state"
	"github.com/DarylvdBerg/go-assistant/shared/supported_color_modes"
)

type Light struct {
	// EntityID is the unique identifier of the light
	EntityID string
	// State indicates the current state of the light (on/off/unavailable)
	State light_state.State
	// FriendlyName is the human-readable name of the light
	FriendlyName string
	// Brightness indicates the brightness of the light as a percentage from 0-100, nil when Home Assistant reports none (e.g. the light is off)
	Brightness *int
	// SupportedColorModes indicates which color modes the light supports
	SupportedColorModes []supported_color_modes.SupportedColorModes
	// ColorTemp holds information about the color temperature of the light, nil if the light does not support color temperature
	ColorTemp *ColorTemp
}

type ColorTemp struct {
	// MinTemp indicates the minimum temperature the light supports in kelvin
	MinTemp int
	// Temp indicates the current temperature the light is set to in kelvin, pointer value because the api can return nil when the light is in a State.Off state.
	Temp int
	// MaxTemp indicates the maximum temperature the light supports in kelvin
	MaxTemp int
}

func (l Light) Title() string       { return l.FriendlyName }
func (l Light) Description() string { return "" }
func (l Light) FilterValue() string { return l.FriendlyName }

// Domain returns the Home Assistant domain of the entity, the part of EntityID before the first ".".
func (l Light) Domain() string {
	domain, _, found := strings.Cut(l.EntityID, ".")
	if !found {
		return ""
	}
	return domain
}

// IsSwitch reports whether the entity is a switch (e.g. a smart plug with a lamp attached).
func (l Light) IsSwitch() bool { return l.Domain() == "switch" }
