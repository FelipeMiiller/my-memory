package mcp

import (
	"net/http"
	"sort"
	"strings"

	"github.com/FelipeMiiller/my-memory/internal/store"
)

// NoteSummaryItem representa um resumo de nota retornado por /api/cortex/notes/summary.
type NoteSummaryItem struct {
	Path  string   `json:"path"`
	Title string   `json:"title"`
	Tags  []string `json:"tags,omitempty"`
	Size  int64    `json:"size"`
	MTime int64    `json:"mtime"`
}

// handleCortexNotesSummary retorna árvore/lista de notas com contadores e tags.
func (h *HTTPServer) handleCortexNotesSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido (esperado GET)")
		return
	}

	repo := strings.TrimSpace(r.URL.Query().Get("repository"))
	folder := strings.TrimSpace(r.URL.Query().Get("folder"))

	notes := make([]NoteSummaryItem, 0)
	tags := make([]store.VaultTag, 0)

	va := h.server.VaultAccess()
	if va != nil && va.ListDocuments != nil {
		docs, err := va.ListDocuments(r.Context(), repo, "", folder)
		if err == nil {
			for _, d := range docs {
				notes = append(notes, NoteSummaryItem{
					Path:  d.Path,
					Title: d.Title,
					Size:  d.Size,
					MTime: d.MTime,
				})
			}
		}
	}
	if va != nil && va.ListTags != nil {
		vaultTags, err := va.ListTags(r.Context(), repo, store.TagFilter{Folder: folder})
		if err == nil && vaultTags != nil {
			tags = vaultTags
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"total_notes": len(notes),
		"total_tags":  len(tags),
		"notes":       notes,
		"tags":        tags,
	})
}

// handleCortexNotesWikilinks retorna sugestões de autocomplete para [[wikilinks]] via ?q=.
func (h *HTTPServer) handleCortexNotesWikilinks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido (esperado GET)")
		return
	}

	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	repo := strings.TrimSpace(r.URL.Query().Get("repository"))

	type suggestion struct {
		Path  string `json:"path"`
		Title string `json:"title"`
		Label string `json:"label"`
	}
	suggestions := make([]suggestion, 0)

	va := h.server.VaultAccess()
	if va != nil && va.ListDocuments != nil {
		docs, err := va.ListDocuments(r.Context(), repo, "", "")
		if err == nil {
			for _, d := range docs {
				titleLower := strings.ToLower(d.Title)
				pathLower := strings.ToLower(d.Path)
				if query == "" || strings.HasPrefix(titleLower, query) || strings.HasPrefix(pathLower, query) ||
					strings.Contains(titleLower, query) || strings.Contains(pathLower, query) {
					label := d.Title
					if label == "" {
						label = d.Path
					}
					suggestions = append(suggestions, suggestion{
						Path:  d.Path,
						Title: d.Title,
						Label: label,
					})
				}
			}
		}
	}

	sort.Slice(suggestions, func(i, j int) bool {
		return suggestions[i].Path < suggestions[j].Path
	})
	if len(suggestions) > 25 {
		suggestions = suggestions[:25]
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"query":       r.URL.Query().Get("q"),
		"suggestions": suggestions,
	})
}

// handleCortexNotesTags gerencia GET/POST /api/cortex/notes/tags (tags e backlinks).
func (h *HTTPServer) handleCortexNotesTags(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		notePath := strings.TrimSpace(r.URL.Query().Get("path"))
		tagName := strings.TrimSpace(r.URL.Query().Get("tag"))
		repo := strings.TrimSpace(r.URL.Query().Get("repository"))

		tags := make([]store.VaultTag, 0)
		backlinks := make([]store.VaultDocument, 0)

		va := h.server.VaultAccess()
		if va != nil && va.ListTags != nil {
			filter := store.TagFilter{}
			if notePath != "" && va.FindDocument != nil {
				if doc, err := va.FindDocument(r.Context(), repo, notePath); err == nil {
					filter.DocumentID = doc.ID
				}
			}
			if list, err := va.ListTags(r.Context(), repo, filter); err == nil && list != nil {
				tags = list
			}
		}

		// Mescla tags adicionadas via POST em memória para a nota solicitada.
		if notePath != "" {
			h.cortex.mu.RLock()
			extra := h.cortex.noteTags[notePath]
			h.cortex.mu.RUnlock()
			existingKeys := make(map[string]bool, len(tags))
			for _, t := range tags {
				existingKeys[t.Key] = true
			}
			for _, rawTag := range extra {
				key := store.CanonicalTagKey(rawTag)
				if key != "" && !existingKeys[key] {
					tags = append(tags, store.VaultTag{
						Tag:   store.DisplayTag(rawTag),
						Key:   key,
						Count: 1,
					})
					existingKeys[key] = true
				}
			}
		}

		if tagName != "" && va != nil && va.FindDocumentsByTag != nil {
			if docs, err := va.FindDocumentsByTag(r.Context(), repo, tagName); err == nil && docs != nil {
				backlinks = docs
			}
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"path":      notePath,
			"tags":      tags,
			"backlinks": backlinks,
		})

	case http.MethodPost:
		var req struct {
			Path string `json:"path"`
			Tag  string `json:"tag"`
		}
		if err := readJSONBody(w, r, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		notePath := strings.TrimSpace(req.Path)
		tagDisplay := store.DisplayTag(req.Tag)
		tagKey := store.CanonicalTagKey(req.Tag)
		if notePath == "" || tagKey == "" {
			writeJSONError(w, http.StatusBadRequest, "Campos 'path' e 'tag' são obrigatórios")
			return
		}

		h.cortex.mu.Lock()
		current := h.cortex.noteTags[notePath]
		found := false
		for _, t := range current {
			if store.CanonicalTagKey(t) == tagKey {
				found = true
				break
			}
		}
		if !found {
			current = append(current, tagDisplay)
			h.cortex.noteTags[notePath] = current
		}
		updated := append([]string(nil), current...)
		h.cortex.mu.Unlock()

		writeJSON(w, http.StatusOK, map[string]any{
			"path": notePath,
			"tag":  tagDisplay,
			"key":  tagKey,
			"tags": updated,
		})

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido")
	}
}
