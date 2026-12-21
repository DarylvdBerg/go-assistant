package lights

import (
	"strings"
	"testing"

	"github.com/DarylvdBerg/go-assistant/shared/light_state"
	"github.com/DarylvdBerg/go-assistant/shared/models"
	tea "github.com/charmbracelet/bubbletea"
)

func newSizedOverview(t *testing.T, light models.Light) LightList {
	t.Helper()
	model, _ := InitLightOverview([]models.Light{light}).Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	overview, ok := model.(LightList)
	if !ok {
		t.Fatalf("Expected LightList model, got %T", model)
	}
	return overview
}

func pressKey(t *testing.T, overview LightList, k string) (LightList, tea.Cmd) {
	t.Helper()
	model, cmd := overview.keys.HandleKeyPress(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}, overview)
	result, ok := model.(LightList)
	if !ok {
		t.Fatalf("Expected LightList model, got %T", model)
	}
	return result, cmd
}

var christmasPlug = models.Light{EntityID: "switch.christmas_light", State: light_state.On, FriendlyName: "Christmas light"}

func TestBrightnessKey_Switch_ShowsHintNoPanel(t *testing.T) {
	result, cmd := pressKey(t, newSizedOverview(t, christmasPlug), "b")

	if result.brightnessPanel != nil {
		t.Error("Expected no brightness panel for a switch")
	}
	if cmd == nil {
		t.Error("Expected a command for the hint, got nil")
	}
	if !strings.Contains(result.View(), HintNotSupported) {
		t.Errorf("Expected view to contain %q", HintNotSupported)
	}
}

func TestTemperatureKey_Switch_ShowsHintNoPanel(t *testing.T) {
	result, cmd := pressKey(t, newSizedOverview(t, christmasPlug), "t")

	if result.temperaturePanel != nil {
		t.Error("Expected no temperature panel for a switch")
	}
	if cmd == nil {
		t.Error("Expected a command for the hint, got nil")
	}
	if !strings.Contains(result.View(), HintNotSupported) {
		t.Errorf("Expected view to contain %q", HintNotSupported)
	}
}

func TestBrightnessKey_Light_StillOpensPanel(t *testing.T) {
	kitchen := models.Light{EntityID: "light.kitchen", State: light_state.On, FriendlyName: "Kitchen", Brightness: 50}

	result, _ := pressKey(t, newSizedOverview(t, kitchen), "b")

	if result.brightnessPanel == nil {
		t.Error("Expected brightness panel to open for a light")
	}
}
