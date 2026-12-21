package lights

import (
	"slices"

	"github.com/DarylvdBerg/go-assistant/shared/light_state"
	"github.com/DarylvdBerg/go-assistant/shared/models"
	"github.com/DarylvdBerg/go-assistant/shared/supported_color_modes"
	"github.com/DarylvdBerg/go-assistant/ui/lights/brightness"
	"github.com/DarylvdBerg/go-assistant/ui/lights/temperature"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

type KeyBindings struct {
	toggleLight        key.Binding
	brightnessControl  key.Binding
	temperatureControl key.Binding
}

// Hints shown in the list's status bar when a panel cannot be opened.
const (
	HintNotSupported        = "Not supported for this device"
	HintTurnOnForBrightness = "Turn the light on to adjust brightness"
	HintNoBrightnessControl = "This light has no brightness control"
	HintReadFailed          = "Could not read light state from Home Assistant"
)

var TurnOnAction = "turn_" + light_state.On.StringValue()
var TurnOffAction = "turn_" + light_state.Off.StringValue()

func NewLightListKeyMap() *KeyBindings {
	return &KeyBindings{
		toggleLight: key.NewBinding(
			key.WithKeys("p"),
			key.WithHelp("p", "Toggle on/off"),
		),
		brightnessControl: key.NewBinding(
			key.WithKeys("b"),
			key.WithHelp("b", "Open brightness control"),
		),
		temperatureControl: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "Open temperature control"),
		),
	}
}

func (l *KeyBindings) HandleKeyPress(input tea.KeyMsg, lightList LightList) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(input, l.toggleLight):
		light := lightList.getSelectedLight()
		toggleLight(light)
		lightList.updateLightState(light)
		return lightList, nil
	case key.Matches(input, l.brightnessControl):
		light, ok := l.getLight(lightList)
		if !ok {
			return lightList, nil
		}

		if light.IsSwitch() {
			return lightList, lightList.showHint(HintNotSupported)
		}

		fresh, cmd, ok := refreshLight(&lightList, light.EntityID)
		if !ok {
			return lightList, cmd
		}

		if fresh.Brightness == nil {
			if fresh.State == light_state.On {
				return lightList, lightList.showHint(HintNoBrightnessControl)
			}
			return lightList, lightList.showHint(HintTurnOnForBrightness)
		}

		dialog := brightness.InitializeNewBrightnessPanel(*fresh)
		dialog.OnApply = lightList.updateLightState

		lightList.brightnessPanel = dialog
		return lightList, nil
	case key.Matches(input, l.temperatureControl):
		light, ok := l.getLight(lightList)
		if !ok {
			return lightList, nil
		}

		if light.IsSwitch() {
			return lightList, lightList.showHint(HintNotSupported)
		}

		fresh, cmd, ok := refreshLight(&lightList, light.EntityID)
		if !ok {
			return lightList, cmd
		}

		if !slices.Contains(fresh.SupportedColorModes, supported_color_modes.ColorTemp) || fresh.ColorTemp == nil {
			return lightList, nil
		}

		dialog := temperature.InitializeNewTemperaturePanel(*fresh)
		dialog.OnApply = lightList.updateLightState

		lightList.temperaturePanel = dialog
		return lightList, nil
	}

	var cmd tea.Cmd
	lightList.list, cmd = lightList.list.Update(input)
	return lightList, cmd
}

func (l *KeyBindings) getLight(lightList LightList) (*models.Light, bool) {
	light := lightList.getSelectedLight()
	if light == nil {
		return nil, false
	}

	if light.State == light_state.Unavailable {
		return nil, false
	}
	return light, true
}

// refreshLight re-reads the light from Home Assistant and updates its list item.
// It returns ok=false when no panel should be opened, together with a hint command if there is one to show.
func refreshLight(lightList *LightList, entityID string) (*models.Light, tea.Cmd, bool) {
	fresh, err := fetchLight(entityID)
	if err != nil {
		return nil, lightList.showHint(HintReadFailed), false
	}

	lightList.updateLightState(fresh)

	if fresh.State == light_state.Unavailable {
		return nil, nil, false
	}

	return fresh, nil, true
}
