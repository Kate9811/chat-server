// internal/config/config.go
package config

import (
	"os"
	"strconv"
)

// Глобальные переменные с загрузкой из env
var (
	GRPCPort = getEnvInt("GRPC_PORT", 50052)
	GRPCHost = getEnvStr("GRPC_HOST", "localhost")
)

func GRPCServerAddr() string {
	return ":" + strconv.Itoa(GRPCPort)
}

func GRPCClientAddr() string {
	return GRPCHost + ":" + strconv.Itoa(GRPCPort)
}

// Вспомогательные функции
func getEnvStr(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defaultValue
}
