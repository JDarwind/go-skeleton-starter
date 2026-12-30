package main

import (
	"log"
	"net/http"

	"github.com/JDarwind/go-framework/framework"
	"github.com/JDarwind/go-skeleton-starter/features"
	"github.com/JDarwind/go-skeleton-starter/internals/routes"
	"github.com/JDarwind/go-skeleton-starter/project"
)

func main() {
	f := framework.New(project.Config, features.All())
	f.Routes(func() (http.Handler, error) { return routes.NewRouter(), nil })

	if err := f.Run(); err != nil {
		log.Fatal(err)
	}
}
