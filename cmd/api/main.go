package main

import (
	"log"
	"net/http"

	"github.com/JDarwind/go-framework/config"
	"github.com/JDarwind/go-framework/server"
	"github.com/JDarwind/go-skeleton-starter/internals/routes"
	"github.com/JDarwind/go-skeleton-starter/project"
)

func main() {
	configurations := config.NewConfigManager(project.Options()).GetConfig()

	mux := server.InitMuxWithRoutes(routes.NewRouter())

	if err := http.ListenAndServe(":"+configurations.ProjectConfig.Server.Port, mux); err != nil {
		log.Fatal(err)
	}
}
