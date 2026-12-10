package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/Iandenh/overleash/overleash"
	"github.com/a-h/templ"
)

func (c *Server) registerDashboardApi(s *http.ServeMux) {
	s.HandleFunc("/", func(w http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodDelete {
			if err := c.Overleash.DeleteAllOverride(); err != nil {
				http.Error(w, "Failed to save override", http.StatusInternalServerError)
				return
			}
		}

		renderFeatures(w, request, c.Overleash)
	})

	s.HandleFunc("POST /override/constrain/{key}/{enabled}", func(w http.ResponseWriter, request *http.Request) {
		key := request.PathValue("key")
		enabled := request.PathValue("enabled")
		flag := c.Overleash.ActiveFeatureEnvironment().Snapshot().Get(key)

		if !flag.Exists() {
			http.Error(w, "Feature not found", http.StatusNotFound)
			return
		}

		constrain, ok := decodeConstraint(w, request)
		if !ok {
			return
		}

		c.saveConstraintOverride(w, request, flag, enabled == "true", constrain)
	})

	s.HandleFunc("PUT /override/constrain/{key}", func(w http.ResponseWriter, request *http.Request) {
		flag := c.Overleash.ActiveFeatureEnvironment().Snapshot().Get(request.PathValue("key"))
		if !flag.Exists() {
			http.Error(w, "Feature not found", http.StatusNotFound)
			return
		}

		var body struct {
			Enabled    *bool                 `json:"enabled"`
			Constraint *overleash.Constraint `json:"constraint"`
		}
		decoder := constraintDecoder(w, request)
		if err := decoder.Decode(&body); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
			http.Error(w, "Error parsing json", http.StatusBadRequest)
			return
		}
		if body.Enabled == nil || body.Constraint == nil {
			http.Error(w, "enabled and constraint are required", http.StatusBadRequest)
			return
		}

		c.saveConstraintOverride(w, request, flag, *body.Enabled, *body.Constraint)
	})

	// Removing a rule that is already gone succeeds, so test teardown can repeat it.
	s.HandleFunc("DELETE /override/constrain/{key}", func(w http.ResponseWriter, request *http.Request) {
		key := request.PathValue("key")
		constrain, ok := decodeConstraint(w, request)
		if !ok {
			return
		}

		if _, err := c.Overleash.DeleteOverrideConstraint(key, constrain); err != nil {
			http.Error(w, "Failed to save override", http.StatusInternalServerError)
			return
		}

		flag := c.Overleash.ActiveFeatureEnvironment().Snapshot().Get(key)
		if !flag.Exists() {
			w.WriteHeader(http.StatusOK)
			return
		}
		templ.Handler(feature(flag, c.Overleash, false)).ServeHTTP(w, request)
	})

	s.HandleFunc("POST /override/{key}/{enabled}", func(w http.ResponseWriter, request *http.Request) {
		key := request.PathValue("key")
		enabled := request.PathValue("enabled")
		flag := c.Overleash.ActiveFeatureEnvironment().Snapshot().Get(key)

		if !flag.Exists() {
			http.Error(w, "Feature not found", http.StatusNotFound)
			return
		}

		if err := c.Overleash.AddOverride(key, enabled == "true"); err != nil {
			http.Error(w, "Failed to save override", http.StatusInternalServerError)
			return
		}

		templ.Handler(feature(flag, c.Overleash, false)).ServeHTTP(w, request)
	})

	s.HandleFunc("DELETE /override/{key}", func(w http.ResponseWriter, request *http.Request) {
		key := request.PathValue("key")

		flag := c.Overleash.ActiveFeatureEnvironment().Snapshot().Get(key)

		if !flag.Exists() {
			http.Error(w, "Feature not found", http.StatusNotFound)
			return
		}

		if err := c.Overleash.DeleteOverride(key); err != nil {
			http.Error(w, "Failed to save override", http.StatusInternalServerError)
			return
		}

		templ.Handler(feature(flag, c.Overleash, false)).ServeHTTP(w, request)
	})

	s.HandleFunc("POST /dashboard/refresh", func(w http.ResponseWriter, request *http.Request) {
		err := c.Overleash.RefreshFeatureFiles()

		if err != nil {
			http.Error(w, "Failed to refresh feature files", http.StatusInternalServerError)
			return
		}

		updateRequestUrlFromHeader(w, request)

		renderFeatures(w, request, c.Overleash)
	})

	s.HandleFunc("POST /dashboard/search", func(w http.ResponseWriter, request *http.Request) {
		list := search(request, c.Overleash)

		w.Header().Set("HX-Replace-Url", list.url)

		templ.Handler(featureTemplate(list, c.Overleash)).ServeHTTP(w, request)
	})

	s.HandleFunc("POST /dashboard/changeRemote", func(w http.ResponseWriter, request *http.Request) {
		err := request.ParseForm()
		if err != nil {
			http.Error(w, "Failed to parse form", http.StatusUnprocessableEntity)
			return
		}

		idx, err := strconv.Atoi(request.Form.Get("remote"))

		if err != nil {
			http.Error(w, "Invalid remote index", http.StatusBadRequest)
			return
		}

		err = c.Overleash.SetFeatureFileIdx(idx)

		if err != nil {
			http.Error(w, "Failed to load remote", http.StatusBadRequest)
			return
		}

		updateRequestUrlFromHeader(w, request)

		renderFeatures(w, request, c.Overleash)
	})

	s.HandleFunc("POST /dashboard/pause", func(w http.ResponseWriter, request *http.Request) {
		c.Overleash.SetPaused(true)

		updateRequestUrlFromHeader(w, request)

		renderFeatures(w, request, c.Overleash)
	})

	s.HandleFunc("POST /dashboard/unpause", func(w http.ResponseWriter, request *http.Request) {
		c.Overleash.SetPaused(false)

		updateRequestUrlFromHeader(w, request)

		renderFeatures(w, request, c.Overleash)
	})

	s.HandleFunc("GET /dashboard/feature/{key}", func(w http.ResponseWriter, request *http.Request) {
		key := request.PathValue("key")

		flag := c.Overleash.ActiveFeatureEnvironment().Snapshot().Get(key)

		if !flag.Exists() {
			http.Error(w, "Feature not found", http.StatusNotFound)
			return
		}

		showDetails := request.URL.Query().Get("details") != ""

		templ.Handler(feature(flag, c.Overleash, showDetails)).ServeHTTP(w, request)
	})

	s.HandleFunc("GET /dashboard/lastSync", func(w http.ResponseWriter, request *http.Request) {
		templ.Handler(lastSync(c.Overleash.LastSync())).ServeHTTP(w, request)
	})
}

func (c *Server) saveConstraintOverride(w http.ResponseWriter, request *http.Request, flag overleash.FeatureView, enabled bool, constraint overleash.Constraint) {
	if err := c.Overleash.AddOverrideConstraint(flag.Name(), enabled, constraint); err != nil {
		http.Error(w, "Failed to save override", http.StatusInternalServerError)
		return
	}
	templ.Handler(feature(flag, c.Overleash, false)).ServeHTTP(w, request)
}

func constraintDecoder(w http.ResponseWriter, request *http.Request) *json.Decoder {
	decoder := json.NewDecoder(http.MaxBytesReader(w, request.Body, maxBodySize))
	decoder.DisallowUnknownFields()
	return decoder
}

func decodeConstraint(w http.ResponseWriter, request *http.Request) (overleash.Constraint, bool) {
	var constrain overleash.Constraint
	if err := constraintDecoder(w, request).Decode(&constrain); err != nil {
		http.Error(w, "Error parsing json", http.StatusBadRequest)
		return overleash.Constraint{}, false
	}

	return constrain, true
}
