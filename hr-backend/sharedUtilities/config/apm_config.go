package config

import (
	"fmt"
	"log"
	"os"

	"go.elastic.co/apm/v2"
)

// ApmConfig stores APM configuration settings
type ApmConfig struct {
	ServerURL   string
	SecretToken string
	ServiceName string
	Environment string
	HostName    string
}

// InitializeAPM sets up environment variables for APM
func InitializeAPM(cfg ApmConfig) {
	hostname, _ := os.Hostname()
	os.Setenv("ELASTIC_APM_SERVER_URL", cfg.ServerURL)
	os.Setenv("ELASTIC_APM_SECRET_TOKEN", cfg.SecretToken)
	os.Setenv("ELASTIC_APM_SERVICE_NAME", cfg.ServiceName)
	os.Setenv("ELASTIC_APM_ENVIRONMENT", cfg.Environment)
	os.Setenv("ELASTIC_APM_SERVICE_NODE_NAME", hostname+"-"+cfg.HostName)

	// Start APM tracer
	tracer := apm.DefaultTracer()
	if tracer == nil || !tracer.Active() {
		log.Fatalf("Failed to initialize APM tracer, check APM server connection.")
	}

	fmt.Println("APM Initialized Successfully")
}
