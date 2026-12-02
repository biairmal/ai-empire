package credential

import (
	"github.com/biairmal/go-sdk/lib/crypto"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/biairmal/go-sdk/lib/validator"

	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
)

// Deps are what credential needs from internal/app.
type Deps struct {
	DB     *sqlkit.DB
	V      validator.Validator
	Tracer tracer.Tracer
}

// Module is the credential feature boundary.
type Module struct {
	svc *Service
	h   *Handler
}

// New builds repository → service → handler. cfg has passed Validate at
// startup, so building the encryptor cannot fail.
func New(cfg Config, deps Deps) *Module {
	enc, err := crypto.New(cfg.Crypto)
	if err != nil {
		panic("credential: keys passed validation but crypto.New failed: " + err.Error())
	}
	svc := NewService(deps.DB, enc, deps.Tracer)
	return &Module{svc: svc, h: NewHandler(svc, deps.V)}
}

// Service is the module's service, for app to wire into other modules' ports.
func (m *Module) Service() *Service { return m.svc }

// Register mounts /v1/credentials.
func (m *Module) Register(rt *httpx.Routes) {
	rt.API.Route("/credentials", m.h.Register)
}
