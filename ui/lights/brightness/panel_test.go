package brightness

import (
	"reflect"
	"testing"

	"github.com/DarylvdBerg/go-assistant/shared/light_state"
	"github.com/DarylvdBerg/go-assistant/shared/models"
	tea "github.com/charmbracelet/bubbletea"
)

func TestNewBrightnessPanel(t *testing.T) {
	brightnessValue := 75
	light := models.Light{
		EntityID: "1", State: light_state.On, FriendlyName: "Living Room Light", Brightness: &brightnessValue,
	}

	panel := InitializeNewBrightnessPanel(light)

	if panel == nil {
		t.Fatalf("InitializeNewBrightnessPanel() returned nil")
	}

	if !reflect.DeepEqual(&light, panel.Light) {
		t.Errorf("InitializeNewBrightnessPanel() = %v, want %v", panel, light)
	}

	if panel.keys == nil {
		t.Errorf("InitializeNewBrightnessPanel() keys not initialized")
	}
}

func newLight(brightness int) models.Light {
	return models.Light{
		EntityID: "light.kitchen", State: light_state.On, FriendlyName: "Kitchen", Brightness: &brightness,
	}
}

func TestNewBrightnessPanel_ClonesBrightness(t *testing.T) {
	light := newLight(40)

	panel := InitializeNewBrightnessPanel(light)

	if panel.Light.Brightness == nil || *panel.Light.Brightness != 40 {
		t.Fatalf("Expected panel brightness 40, got %v", panel.Light.Brightness)
	}
	if panel.Light.Brightness == light.Brightness {
		t.Errorf("Expected panel to own its brightness pointer, but it shares the original")
	}
}

func TestBrightnessPanel_ChangeThenCancel_DoesNotTouchOriginal(t *testing.T) {
	light := newLight(40)
	panel := *InitializeNewBrightnessPanel(light)

	panel, _ = panel.Update(tea.KeyMsg{Type: tea.KeyRight})
	panel, _ = panel.Update(tea.KeyMsg{Type: tea.KeyEsc})

	if *light.Brightness != 40 {
		t.Errorf("Expected original brightness to stay 40, got %d", *light.Brightness)
	}
	if panel.IsOpen {
		t.Errorf("Expected panel to be closed after esc")
	}
}

func TestBrightnessPanel_StepClamps(t *testing.T) {
	high := *InitializeNewBrightnessPanel(newLight(95))
	high, _ = high.Update(tea.KeyMsg{Type: tea.KeyRight})
	if *high.Light.Brightness != 100 {
		t.Errorf("Expected 95 + 10 to clamp to 100, got %d", *high.Light.Brightness)
	}

	low := *InitializeNewBrightnessPanel(newLight(5))
	low, _ = low.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if *low.Light.Brightness != 0 {
		t.Errorf("Expected 5 - 10 to clamp to 0, got %d", *low.Light.Brightness)
	}
}
