package infrastructure

import (
	config "tandem-api/src/common/config"
	result "tandem-api/src/common/response"
	types "tandem-api/src/common/types"
	firebase "tandem-api/src/infrastructure/auth"
	db "tandem-api/src/infrastructure/db/adapter"
	middleware "tandem-api/src/infrastructure/http"

	"go.uber.org/fx"
)

type ProvidersStore struct {
	Providers []fx.Option
}

func (ps *ProvidersStore) Init() {
	ps.Providers = []fx.Option{
		fx.Provide(types.NewHandlersStore),
		fx.Provide(result.NewResult),
		fx.Provide(config.NewConfig),
		fx.Provide(db.NewDBConnection),
		fx.Provide(firebase.NewFirebaseAuthClient),
		fx.Provide(middleware.NewAuthMiddleware),
	}
}

func (ps *ProvidersStore) AddModule(p []fx.Option) {
	ps.Providers = append(ps.Providers, p...)
}

func (ps *ProvidersStore) Up(lp ...[]fx.Option) {
	ps.Providers = append(ps.Providers, fx.Invoke(NewHttpFiberServer))
	fx.New(ps.Providers...).Run()
}
