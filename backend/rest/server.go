package rest

import (
	"personal-blog/config"
	"personal-blog/rest/handlers/article"
	"personal-blog/rest/handlers/auth"
	middleware "personal-blog/rest/middlewares"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

type Server struct {
	cnf            *config.Config
	articleHandler *article.Handler
	authHandler    *auth.Handler
}

func NewServer(
	cnf *config.Config,
	articleHandler *article.Handler,
	authHandler *auth.Handler,
) *Server {
	return &Server{
		cnf:            cnf,
		articleHandler: articleHandler,
		authHandler:    authHandler,
	}
}

func (server *Server) Start() {
	manager := middleware.NewManager()
	manager.Use(
		middleware.Preflight,
		middleware.Cors,
		middleware.Logger,
	)
    
    middlewares := middleware.NewMiddlewares(server.cnf)

	mux := http.NewServeMux()
	wrappedMux := manager.WrapMux(mux)

	server.articleHandler.RegisterRoutes(mux, manager, middlewares)
	server.authHandler.RegisterRoutes(mux, manager, middlewares)

	address := ":" + strconv.Itoa(server.cnf.HttpPort)

	fmt.Println("server running on", address)
	err := http.ListenAndServe(address, wrappedMux)
	if err != nil {
		fmt.Println("Error starting the server", err)
		os.Exit(1)
	}
}
