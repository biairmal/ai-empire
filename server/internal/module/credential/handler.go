package credential

import (
	"net/http"

	"github.com/biairmal/go-sdk/lib/httpkit/response"
	"github.com/biairmal/go-sdk/lib/validator"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
)

// Handler is the HTTP side of credentials. No route returns a value.
type Handler struct {
	svc *Service
	v   validator.Validator
}

// NewHandler returns the credential handlers.
func NewHandler(svc *Service, v validator.Validator) *Handler { return &Handler{svc: svc, v: v} }

// Register mounts /v1/credentials.
func (h *Handler) Register(r chi.Router) {
	r.Post("/", httpx.Handle(h.store))
	r.Get("/", httpx.Handle(h.list))
}

// store answers POST /v1/credentials: 201 with a new credential, 200 when a
// GitHub token replaced its project's or client's earlier one.
//
//	@Summary     Store a credential
//	@Description Encrypts and stores a GitHub token, model API key or subscription token for a project or a client
//	@Description (a subscription: a project with no client, or no scope for the whole tenant). A GitHub token replaces
//	@Description the one it had. The value is never returned: only its last four characters and expiry. Audited.
//	@Description Needs empire:manage.
//	@Tags        credentials
//	@Accept      json
//	@Produce     json
//	@Param       body body credential.StoreRequest true "Request body"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[credential.CredentialResponse] "Replaced the earlier GitHub token"
//	@Success     201 {object} response.BaseResponse[credential.CredentialResponse]
//	@Failure     400 {object} response.BaseResponse[any] "Invalid body, unknown project or client, bad scope"
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/credentials [post]
func (h *Handler) store(r *http.Request) (any, error) {
	var in StoreRequest
	if err := httpx.DecodeJSON(r, &in); err != nil {
		return nil, err
	}
	in.trim()
	if err := h.v.ValidateStruct(&in); err != nil {
		return nil, err
	}
	si := &StoreInput{Kind: Kind(in.Kind), Value: in.Value, ExpiresAt: in.ExpiresAt}
	if in.ProjectID != nil {
		id := uuid.MustParse(*in.ProjectID) // validated as a UUID above
		si.ProjectID = &id
	}
	if in.ClientID != nil {
		id := uuid.MustParse(*in.ClientID) // validated as a UUID above
		si.ClientID = &id
	}
	c, replaced, err := h.svc.Store(r.Context(), si)
	if err != nil {
		return nil, err
	}
	status := http.StatusCreated
	if replaced {
		status = http.StatusOK
	}
	return &response.Success{HTTPStatusCode: status, Data: newCredentialResponse(c)}, nil
}

// list answers GET /v1/credentials with every credential of the tenant.
//
//	@Summary     List credentials
//	@Description Every credential, by project. Values are never returned. Needs empire:manage.
//	@Tags        credentials
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[[]credential.CredentialResponse]
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/credentials [get]
func (h *Handler) list(r *http.Request) (any, error) {
	rows, err := h.svc.List(r.Context())
	if err != nil {
		return nil, err
	}
	out := make([]*CredentialResponse, len(rows))
	for i, c := range rows {
		out[i] = newCredentialResponse(c)
	}
	return out, nil
}
