package zconf

import "testing"

func TestApplyEnvOverridesEnablesWebsocketDefaults(t *testing.T) {
	original := GlobalObject
	GlobalObject = &Config{
		Mode:    ServerModeTcp,
		TCPPort: 16666,
		WsPort:  9000,
		WsPath:  "/",
	}
	t.Cleanup(func() {
		GlobalObject = original
	})

	t.Setenv(EnvEnableWS, "1")

	ApplyEnvOverrides(&Config{
		Mode:    ServerModeTcp,
		TCPPort: 16666,
	})

	if GlobalObject.WsPort != 16667 {
		t.Fatalf("expected default ws port 16667, got %d", GlobalObject.WsPort)
	}
	if GlobalObject.WsPath != defaultWsPath {
		t.Fatalf("expected default ws path %q, got %q", defaultWsPath, GlobalObject.WsPath)
	}
	if !GlobalObject.WsBinaryOnly {
		t.Fatalf("expected ws binary only to be enabled")
	}
	if !ShouldEnableWsAlongsideTCP() {
		t.Fatalf("expected dual stack helper to be enabled")
	}
}

func TestApplyEnvOverridesHonorsExplicitSettings(t *testing.T) {
	original := GlobalObject
	GlobalObject = &Config{
		Mode:    ServerModeTcp,
		TCPPort: 16666,
		WsPort:  9000,
		WsPath:  "/",
	}
	t.Cleanup(func() {
		GlobalObject = original
	})

	t.Setenv(EnvEnableWS, "1")
	t.Setenv(EnvWsPort, "24443")
	t.Setenv(EnvWsPath, "/edge")
	t.Setenv(EnvWsBinaryOnly, "0")

	ApplyEnvOverrides(&Config{
		Mode:    ServerModeTcp,
		TCPPort: 16666,
	})

	if GlobalObject.WsPort != 24443 {
		t.Fatalf("expected ws port 24443, got %d", GlobalObject.WsPort)
	}
	if GlobalObject.WsPath != "/edge" {
		t.Fatalf("expected ws path /edge, got %q", GlobalObject.WsPath)
	}
	if GlobalObject.WsBinaryOnly {
		t.Fatalf("expected ws binary only to be disabled")
	}
}
