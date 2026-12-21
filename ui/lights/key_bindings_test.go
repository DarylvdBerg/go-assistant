package lights

import (
	"errors"
	"strings"
	"testing"

	"github.com/DarylvdBerg/go-assistant/shared/light_state"
	"github.com/DarylvdBerg/go-assistant/shared/models"
	"github.com/DarylvdBerg/go-assistant/shared/supported_color_modes"
	tea "github.com/charmbracelet/bubbletea"
)

func stubFetchLight(t *testing.T, light *models.Light, err error) {
	t.Helper()
	original := fetchLight
	fetchLight = func(string) (*models.Light, error) { return light, err }
	t.Cleanup(func() { fetchLight = original })
}

func newOverview(t *testing.T, light models.Light) LightList {
	t.Helper()
	overview := InitLightOverview([]models.Light{light})
	model, _ := overview.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	overview = model.(LightList)
	overview.list.Select(0)
	return overview
}

func pressKey(t *testing.T, overview LightList, k string) (LightList, tea.Cmd) {
	t.Helper()
	model, cmd := overview.keys.HandleKeyPress(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}, overview)
	result, ok := model.(LightList)
	if !ok {
		t.Fatalf("Expected HandleKeyPress to return a LightList, got %T", model)
	}
	return result, cmd
}

var christmasPlug = models.Light{EntityID: "switch.christmas_light", State: light_state.On, FriendlyName: "Christmas light"}

func TestBrightnessKey_Switch_ShowsHintNoPanel(t *testing.T) {
	stubFetchLight(t, nil, errors.New("must not be called for a switch"))
	result, cmd := pressKey(t, newOverview(t, christmasPlug), "b")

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
	stubFetchLight(t, nil, errors.New("must not be called for a switch"))
	result, cmd := pressKey(t, newOverview(t, christmasPlug), "t")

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
	kitchen := brightnessLight(light_state.On, intPtr(50))
	stubFetchLight(t, &kitchen, nil)

	result, _ := pressKey(t, newOverview(t, kitchen), "b")

	if result.brightnessPanel == nil {
		t.Error("Expected brightness panel to open for a light")
	}
}

func brightnessLight(state light_state.State, brightness *int) models.Light {
	return models.Light{
		EntityID:            "light.kitchen",
		State:               state,
		FriendlyName:        "Kitchen",
		Brightness:          brightness,
		SupportedColorModes: []supported_color_modes.SupportedColorModes{supported_color_modes.Brightness},
	}
}

func assertHintShown(t *testing.T, overview LightList, cmd tea.Cmd, hint string) {
	t.Helper()
	if cmd == nil {
		t.Errorf("Expected a status message command, got nil")
	}
	if !strings.Contains(overview.View(), hint) {
		t.Errorf("Expected view to contain hint %q", hint)
	}
}

func TestBrightnessKey_OffLight_BlocksWithHint(t *testing.T) {
	fresh := brightnessLight(light_state.Off, nil)
	stubFetchLight(t, &fresh, nil)
	overview := newOverview(t, brightnessLight(light_state.Off, nil))

	overview, cmd := pressKey(t, overview, "b")

	if overview.brightnessPanel != nil {
		t.Errorf("Expected no brightness panel for an off light")
	}
	assertHintShown(t, overview, cmd, HintTurnOnForBrightness)
}

func TestBrightnessKey_OnLight_OpensPanelWithFreshValue(t *testing.T) {
	fresh := brightnessLight(light_state.On, intPtr(70))
	stubFetchLight(t, &fresh, nil)
	overview := newOverview(t, brightnessLight(light_state.Off, nil))

	overview, _ = pressKey(t, overview, "b")

	if overview.brightnessPanel == nil {
		t.Fatalf("Expected a brightness panel to open")
	}
	if b := overview.brightnessPanel.Light.Brightness; b == nil || *b != 70 {
		t.Errorf("Expected panel brightness 70, got %v", b)
	}

	item := overview.getSelectedLight()
	if item.State != light_state.On {
		t.Errorf("Expected list item state On, got %s", item.State.StringValue())
	}
	if item.Brightness == nil || *item.Brightness != 70 {
		t.Errorf("Expected list item brightness 70, got %v", item.Brightness)
	}
}

func TestBrightnessKey_OnLightWithoutBrightness_BlocksWithHint(t *testing.T) {
	fresh := brightnessLight(light_state.On, nil)
	stubFetchLight(t, &fresh, nil)
	overview := newOverview(t, brightnessLight(light_state.On, nil))

	overview, cmd := pressKey(t, overview, "b")

	if overview.brightnessPanel != nil {
		t.Errorf("Expected no brightness panel for a light without brightness")
	}
	assertHintShown(t, overview, cmd, HintNoBrightnessControl)
}

func TestBrightnessKey_FetchError_BlocksWithHint(t *testing.T) {
	stubFetchLight(t, nil, errors.New("boom"))
	overview := newOverview(t, brightnessLight(light_state.On, intPtr(50)))

	overview, cmd := pressKey(t, overview, "b")

	if overview.brightnessPanel != nil {
		t.Errorf("Expected no brightness panel when the fetch fails")
	}
	assertHintShown(t, overview, cmd, HintReadFailed)
}

func temperatureLight(colorTemp *models.ColorTemp) models.Light {
	return models.Light{
		EntityID:            "light.kitchen",
		State:               light_state.On,
		FriendlyName:        "Kitchen",
		Brightness:          intPtr(50),
		SupportedColorModes: []supported_color_modes.SupportedColorModes{supported_color_modes.ColorTemp},
		ColorTemp:           colorTemp,
	}
}

func TestTemperatureKey_FreshColorTempNil_NoPanelNoPanic(t *testing.T) {
	fresh := temperatureLight(nil)
	stubFetchLight(t, &fresh, nil)
	overview := newOverview(t, temperatureLight(&models.ColorTemp{MinTemp: 2000, Temp: 3000, MaxTemp: 6500}))

	overview, _ = pressKey(t, overview, "t")

	if overview.temperaturePanel != nil {
		t.Errorf("Expected no temperature panel when the fresh light has no color temperature")
	}
}

func TestTemperatureKey_OpensPanelWithFreshTemp(t *testing.T) {
	fresh := temperatureLight(&models.ColorTemp{MinTemp: 2000, Temp: 3500, MaxTemp: 6500})
	stubFetchLight(t, &fresh, nil)
	overview := newOverview(t, temperatureLight(&models.ColorTemp{MinTemp: 2000, Temp: 2000, MaxTemp: 6500}))

	overview, _ = pressKey(t, overview, "t")

	if overview.temperaturePanel == nil {
		t.Fatalf("Expected a temperature panel to open")
	}
	if got := overview.temperaturePanel.Light.ColorTemp.Temp; got != 3500 {
		t.Errorf("Expected panel temperature 3500, got %d", got)
	}
}

func TestTemperatureKey_FetchError_BlocksWithHint(t *testing.T) {
	stubFetchLight(t, nil, errors.New("boom"))
	overview := newOverview(t, temperatureLight(&models.ColorTemp{MinTemp: 2000, Temp: 3000, MaxTemp: 6500}))

	overview, cmd := pressKey(t, overview, "t")

	if overview.temperaturePanel != nil {
		t.Errorf("Expected no temperature panel when the fetch fails")
	}
	assertHintShown(t, overview, cmd, HintReadFailed)
}
