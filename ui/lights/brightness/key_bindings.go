package brightness

import (
	"log"

	"github.com/DarylvdBerg/go-assistant/internal/homeassistant"
	"github.com/DarylvdBerg/go-assistant/shared/light_state"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

type KeyBindings struct {
	applyBrightness key.Binding
	cancel          key.Binding
	increaseByTen   key.Binding
	decreaseByTen   key.Binding
	increaseByFive  key.Binding
	decreaseByFive  key.Binding
}

func NewBrightnessKeyBindings() *KeyBindings {
	return &KeyBindings{
		applyBrightness: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "Apply brightness"),
		),
		cancel: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "Quit panel"),
		),
		increaseByTen: key.NewBinding(
			key.WithKeys("right"),
			key.WithHelp("→", "Increase brightness by 10%"),
		),
		decreaseByTen: key.NewBinding(
			key.WithKeys("left"),
			key.WithHelp("←", "Decrease brightness by 10%"),
		),
		increaseByFive: key.NewBinding(
			key.WithKeys("k"),
			key.WithHelp("k", "Increase brightness by 5%"),
		),
		decreaseByFive: key.NewBinding(
			key.WithKeys("j"),
			key.WithHelp("j", "Decrease brightness by 5%"),
		),
	}
}
func (b KeyBindings) HandleKeyPress(input tea.KeyMsg, panel Panel) (Panel, tea.Cmd) {
	if !panel.IsOpen {
		return panel, nil
	}

	switch {
	case key.Matches(input, b.cancel):
		panel.IsOpen = false
		return panel, nil
	case key.Matches(input, b.applyBrightness):
		err := homeassistant.GetClient().ChangeBrightness(panel.Light.EntityID, uint8(*panel.Light.Brightness))

		if err != nil {
			log.Printf("failed to change brightness: %v", err)
		}

		panel.Light.State = light_state.On
		if panel.OnApply != nil {
			panel.OnApply(panel.Light)
		}
		panel.IsOpen = false
		return panel, nil
	case key.Matches(input, b.increaseByTen):
		if *panel.Light.Brightness >= 100 {
			*panel.Light.Brightness = 100
			return panel, nil
		}
		*panel.Light.Brightness += 10
		return panel, nil
	case key.Matches(input, b.decreaseByTen):
		if *panel.Light.Brightness <= 0 {
			*panel.Light.Brightness = 0
			return panel, nil
		}
		*panel.Light.Brightness -= 10
		return panel, nil

	case key.Matches(input, b.increaseByFive):
		if *panel.Light.Brightness >= 100 {
			*panel.Light.Brightness = 100
			return panel, nil
		}
		*panel.Light.Brightness += 5
		return panel, nil
	case key.Matches(input, b.decreaseByFive):
		if *panel.Light.Brightness <= 0 {
			*panel.Light.Brightness = 0
			return panel, nil
		}
		*panel.Light.Brightness -= 5
		return panel, nil
	}

	var cmd tea.Cmd
	return panel, cmd
}
