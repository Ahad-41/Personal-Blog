package article

import (
	middleware "personal-blog/rest/middlewares"
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, manager *middleware.Manager, middlewares *middleware.Middlewares) {
	mux.Handle(
		"GET /api/articles",
		manager.With(http.HandlerFunc(h.ListArticles)),
	)
	
	mux.Handle(
		"GET /api/articles/{id}",
		manager.With(http.HandlerFunc(h.GetArticle)),
	)

	mux.Handle(
		"POST /api/articles",
		manager.With(
            http.HandlerFunc(h.CreateArticle),
            middlewares.AuthenticateJWT,
        ),
	)

	mux.Handle(
		"PUT /api/articles/{id}",
		manager.With(
            http.HandlerFunc(h.UpdateArticle),
            middlewares.AuthenticateJWT,
        ),
	)

	mux.Handle(
		"DELETE /api/articles/{id}",
		manager.With(
            http.HandlerFunc(h.DeleteArticle),
            middlewares.AuthenticateJWT,
        ),
	)
}
