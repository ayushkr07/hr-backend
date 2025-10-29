package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"hr-backend/hrconfig"
	"hr-backend/sharedUtilities/config"
	"hr-backend/sharedUtilities/lib/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.New()
	config.LoadConfigurations()

	// Initialize APM
	config.InitializeAPM(config.ApmConfig{
		ServerURL:   utils.GetString("apm.server_url"),
		SecretToken: utils.GetString("apm.secret_token"),
		ServiceName: utils.GetString("apm.service_name"),
		Environment: utils.GetString("apm.environment"),
		HostName:    "HR-Cluster",
	})

	utils.SetupMiddleware(r)
	hrconfig.SetupRouter(r)
	utils.SetModule("HR-Cluster")

	srv := &http.Server{
		Addr:    ":3008",
		Handler: r,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to listen: %s\n", err)
			fmt.Println(err)
		}
	}()

	exit := make(chan os.Signal, 1)
	signal.Notify(exit, syscall.SIGINT, syscall.SIGTERM)
	<-exit

	fmt.Println("Gracefully exiting...")

	if err := srv.Shutdown(context.Background()); err != nil {
		log.Fatal("Server Shutdown error:", err)
		fmt.Println("Server Shutdown error :- ", err)
	}

}
