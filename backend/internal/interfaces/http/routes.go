package http

import (
	"encoding/json"
	"errors"
	"io"
	stdhttp "net/http"
	"time"

	"github.com/blytz-site/control-plane/internal/application"
	"github.com/blytz-site/control-plane/internal/config"
	"github.com/blytz-site/control-plane/internal/domain"
)

type healthResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Env       string `json:"env"`
	Timestamp string `json:"timestamp"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func routes(cfg config.Config, app *App) stdhttp.Handler {
	mux := stdhttp.NewServeMux()

	mux.HandleFunc("/healthz", func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		writeJSON(w, stdhttp.StatusOK, healthResponse{
			Status:    "ok",
			Service:   "blytz-control-plane",
			Env:       cfg.AppEnv,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("/api/v1/templates", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		if r.Method != stdhttp.MethodGet {
			writeJSON(w, stdhttp.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
			return
		}

		items, err := app.Templates.ListTemplates(r.Context())
		if err != nil {
			writeJSON(w, stdhttp.StatusInternalServerError, errorResponse{Error: "failed to list templates"})
			return
		}

		writeJSON(w, stdhttp.StatusOK, map[string]any{"items": items})
	})

	mux.HandleFunc("/api/v1/sites", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		switch r.Method {
		case stdhttp.MethodPost:
			createSiteHandler(w, r, app, cfg)
		case stdhttp.MethodGet:
			listSitesHandler(w, r, app)
		default:
			writeJSON(w, stdhttp.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		}
	})

	mux.HandleFunc("/webhooks/stripe", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		if r.Method != stdhttp.MethodPost {
			writeJSON(w, stdhttp.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeJSON(w, stdhttp.StatusBadRequest, errorResponse{Error: "invalid request body"})
			return
		}

		if err := app.StripeVerifier.Verify(body, r.Header.Get("Stripe-Signature")); err != nil {
			writeJSON(w, stdhttp.StatusBadRequest, errorResponse{Error: "invalid stripe signature"})
			return
		}

		event, err := app.Billing.HandleStripeWebhook(r.Context(), body)
		if err != nil {
			writeBillingError(w, err)
			return
		}

		writeJSON(w, stdhttp.StatusAccepted, map[string]any{
			"item": map[string]string{
				"id":     event.ID,
				"type":   event.Type,
				"status": domain.StripeWebhookAcceptedStatus,
			},
		})
	})

	mux.HandleFunc("/api/v1/admin/jobs", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		if r.Method != stdhttp.MethodGet {
			writeJSON(w, stdhttp.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
			return
		}

		items, err := app.Admin.ListJobs(r.Context())
		if err != nil {
			writeJSON(w, stdhttp.StatusInternalServerError, errorResponse{Error: "failed to list jobs"})
			return
		}

		writeJSON(w, stdhttp.StatusOK, map[string]any{"items": items})
	})

	mux.HandleFunc("/api/v1/admin/audit-events", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		if r.Method != stdhttp.MethodGet {
			writeJSON(w, stdhttp.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
			return
		}

		items, err := app.Admin.ListAuditEvents(r.Context())
		if err != nil {
			writeJSON(w, stdhttp.StatusInternalServerError, errorResponse{Error: "failed to list audit events"})
			return
		}

		writeJSON(w, stdhttp.StatusOK, map[string]any{"items": items})
	})

	return mux
}

func createSiteHandler(w stdhttp.ResponseWriter, r *stdhttp.Request, app *App, cfg config.Config) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, stdhttp.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	var input domain.CreateSiteInput
	if err := json.Unmarshal(body, &input); err != nil {
		writeJSON(w, stdhttp.StatusBadRequest, errorResponse{Error: "invalid json body"})
		return
	}

	result, err := app.Sites.CreateSite(r.Context(), input)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, stdhttp.StatusCreated, map[string]any{
		"item":          result.Site,
		"provision_job": result.ProvisionJob,
		"meta":          map[string]string{"base_domain": cfg.BaseDomain},
	})
}

func listSitesHandler(w stdhttp.ResponseWriter, r *stdhttp.Request, app *App) {
	items, err := app.ListSites(r.Context())
	if err != nil {
		writeJSON(w, stdhttp.StatusInternalServerError, errorResponse{Error: "failed to list sites"})
		return
	}

	writeJSON(w, stdhttp.StatusOK, map[string]any{"items": items})
}

func writeDomainError(w stdhttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrInvalidSiteName), errors.Is(err, application.ErrInvalidSiteSlug), errors.Is(err, application.ErrInvalidTemplate), errors.Is(err, application.ErrInvalidPlan), errors.Is(err, application.ErrMissingSubscription), errors.Is(err, application.ErrPlanMismatch), errors.Is(err, application.ErrSubscriptionNotActive):
		writeJSON(w, stdhttp.StatusBadRequest, errorResponse{Error: err.Error()})
	case errors.Is(err, application.ErrTemplateNotFound), errors.Is(err, application.ErrSubscriptionNotFound):
		writeJSON(w, stdhttp.StatusNotFound, errorResponse{Error: err.Error()})
	default:
		writeJSON(w, stdhttp.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
}

func writeBillingError(w stdhttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrInvalidWebhookPayload), errors.Is(err, application.ErrMissingWebhookID), errors.Is(err, application.ErrMissingWebhookType):
		writeJSON(w, stdhttp.StatusBadRequest, errorResponse{Error: err.Error()})
	default:
		writeJSON(w, stdhttp.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
}

func writeJSON(w stdhttp.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
