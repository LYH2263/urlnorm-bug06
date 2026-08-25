package main

import (
    "encoding/json"
    "flag"
    "io"
    "log"
    "net/http"
    "os"
    "path/filepath"
)

import "github.com/LYH2263/go-urlnorm"

func main() {
    addr := flag.String("addr", ":8243", "listen")
    node := flag.String("node", "local", "node id")
    flag.Parse()

    nz, err := urlnorm.New(urlnorm.Options{NodeID: *node, AuditPath: "audit"})
    if err != nil {
        log.Fatal(err)
    }
    defer nz.Close()

    web := "web"
    if _, err := os.Stat(web); err != nil {
        web = filepath.Join("..", "..", "web")
    }

    mux := http.NewServeMux()
    mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(web))))
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/" {
            http.NotFound(w, r)
            return
        }
        http.ServeFile(w, r, filepath.Join(web, "index.html"))
    })
    mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, nz.Health())
    })
    mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, nz.Stats())
    })
    mux.HandleFunc("/api/normalize", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "method", http.StatusMethodNotAllowed)
            return
        }
        body, err := io.ReadAll(r.Body)
        if err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        var req struct {
            Raw string `json:"raw"`
        }
        if err := json.Unmarshal(body, &req); err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        out, err := nz.Normalize(r.Context(), req.Raw)
        if err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        writeJSON(w, out)
    })
    mux.HandleFunc("/api/compare", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "method", http.StatusMethodNotAllowed)
            return
        }
        body, err := io.ReadAll(r.Body)
        if err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        var req struct {
            Left  string `json:"left"`
            Right string `json:"right"`
        }
        if err := json.Unmarshal(body, &req); err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        left, err := nz.Normalize(r.Context(), req.Left)
        if err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        right, err := nz.Normalize(r.Context(), req.Right)
        if err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        same, _ := nz.SameResource(r.Context(), req.Left, req.Right)
        writeJSON(w, map[string]interface{}{
            "left":          left,
            "right":         right,
            "same_resource": same,
            "host_compare":  nz.CompareHosts(left.Host, right.Host),
        })
    })
    mux.HandleFunc("/api/sortquery", func(w http.ResponseWriter, r *http.Request) {
        q := r.URL.Query().Get("q")
        out, err := nz.SortQuery(r.Context(), q)
        if err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        writeJSON(w, map[string]string{"sorted": out})
    })

    log.Printf("urlnormd %s", *addr)
    log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeJSON(w http.ResponseWriter, v interface{}) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(v)
}
