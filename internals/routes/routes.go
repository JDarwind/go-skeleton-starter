package routes

import (
	"fmt"
	"net/http"

	"github.com/JDarwind/go-framework/network/httpkit"
	"github.com/JDarwind/go-skeleton-starter/internals/requests"
)

func helloWorld(w http.ResponseWriter, r *http.Request) {
	data, problem := httpkit.ValidateRequest(r, &requests.HelloRequest{})
	if problem != nil {
		httpkit.NewResponse(w, r).
			Status(http.StatusUnprocessableEntity).
			Error(problem)
		return
	}

	req := data.(requests.HelloRequest)

	ret := fmt.Sprintf("Hello %s", req.Name)

	httpkit.NewResponse(w, r).Success(ret)
}

// NewRouter declares the routes. Wrap mux with httpkit.Chain to add middlewares;
// request ID and request log are already applied by server.InitMuxWithRoutes.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello-world/", helloWorld)

	return mux
}
