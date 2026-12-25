package handler

import (
	"bytes"
	"encoding/json"
	"family-tree-backend/internal/config"
	"family-tree-backend/internal/service"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type H struct{ s *service.Service }

type endpoint func(r *http.Request) (int, any, error)

func write(w http.ResponseWriter, status int, body any) {
	if body == nil {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Print(err)
	}
}

func fail(w http.ResponseWriter, err error) {
	e := service.Translate(err)
	if e.Status >= 500 {
		log.Print(err)
	}
	write(w, e.Status, e)
}

func wrap(fn endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status, body, err := fn(r)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, status, body)
	}
}

func bad(msg string) error {
	return &service.Error{Status: 400, Code: "BAD_REQUEST", Message: msg}
}

func pathID(r *http.Request, name string) int64 {
	n, _ := strconv.ParseInt(mux.Vars(r)[name], 10, 64) // pola route menjamin angka
	return n
}

func body(r *http.Request) ([]byte, error) {
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, bad("body tidak bisa dibaca")
	}
	return b, nil
}

// parse menolak field yang tidak dikenal; field yang tidak dikirim tidak diubah.
func parse(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return bad("JSON tidak valid: " + err.Error())
	}
	return nil
}

func decode(r *http.Request, v any) error {
	b, err := body(r)
	if err != nil {
		return err
	}
	return parse(b, v)
}

func opts(r *http.Request) service.Opts {
	q := r.URL.Query()
	return service.Opts{DryRun: q.Get("dryRun") == "true", Token: q.Get("previewToken")}
}

func New(s *service.Service, cfg config.Config) http.Handler {
	h := &H{s}
	r := mux.NewRouter()
	handle := func(method, path string, fn endpoint) {
		r.HandleFunc("/api"+path, wrap(fn)).Methods(method)
	}
	person := "/persons/{personId:[0-9]+}"

	handle("GET", "/health", h.health)
	handle("GET", "/dashboard", h.dashboard)
	handle("GET", "/tree", h.tree)
	handle("GET", "/persons", h.listPersons)
	handle("POST", "/persons", h.createPerson)
	handle("GET", person, h.getPerson)
	handle("PATCH", person, h.updatePerson)
	handle("DELETE", person, h.deletePerson)
	handle("PUT", person+"/family-code", h.setFamilyCode)
	handle("GET", person+"/code-history", h.codeHistory)
	handle("PUT", person+"/child-order", h.setChildOrder)
	handle("PUT", person+"/code-anchor", h.setCodeAnchor)
	h.relations(handle)
	handle("POST", "/import/preview", h.importPreview)
	handle("POST", "/import/{importToken}/commit", h.importCommit)
	r.HandleFunc("/api/export", h.export).Methods("GET")

	return secure(r, cfg)
}

// secure menolak Host/Origin asing (tanpa login, ini pelindung dari situs lain).
func secure(next http.Handler, cfg config.Config) http.Handler {
	_, port, _ := net.SplitHostPort(cfg.Addr)
	hosts := map[string]bool{"localhost:" + port: true, "127.0.0.1:" + port: true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if !hosts[r.Host] || (origin != "" && origin != cfg.CORSOrigin) {
			write(w, 403, &service.Error{Code: "FORBIDDEN", Message: "Host atau Origin ditolak"})
			return
		}
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
		next.ServeHTTP(w, r)
	})
}
