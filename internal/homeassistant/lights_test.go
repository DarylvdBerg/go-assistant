package homeassistant

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DarylvdBerg/go-assistant/internal/client"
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
