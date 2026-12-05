package http

import (
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"URL/internal"
)

const maxBodySize = 10 * 1024 // 10 KB

type PageData struct {
	Short    string
	Original string
	Error    string
}

type Handler struct {
	repo    internal.Repository
	tmpl    *template.Template
	baseURL string
	logger  *slog.Logger
}

func NewHandler(repo internal.Repository, tmpl *template.Template, baseURL string, logger *slog.Logger) *Handler {
	return &Handler{
		repo:    repo,
		tmpl:    tmpl,
		baseURL: strings.TrimRight(baseURL, "/"),
		logger:  logger,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.home)
	mux.HandleFunc("POST /shorten", h.shorten)
	mux.HandleFunc("GET /{code}", h.redirect)

	fs := http.FileServer(http.Dir("web"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))
}

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	h.render(w, http.StatusOK, PageData{})
}

func (h *Handler) shorten(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)

	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, PageData{Error: "Request body is too large or invalid"})
		return
	}

	rawURL := strings.TrimSpace(r.FormValue("url"))
	if rawURL == "" {
		h.render(w, http.StatusBadRequest, PageData{Error: "Please enter a URL"})
		return
	}

	validURL, err := validateURL(rawURL)
	if err != nil {
		h.render(w, http.StatusBadRequest, PageData{
			Original: rawURL,
			Error:    err.Error(),
		})
		return
	}

	code, err := h.repo.Save(validURL)
	if err != nil {
		h.logger.Error("failed to save url", "err", err)
		h.render(w, http.StatusInternalServerError, PageData{Error: "Internal server error"})
		return
	}

	shortURL := h.baseURL + "/" + code
	h.logger.Info("url shortened", "code", code, "url", validURL)

	h.render(w, http.StatusOK, PageData{
		Original: validURL,
		Short:    shortURL,
	})
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		http.NotFound(w, r)
		return
	}

	target, err := h.repo.Get(code)
	if err != nil {
		if errors.Is(err, internal.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		h.logger.Error("failed to get url", "code", code, "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, target, http.StatusFound)
}

func (h *Handler) render(w http.ResponseWriter, status int, data PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	if err := h.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		h.logger.Error("failed to render template", "err", err)
	}
}

func validateURL(raw string) (string, error) {
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", errors.New("invalid URL format")
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("only http and https protocols are supported")
	}

	if !strings.Contains(u.Host, ".") {
		return "", errors.New("invalid domain name")
	}

	return u.String(), nil
}
