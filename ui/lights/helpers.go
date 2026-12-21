package lights

import (
	"log"

	"github.com/DarylvdBerg/go-assistant/internal/homeassistant"
	"github.com/DarylvdBerg/go-assistant/shared/light_state"
	"github.com/DarylvdBerg/go-assistant/shared/models"
	"github.com/DarylvdBerg/go-assistant/ui/style"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// fetchLight re-reads a single light from Home Assistant. Variable so tests can replace it.
var fetchLight = func(entityID string) (*models.Light, error) {
	return homeassistant.GetClient().GetLight(entityID)
}

// showHint shows a short status message in the list's title bar.
func (e *LightList) showHint(msg string) tea.Cmd { return e.list.NewStatusMessage(msg) }

func (e LightList) getSelectedLight() *models.Light {
	selectedItem := e.list.SelectedItem()
	if selectedItem == nil {
		return nil
	}

	light, ok := selectedItem.(models.Light)
	if !ok {
		return nil
	}

	return &light
}

func toggleLight(light *models.Light) {
	var action string
	if light.State == light_state.On {
		action = TurnOffAction
		light.State = light_state.Off
	} else {
		action = TurnOnAction
		light.State = light_state.On
	}

	err := homeassistant.GetClient().ToggleLightState(light.EntityID, action)
	if err != nil {
		log.Fatal("failed to toggle light state: ", err)
	}
}

func (e LightList) updateLightState(updatedLight *models.Light) {
	items := e.list.Items()
	for i, item := range items {
		if light, ok := item.(models.Light); ok {
			if light.EntityID == updatedLight.EntityID {
				// Update the light's state
				light.State = updatedLight.State
				light.Brightness = updatedLight.Brightness
				light.ColorTemp = updatedLight.ColorTemp
				// Replace the item in the list
				e.list.SetItem(i, light)
				break
			}
		}
	}
}

func initializeLightList(lights []models.Light) list.Model {
	items := make([]list.Item, 0)

	for _, s := range lights {
		items = append(items, s)
	}

	return list.New(items, style.NewOverviewStyleDelegate(), 0, 0)
}
