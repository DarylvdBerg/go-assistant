package homeassistant

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DarylvdBerg/go-assistant/internal/client"
	"github.com/DarylvdBerg/go-assistant/shared/light_state"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *HaClient {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &HaClient{Client: &client.Client{BaseUrl: srv.URL, Token: "t", HTTPClient: srv.Client()}}
}

func assertToggleRequest(t *testing.T, entityID, action, wantPath string) {
	t.Helper()
	called := false
	hc := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}
		if r.URL.Path != wantPath {
			t.Errorf("Expected path %s, got %s", wantPath, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("Failed to decode body: %v", err)
		}
		if body["entity_id"] != entityID {
			t.Errorf("Expected entity_id %s, got %v", entityID, body["entity_id"])
		}
		w.WriteHeader(http.StatusOK)
	})

	if err := hc.ToggleLightState(entityID, action); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if !called {
		t.Fatal("Expected Home Assistant to be called")
	}
}

func TestToggleLightState_Switch_UsesSwitchService(t *testing.T) {
	assertToggleRequest(t, "switch.christmas_light", "turn_on", "/api/services/switch/turn_on")
}

func TestToggleLightState_Light_UsesLightService(t *testing.T) {
	assertToggleRequest(t, "light.kitchen", "turn_off", "/api/services/light/turn_off")
}

func TestToggleLightState_UnknownDomain_ErrorsWithoutRequest(t *testing.T) {
	called := false
	hc := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	if err := hc.ToggleLightState("sensor.x", "turn_on"); err == nil {
		t.Error("Expected an error for an unsupported domain")
	}
	if called {
		t.Error("Expected no request to be sent for an unsupported domain")
	}
}

func TestListLights_IncludesLightLikeSwitches(t *testing.T) {
	states := `[
		{"entity_id":"light.kitchen","state":"on","attributes":{"friendly_name":"Kitchen"}},
		{"entity_id":"switch.christmas_light","state":"off","attributes":{"friendly_name":"Christmas tree"}},
		{"entity_id":"switch.ikea_of_sweden_grillplats_plug","state":"on","attributes":{"friendly_name":"Living room lamp"}},
		{"entity_id":"switch.coffee_machine","state":"on","attributes":{"friendly_name":"Coffee machine"}},
		{"entity_id":"sensor.lamp_power","state":"12","attributes":{"friendly_name":"Lamp power"}}
	]`
	hc := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != ListLightsPath {
			t.Errorf("Expected path %s, got %s", ListLightsPath, r.URL.Path)
		}
		_, _ = w.Write([]byte(states))
	})

	lights, err := hc.ListLights()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	want := []string{"light.kitchen", "switch.christmas_light", "switch.ikea_of_sweden_grillplats_plug"}
	if len(lights) != len(want) {
		t.Fatalf("Expected %d lights, got %d: %+v", len(want), len(lights), lights)
	}
	for i, id := range want {
		if lights[i].EntityID != id {
			t.Errorf("Expected lights[%d] to be %s, got %s", i, id, lights[i].EntityID)
		}
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, v any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Errorf("failed to encode response: %v", err)
	}
}

func lightEntity(state string, brightness any) map[string]any {
	return map[string]any{
		"entity_id": "light.kitchen",
		"state":     state,
		"attributes": map[string]any{
			"friendly_name":         "Kitchen",
			"brightness":            brightness,
			"supported_color_modes": []any{"brightness"},
		},
	}
}

func TestGetLight_ReturnsMappedLight(t *testing.T) {
	hc := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Expected method GET, got %s", r.Method)
		}
		if r.URL.Path != "/api/states/light.kitchen" {
			t.Errorf("Expected path /api/states/light.kitchen, got %s", r.URL.Path)
		}
		writeJSON(t, w, lightEntity("on", 128))
	})

	light, err := hc.GetLight("light.kitchen")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if light == nil {
		t.Fatalf("Expected a light, got nil")
	}
	if light.Brightness == nil || *light.Brightness != 50 {
		t.Errorf("Expected Brightness 50, got %v", light.Brightness)
	}
	if light.State != light_state.On {
		t.Errorf("Expected state On, got %s", light.State.StringValue())
	}
}

func TestGetLight_OffLight_BrightnessNil(t *testing.T) {
	hc := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, lightEntity("off", nil))
	})

	light, err := hc.GetLight("light.kitchen")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if light == nil {
		t.Fatalf("Expected a light, got nil")
	}
	if light.Brightness != nil {
		t.Errorf("Expected Brightness nil, got %d", *light.Brightness)
	}
	if light.State != light_state.Off {
		t.Errorf("Expected state Off, got %s", light.State.StringValue())
	}
}

func TestGetLight_NotFound_ReturnsError(t *testing.T) {
	hc := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"Entity not found."}`, http.StatusNotFound)
	})

	light, err := hc.GetLight("light.kitchen")
	if err == nil {
		t.Fatalf("Expected an error, got nil")
	}
	if light != nil {
		t.Errorf("Expected nil light on error, got %+v", light)
	}
}

func TestGetLight_NotALight_ReturnsError(t *testing.T) {
	hc := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]any{
			"entity_id":  "sensor.x",
			"state":      "12",
			"attributes": map[string]any{"friendly_name": "X"},
		})
	})

	light, err := hc.GetLight("sensor.x")
	if err == nil {
		t.Fatalf("Expected an error, got nil")
	}
	if light != nil {
		t.Errorf("Expected nil light on error, got %+v", light)
	}
}

func TestChangeBrightness_SendsRoundedValue(t *testing.T) {
	cases := []struct {
		percent uint8
		want    float64
	}{
		{50, 128},
		{100, 255},
	}

	for _, tc := range cases {
		var gotPath string
		var gotBody map[string]any
		hc := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
				t.Errorf("failed to decode request body: %v", err)
			}
			w.WriteHeader(http.StatusOK)
		})

		if err := hc.ChangeBrightness("light.kitchen", tc.percent); err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if gotPath != "/api/services/light/turn_on" {
			t.Errorf("Expected path /api/services/light/turn_on, got %s", gotPath)
		}
		if gotBody["brightness"] != tc.want {
			t.Errorf("Brightness %d%%: expected %v, got %v", tc.percent, tc.want, gotBody["brightness"])
		}
	}
}
