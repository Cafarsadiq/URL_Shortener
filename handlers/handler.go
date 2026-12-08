package handlers

import (
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"URL/internal"
)

type PageData struct {
	Short    string
	Original string
	Error    string
}

type Handler struct {
	repo    internal.Repository
	tmpl    *template.Template
	baseURL string
	log     *slog.Logger
}

func NewHandler(repo internal.Repository, tmpl *template.Template, baseURL string, log *slog.Logger) *Handler {
	return &Handler{
		repo:    repo,
		tmpl:    tmpl,
		baseURL: strings.TrimSuffix(baseURL, "/"),
		log:     log,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.index)
	mux.HandleFunc("POST /shorten", h.shorten)
	mux.HandleFunc("GET /{code}", h.redirect)

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web"))))
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	h.render(w, http.StatusOK, PageData{})
}

func (h *Handler) shorten(w http.ResponseWriter, r *http.Request) {
	// Ограничиваем размер формы, чтобы не забили память
	r.Body = http.MaxBytesReader(w, r.Body, 10<<10) // 10 KB

	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, PageData{Error: "Некорректный запрос или слишком длинный URL"})
		return
	}

	rawURL := strings.TrimSpace(r.FormValue("url"))
	if rawURL == "" {
		h.render(w, http.StatusBadRequest, PageData{Error: "Введите ссылку"})
		return
	}

	validURL, err := parseAndValidateURL(rawURL)
	if err != nil {
		h.render(w, http.StatusBadRequest, PageData{
			Original: rawURL,
			Error:    err.Error(),
		})
		return
	}

	code, err := h.repo.Save(validURL)
	if err != nil {
		h.log.Error("save url error", "err", err, "url", validURL)
		h.render(w, http.StatusInternalServerError, PageData{Error: "Что-то пошло не так, попробуйте позже"})
		return
	}

	shortURL := h.baseURL + "/" + code
	h.log.Info("created short url", "code", code)

	h.render(w, http.StatusOK, PageData{
		Original: validURL,
		Short:    shortURL,
	})
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	target, err := h.repo.Get(code)
	if err != nil {
		if errors.Is(err, internal.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		h.log.Error("get url error", "code", code, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, target, http.StatusFound)
}

func (h *Handler) render(w http.ResponseWriter, status int, data PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	if err := h.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		h.log.Error("template render failed", "err", err)
	}
}

func parseAndValidateURL(raw string) (string, error) {
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		raw = "https://" + raw
	}

	u, err := url.ParseRequestURI(raw)
	if err != nil || u.Host == "" || !strings.Contains(u.Host, ".") {
		return "", errors.New("invalid link address")
	}

	return u.String(), nil
}

