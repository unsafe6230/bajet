package config

import "testing"

func TestBaseURLFollowsTheBrowserOrigin(t *testing.T) {
	cases := []struct {
		environment string
		want        string
	}{
		{"development", "http://localhost:5173"},
		{"test", "http://localhost:5173"},
		{"staging", "http://localhost:8080"},
		{"production", "http://localhost:8080"},
	}
	for _, test := range cases {
		t.Run(test.environment, func(t *testing.T) {
			t.Setenv("APP_ENV", test.environment)
			t.Setenv("APP_BASE_URL", "")
			var app AppConfig
			app.Load()
			if app.BaseURL != test.want {
				t.Fatalf("BaseURL = %q, want %q", app.BaseURL, test.want)
			}
		})
	}
}

func TestBaseURLEnvWins(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_BASE_URL", "https://bajet.example")
	var app AppConfig
	app.Load()
	if app.BaseURL != "https://bajet.example" {
		t.Fatalf("BaseURL = %q", app.BaseURL)
	}
}
