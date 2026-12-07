package main

import (
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func atProjectRoot() bool {
	_, err := os.Stat("index.html")
	return err == nil
}

func defaultStaticDir() string {
	if atProjectRoot() {
		return "."
	}
	return ".."
}

func defaultDataDir() string {
	if atProjectRoot() {
		return "data"
	}
	return "../data"
}

func staticHandler(root string) http.HandlerFunc {
	pages := map[string]string{
		"/":              "index.html",
		"/index.html":    "index.html",
		"/catalog.html":  "catalog.html",
		"/product.html":  "product.html",
		"/cart.html":     "cart.html",
		"/order.html":    "order.html",
		"/about.html":    "about.html",
		"/contacts.html": "contacts.html",
		"/compare.html":  "compare.html",
		"/admin.html":    "admin.html",
		"/robots.txt":    "robots.txt",
		"/sitemap.xml":   "sitemap.xml",
	}
	prefixes := []string{"/assets/", "/css/", "/js/", "/vendor/"}

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
			return
		}
		if file, ok := pages[r.URL.Path]; ok {
			http.ServeFile(w, r, filepath.Join(root, file))
			return
		}
		cleaned := path.Clean(r.URL.Path)
		for _, prefix := range prefixes {
			if strings.HasPrefix(cleaned, prefix) {
				http.ServeFile(w, r, filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(cleaned, "/"))))
				return
			}
		}
		http.NotFound(w, r)
	}
}

func buildMux(handler *api, admin *adminAPI, staticDir string) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handler.health)
	mux.HandleFunc("GET /api/products", handler.listProducts)
	mux.HandleFunc("GET /api/products/{id}", handler.getProduct)
	mux.HandleFunc("POST /api/orders", handler.createOrder)
	mux.HandleFunc("POST /api/quick-orders", handler.createQuickOrder)
	mux.HandleFunc("POST /api/feedback", handler.createFeedback)
	mux.HandleFunc("POST /api/newsletter", handler.subscribe)

	mux.HandleFunc("POST /api/admin/login", admin.login)
	mux.HandleFunc("POST /api/admin/logout", admin.logout)
	mux.HandleFunc("GET /api/admin/session", admin.requireAuth(admin.session))
	mux.HandleFunc("POST /api/admin/products", admin.requireAuth(admin.createProduct))
	mux.HandleFunc("PUT /api/admin/products/{id}", admin.requireAuth(admin.updateProduct))
	mux.HandleFunc("DELETE /api/admin/products/{id}", admin.requireAuth(admin.deleteProduct))
	mux.HandleFunc("GET /api/admin/orders", admin.requireAuth(admin.orders))
	mux.HandleFunc("PATCH /api/admin/orders/{id}", admin.requireAuth(admin.updateOrderStatus))
	mux.HandleFunc("GET /api/admin/quick-orders", admin.requireAuth(admin.quickOrders))
	mux.HandleFunc("GET /api/admin/feedback", admin.requireAuth(admin.feedback))
	mux.HandleFunc("GET /api/admin/subscribers", admin.requireAuth(admin.subscribers))
	mux.HandleFunc("/", staticHandler(staticDir))
	return mux
}

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))
	dataDir := env("DATA_DIR", defaultDataDir())
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		slog.Error("data dir", "error", err)
		os.Exit(1)
	}
	db, err := openDatabase(dataDir)
	if err != nil {
		slog.Error("database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	store := NewStore(db)

	adminEmail := env("ADMIN_EMAIL", "admin@volt.ru")
	adminPassword := env("ADMIN_PASSWORD", "admin123")
	if adminPassword == "admin123" {
		slog.Warn("используется пароль администратора по умолчанию; задайте ADMIN_PASSWORD")
	}
	admin, err := newAdminAPI(store, adminEmail, adminPassword)
	if err != nil {
		slog.Error("admin", "error", err)
		os.Exit(1)
	}

	handler := &api{store: store}

	mux := buildMux(handler, admin, env("STATIC_DIR", defaultStaticDir()))

	limiter := newRateLimiter(30, time.Minute)
	server := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           withLogging(withCORS(limiter.middleware(mux))),
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("VOLT server запущен", "url", "http://localhost"+server.Addr)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("server", "error", err)
		os.Exit(1)
	}
}
