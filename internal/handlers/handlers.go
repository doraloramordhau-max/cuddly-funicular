package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

type Handlers struct {
	logger *log.Logger
}

func New(logger *log.Logger) *Handlers {
	return &Handlers{logger: logger}
}

func (h *Handlers) Index() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		f, err := os.Open("index.html")
		if err != nil {
			h.internalError(w, err)
			return
		}
		defer f.Close()

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := io.Copy(w, f); err != nil {
			h.internalError(w, err)
			return
		}
	}
}

func (h *Handlers) Upload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB
			h.internalError(w, err)
			return
		}

		file, fileHeader, err := r.FormFile("myFile")
		if err != nil {
			h.internalError(w, err)
			return
		}
		defer file.Close()

		b, err := io.ReadAll(file)
		if err != nil {
			h.internalError(w, err)
			return
		}

		converted, err := service.AutoConvert(string(b))
		if err != nil {
			h.internalError(w, err)
			return
		}

		ext := filepath.Ext(fileHeader.Filename)
		if ext == "" {
			ext = ".txt"
		}
		outName := fmt.Sprintf("%s%s", time.Now().UTC().String(), ext)

		out, err := os.Create(outName)
		if err != nil {
			h.internalError(w, err)
			return
		}
		defer out.Close()

		if _, err := out.WriteString(converted); err != nil {
			h.internalError(w, err)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if _, err := w.Write([]byte(converted)); err != nil {
			h.internalError(w, err)
			return
		}
	}
}

func (h *Handlers) internalError(w http.ResponseWriter, err error) {
	if h.logger != nil {
		h.logger.Printf("internal error: %v", err)
	}
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
