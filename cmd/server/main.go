package main

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"github.com/sethum-VS/my-portfolio/internal/config"
	"github.com/sethum-VS/my-portfolio/internal/handlers"
	"github.com/sethum-VS/my-portfolio/internal/middleware"
	"github.com/sethum-VS/my-portfolio/internal/models"
	"github.com/sethum-VS/my-portfolio/internal/services"
)

// securityHeadersMiddleware adds the missing security headers.
// S-04: Hardened CSP — removed cdn.tailwindcss.com and unsafe-eval (no longer needed
// after B-02 dashboard refactor). unsafe-inline remains required for inline scripts
// in splash loader, login auth, and mermaid initialization.
func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		if r.URL.Path == "/projects/fyp/triadmem" || r.URL.Path == "/projects/fyp/triadmem/" {
			// Self-contained unlisted presentation deck (allows embedded data: woff2 fonts)
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; font-src 'self' data:; img-src 'self' data: blob:; connect-src 'self';")
			w.Header().Set("Referrer-Policy", "no-referrer")
		} else {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net https://unpkg.com https://www.gstatic.com https://www.google.com https://apis.google.com https://challenges.cloudflare.com blob:; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data: blob: https://lh3.googleusercontent.com https://github.com https://raw.githubusercontent.com; connect-src 'self' https://cdn.jsdelivr.net https://unpkg.com https://*.googleapis.com https://www.gstatic.com https://www.google.com https://*.supabase.co https://challenges.cloudflare.com; frame-src https://*.supabase.co https://apis.google.com https://www.google.com https://challenges.cloudflare.com; worker-src 'self' blob:;")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		}
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		next.ServeHTTP(w, r)
	})
}

// cacheControlMiddleware adds caching headers for static assets.
func cacheControlMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Immutable assets (CSS/JS) cache for 1 year
		if strings.HasSuffix(r.URL.Path, ".js") || strings.HasSuffix(r.URL.Path, ".css") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if strings.HasPrefix(r.URL.Path, "/static/images/") {
			w.Header().Set("Cache-Control", "public, max-age=86400") // 1 day for images
		}
		next.ServeHTTP(w, r)
	})
}

// pageCacheMiddleware adds caching headers for public HTML routes and HTMX fragments.
func pageCacheMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=300, stale-while-revalidate=60")
		w.Header().Add("Vary", "HX-Request")
		next.ServeHTTP(w, r)
	})
}

// buildHandler constructs the application's HTTP router and middleware stack.
func buildHandler() http.Handler {
	// S-08: Rate limiter for expensive AI endpoint (10 requests per minute per IP)
	aiRateLimiter := middleware.NewRateLimiter(10, 1*time.Minute)

	resumeRateLimiter := middleware.NewRateLimiter(5, 1*time.Minute)

	mux := http.NewServeMux()

	// ── Static file server ──────────────────────────────────────────────────
	// Serves everything under /static/ from the ./static directory on disk.
	staticHandler := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	mux.Handle("GET /static/", cacheControlMiddleware(staticHandler))

	// ── Public Application routes ────────────────────────────────────────────
	mux.HandleFunc("GET /", handlers.SplashHandler)
	mux.Handle("GET /home", pageCacheMiddleware(http.HandlerFunc(handlers.HomeHandler)))
	mux.Handle("GET /about", pageCacheMiddleware(http.HandlerFunc(handlers.AboutHandler)))
	mux.Handle("GET /projects", pageCacheMiddleware(http.HandlerFunc(handlers.ProjectsHandler)))
	mux.Handle("GET /projects/{id}", pageCacheMiddleware(http.HandlerFunc(handlers.ProductHandler)))
	// Unlisted direct-link FYP presentation deck (not linked in public navigation or projects)
	mux.HandleFunc("GET /projects/fyp/triadmem", handlers.TriadMemDeckHandler)
	mux.HandleFunc("GET /projects/fyp/triadmem/{$}", handlers.TriadMemDeckHandler)
	mux.Handle("GET /contact", pageCacheMiddleware(http.HandlerFunc(handlers.ContactHandler)))
	mux.HandleFunc("GET /modal/resume", handlers.ResumeModalHandler)
	mux.Handle("POST /api/resume/request", resumeRateLimiter.Middleware(http.HandlerFunc(handlers.ResumeRequestHandler)))

	// Authentication
	mux.HandleFunc("GET /login", handlers.LoginHandler)
	mux.HandleFunc("POST /api/auth/session", handlers.HandleCreateSession)
	mux.HandleFunc("POST /api/auth/logout", handlers.HandleLogout)

	// ── Protected Admin Dashboard API ────────────────────────────────────────
	// We wrap these handlers in the AdminAuthMiddleware
	mux.Handle("GET /dashboard", middleware.AdminAuthMiddleware(http.HandlerFunc(handlers.DashboardHandler)))
	mux.Handle("GET /api/dashboard/placeholder", middleware.AdminAuthMiddleware(http.HandlerFunc(handlers.AdminPlaceholderHandler)))
	mux.Handle("GET /api/projects/{id}", middleware.AdminAuthMiddleware(http.HandlerFunc(handlers.AdminProjectFormHandler)))
	mux.Handle("POST /api/projects", middleware.AdminAuthMiddleware(http.HandlerFunc(handlers.AdminProjectSaveHandler)))
	mux.Handle("DELETE /api/projects/{id}", middleware.AdminAuthMiddleware(http.HandlerFunc(handlers.AdminProjectDeleteHandler)))
	// S-08: AI parse endpoint wrapped with rate limiter + auth
	mux.Handle("POST /api/ai/parse-readme", aiRateLimiter.Middleware(middleware.AdminAuthMiddleware(http.HandlerFunc(handlers.HandleAIParseReadme))))
	mux.Handle("GET /api/admin/resume", middleware.AdminAuthMiddleware(http.HandlerFunc(handlers.AdminResumeFormHandler)))
	mux.Handle("POST /api/admin/resume", middleware.AdminAuthMiddleware(http.HandlerFunc(handlers.AdminResumeSaveHandler)))
	mux.Handle("POST /api/admin/resume/broadcast", middleware.AdminAuthMiddleware(http.HandlerFunc(handlers.AdminResumeBroadcastHandler)))

	// S-05: Apply CSRF protection to all admin mutation routes
	csrfProtectedMux := middleware.CSRFMiddleware(mux)
	return securityHeadersMiddleware(csrfProtectedMux)
}

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found or could not be loaded: %v", err)
	}

	// Load centralized configuration
	config.Load()

	// Initialize Supabase & PostgreSQL
	if err := services.InitSupabase(context.Background()); err != nil {
		log.Fatalf("Failed to initialize Supabase: %v", err)
	}

	// Inject PostgreSQL pool into the models package
	models.InitDB(services.DBPool)

	services.InitEmail()

	port := config.AppConfig.Port
	addr := ":" + port
	log.Printf("→ Server listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, buildHandler()))
}
