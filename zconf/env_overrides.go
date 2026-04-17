package zconf

import (
	"os"
	"strconv"
	"strings"
)

const (
	EnvEnableWS     = "ZINX_ENABLE_WS"
	EnvWsPort       = "ZINX_WS_PORT"
	EnvWsPath       = "ZINX_WS_PATH"
	EnvWsBinaryOnly = "ZINX_WS_BINARY_ONLY"
	defaultWsPath   = "/"
)

func lookupEnvBool(key string) (bool, bool) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return false, false
	}

	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true, true
	case "0", "false", "no", "off":
		return false, true
	default:
		return false, false
	}
}

func lookupEnvInt(key string) (int, bool) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return 0, false
	}

	intValue, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, false
	}

	return intValue, true
}

func IsWSEnabledByEnv() bool {
	enabled, ok := lookupEnvBool(EnvEnableWS)
	return ok && enabled
}

func ShouldEnableWsAlongsideTCP() bool {
	return IsWSEnabledByEnv() && GlobalObject != nil && GlobalObject.Mode == ServerModeTcp
}

func ApplyEnvOverrides(config *Config) {
	if GlobalObject == nil {
		return
	}

	wsEnabled := IsWSEnabledByEnv()

	if wsEnabled {
		if port, ok := lookupEnvInt(EnvWsPort); ok && port > 0 {
			GlobalObject.WsPort = port
		} else if config != nil && config.WsPort == 0 {
			GlobalObject.WsPort = GlobalObject.TCPPort + 1
		}

		if path, ok := os.LookupEnv(EnvWsPath); ok && strings.TrimSpace(path) != "" {
			GlobalObject.WsPath = strings.TrimSpace(path)
		} else if config != nil && strings.TrimSpace(config.WsPath) == "" {
			GlobalObject.WsPath = defaultWsPath
		}
	}

	if binaryOnly, ok := lookupEnvBool(EnvWsBinaryOnly); ok {
		GlobalObject.WsBinaryOnly = binaryOnly
	} else if wsEnabled {
		GlobalObject.WsBinaryOnly = true
	}
}
