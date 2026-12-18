package main

import (
	"testing"

	"sps/internal/config"
)

func TestSeedMode(t *testing.T) {
	cases := []struct {
		name      string
		cfg       config.Config
		args      []string
		reference bool
		wantErr   bool
	}{
		{"demo seed in development", config.Config{AppEnv: "development"}, nil, false, false},
		{"demo seed refused in production", config.Config{AppEnv: "production"}, nil, false, true},
		{"demo seed allowed in production with the flag", config.Config{AppEnv: "production", AllowDemoSeed: true}, nil, false, false},
		{"reference is allowed in production", config.Config{AppEnv: "production"}, []string{"--reference"}, true, false},
		{"unknown argument", config.Config{AppEnv: "development"}, []string{"--all"}, false, true},
		{"two arguments", config.Config{AppEnv: "development"}, []string{"--reference", "x"}, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reference, err := seedMode(tc.cfg, tc.args)
			if (err != nil) != tc.wantErr || reference != tc.reference {
				t.Fatalf("got reference=%v err=%v", reference, err)
			}
		})
	}
}
