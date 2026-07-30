package main

import (
	"encoding/json"
	"gotweet/pkg/conf"
	"gotweet/pkg/demo"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spf13/viper"
)

func demoRouter(t *testing.T) http.Handler {
	t.Helper()
	source, err := demo.New()
	if err != nil {
		t.Fatal(err)
	}
	return (&server{
		source:       source,
		mode:         "demo",
		demoUsername: demo.Username,
	}).router()
}

func TestDemoRoutesServeFixtureBackedData(t *testing.T) {
	router := demoRouter(t)
	cases := []struct {
		path       string
		assertBody func(t *testing.T, body []byte)
	}{
		{
			path: "/meta",
			assertBody: func(t *testing.T, body []byte) {
				var value map[string]string
				if err := json.Unmarshal(body, &value); err != nil {
					t.Fatal(err)
				}
				if value["mode"] != "demo" || value["demo_username"] != demo.Username {
					t.Fatalf("unexpected metadata: %#v", value)
				}
			},
		},
		{
			path: "/user/" + demo.Username,
			assertBody: func(t *testing.T, body []byte) {
				var value map[string]any
				if err := json.Unmarshal(body, &value); err != nil {
					t.Fatal(err)
				}
				if value["username"] != demo.Username {
					t.Fatalf("unexpected profile: %#v", value)
				}
			},
		},
		{
			path: "/tweets/" + demo.Username,
			assertBody: func(t *testing.T, body []byte) {
				var value []map[string]any
				if err := json.Unmarshal(body, &value); err != nil {
					t.Fatal(err)
				}
				if len(value) == 0 {
					t.Fatal("expected post fixtures")
				}
			},
		},
		{
			path: "/followers/" + demo.Username,
			assertBody: func(t *testing.T, body []byte) {
				var value []map[string]any
				if err := json.Unmarshal(body, &value); err != nil {
					t.Fatal(err)
				}
				if len(value) == 0 {
					t.Fatal("expected follower fixtures")
				}
			},
		},
		{
			path: "/following/" + demo.Username,
			assertBody: func(t *testing.T, body []byte) {
				var value []map[string]any
				if err := json.Unmarshal(body, &value); err != nil {
					t.Fatal(err)
				}
				if len(value) == 0 {
					t.Fatal("expected following fixtures")
				}
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, testCase.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
			}
			testCase.assertBody(t, response.Body.Bytes())
		})
	}
}

func TestDemoRoutesRejectUnknownAndMalformedUsernames(t *testing.T) {
	router := demoRouter(t)
	for path, expected := range map[string]int{
		"/user/someone_else": http.StatusNotFound,
		"/user/not-valid":    http.StatusBadRequest,
	} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != expected {
			t.Fatalf("%s: expected %d, got %d", path, expected, response.Code)
		}
	}
}

func TestConfiguredServerRequiresCredentialsOnlyInAPIMode(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	conf.SetDefaults()

	viper.Set("TWITTERBOT_MODE", "demo")
	viper.Set("API_TOKEN", "")
	appServer, err := configuredServer()
	if err != nil {
		t.Fatalf("demo mode should not require credentials: %v", err)
	}
	if appServer.mode != "demo" {
		t.Fatalf("unexpected mode %q", appServer.mode)
	}

	viper.Set("TWITTERBOT_MODE", "api")
	if _, err := configuredServer(); err == nil {
		t.Fatal("api mode should require API_TOKEN")
	}
	viper.Set("API_TOKEN", "fixture-token")
	appServer, err = configuredServer()
	if err != nil {
		t.Fatalf("api mode should accept a token: %v", err)
	}
	if appServer.mode != "api" {
		t.Fatalf("unexpected mode %q", appServer.mode)
	}
}
