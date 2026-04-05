package article

import (
	"encoding/json"
	"net/http"
	"personal-blog/article"
	"personal-blog/util"
)

type Handler struct {
	service article.Service
}

func NewHandler(service article.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListArticles(w http.ResponseWriter, r *http.Request) {
	arts, err := h.service.ListArticles(r.Context())
	if err != nil {
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	util.SendData(w, http.StatusOK, arts)
}

func (h *Handler) GetArticle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	art, err := h.service.GetArticle(r.Context(), id)
	if err != nil {
		util.SendError(w, http.StatusNotFound, "not found")
		return
	}
	util.SendData(w, http.StatusOK, art)
}

type ArticleRequest struct {
	Title       string `json:"title"`
	Content     string `json:"content"`
	PublishedAt string `json:"published_at"`
}

func (h *Handler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	var req ArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.SendError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	art, err := h.service.CreateArticle(r.Context(), req.Title, req.Content, req.PublishedAt)
	if err != nil {
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.SendData(w, http.StatusCreated, art)
}

func (h *Handler) UpdateArticle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req ArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.SendError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	art, err := h.service.UpdateArticle(r.Context(), id, req.Title, req.Content, req.PublishedAt)
	if err != nil {
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.SendData(w, http.StatusOK, art)
}

func (h *Handler) DeleteArticle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.service.DeleteArticle(r.Context(), id); err != nil {
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
