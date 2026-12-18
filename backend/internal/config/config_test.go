package config

import "testing"

func TestLoad(t *testing.T) {
	env := map[string]string{}
	get := func(k string) string { return env[k] }

	if _, err := load(get); err == nil {
		t.Fatal("expected error for missing DATABASE_URL and JWT_SECRET")
	}
	env["DATABASE_URL"] = "postgres://x"
	env["JWT_SECRET"] = "s"
	c, err := load(get)
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" || c.AppEnv != "development" {
		t.Fatalf("defaults wrong: %+v", c)
	}
}

func TestAppEnvAndSecretRules(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "JWT_SECRET": "s"}
	with := func(kv map[string]string) (Config, error) {
		env := map[string]string{}
		for k, v := range base {
			env[k] = v
		}
		for k, v := range kv {
			env[k] = v
		}
		return load(func(k string) string { return env[k] })
	}
	long := "0123456789abcdef0123456789abcdef"
	cases := []struct {
		name string
		env  map[string]string
		ok   bool
	}{
		{"development default", nil, true},
		{"unknown env is rejected", map[string]string{"APP_ENV": "prod"}, false},
		{"production with a long secret", map[string]string{"APP_ENV": "production", "JWT_SECRET": long}, true},
		{"production with a short secret", map[string]string{"APP_ENV": "production", "JWT_SECRET": "short"}, false},
		{"production with the placeholder", map[string]string{"APP_ENV": "production", "JWT_SECRET": "change-me"}, false},
		{"production with the dev secret", map[string]string{"APP_ENV": "production", "JWT_SECRET": "dev-secret-not-for-production"}, false},
	}
	for _, c := range cases {
		if _, err := with(c.env); (err == nil) != c.ok {
			t.Errorf("%s: err=%v, want ok=%v", c.name, err, c.ok)
		}
	}
}

func TestTrustedProxiesConfig(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "JWT_SECRET": "s"}
	get := func(env map[string]string) func(string) string { return func(k string) string { return env[k] } }
	if c, err := load(get(base)); err != nil || len(c.TrustedProxies) != 0 {
		t.Fatalf("default must trust nobody: %v %v", c.TrustedProxies, err)
	}
	base["TRUSTED_PROXIES"] = "172.16.0.0/12, 127.0.0.1"
	if c, err := load(get(base)); err != nil || len(c.TrustedProxies) != 2 {
		t.Fatalf("got %v %v", c.TrustedProxies, err)
	}
	base["TRUSTED_PROXIES"] = "junk"
	if _, err := load(get(base)); err == nil {
		t.Fatal("a bad TRUSTED_PROXIES must fail the start")
	}
}

func TestDemoSeedAllowed(t *testing.T) {
	secret := "0123456789abcdef0123456789abcdef-random"
	cases := []struct {
		name string
		env  map[string]string
		want bool
	}{
		{"development", map[string]string{"APP_ENV": "development"}, true},
		{"production by default", map[string]string{"APP_ENV": "production", "JWT_SECRET": secret}, false},
		{"production with the flag", map[string]string{"APP_ENV": "production", "JWT_SECRET": secret, "ALLOW_DEMO_SEED": "true"}, true},
		{"production, flag is not true", map[string]string{"APP_ENV": "production", "JWT_SECRET": secret, "ALLOW_DEMO_SEED": "yes"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := map[string]string{"DATABASE_URL": "postgres://x", "JWT_SECRET": "s"}
			for k, v := range tc.env {
				env[k] = v
			}
			c, err := load(func(k string) string { return env[k] })
			if err != nil {
				t.Fatal(err)
			}
			if got := c.DemoSeedAllowed(); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
