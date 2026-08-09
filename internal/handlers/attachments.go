package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"tasknest/internal/middleware"
	"tasknest/internal/store"
	"tasknest/internal/util"
)

const maxUploadSize = 10 << 20 // 10 MiB

var allowedExtensions = map[string]bool{
	".txt":  true,
	".md":   true,
	".pdf":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
}

type AttachmentHandler struct {
	Tasks       *store.TaskStore
	Attachments *store.AttachmentStore
	UploadDir   string
}

func (h *AttachmentHandler) Upload(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r)
	taskID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}
	task, err := h.Tasks.GetByID(taskID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && task.UserID != userID) {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "could not load task", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, "file too large or invalid form", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file field", http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExtensions[ext] {
		http.Error(w, "file type not allowed", http.StatusBadRequest)
		return
	}

	storedName, err := util.NewToken()
	if err != nil {
		http.Error(w, "could not store file", http.StatusInternalServerError)
		return
	}
	storedName += ext

	if err := os.MkdirAll(h.UploadDir, 0o750); err != nil {
		http.Error(w, "could not store file", http.StatusInternalServerError)
		return
	}
	dstPath := filepath.Join(h.UploadDir, storedName)
	dst, err := os.OpenFile(dstPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		http.Error(w, "could not store file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	written, err := io.Copy(dst, file)
	if err != nil {
		http.Error(w, "could not store file", http.StatusInternalServerError)
		return
	}

	att, err := h.Attachments.Create(taskID, userID, header.Filename, storedName, written)
	if err != nil {
		http.Error(w, "could not record attachment", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, att)
}

func (h *AttachmentHandler) Download(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r)
	attID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid attachment id", http.StatusBadRequest)
		return
	}
	att, err := h.Attachments.GetByID(attID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && att.UserID != userID) {
		http.Error(w, "attachment not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "could not load attachment", http.StatusInternalServerError)
		return
	}

	// stored_name is a server-generated token (never derived from user input),
	// so joining it with the upload dir cannot escape that directory.
	path := filepath.Join(h.UploadDir, att.StoredName)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", att.Filename))
	http.ServeFile(w, r, path)
}
