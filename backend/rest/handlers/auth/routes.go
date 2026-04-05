package auth

import (
	"net/http"
	middleware "personal-blog/rest/middlewares"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, manager *middleware.Manager, middlewares *middleware.Middlewares) {
	mux.Handle(
		"POST /api/login",
		manager.With(http.HandlerFunc(h.Login)),
	)
	
	mux.Handle(
		"GET /api/auth/me",
		manager.With(
			http.HandlerFunc(h.Validate),
			middlewares.AuthenticateJWT,
		),
	)
}
