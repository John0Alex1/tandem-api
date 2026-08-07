package users

import (
	"net/http"

	types "tandem-api/src/common/types"
	dao "tandem-api/src/infrastructure/db/dao"
	usecase "tandem-api/src/modules/users/application/usecase"
	handlers "tandem-api/src/modules/users/handlers"

	"go.uber.org/fx"
)

// Module se conecta desde main.go con AddModule ANTES de Up().
var Module = []fx.Option{
	// NewUserRepository declara como retorno la interfaz del dominio.
	fx.Provide(dao.NewUserRepository),

	fx.Provide(
		usecase.NewSyncUserUseCase,
		usecase.NewGetMeUseCase,
		usecase.NewUpdateMeUseCase,
	),

	fx.Provide(
		handlers.NewSyncHandler,
		handlers.NewGetMeHandler,
		handlers.NewUpdateMeHandler,
	),

	fx.Invoke(RegisterRoutes),
}

// RegisterRoutes corre antes que el servidor porque Up() anade su invoke el ultimo.
func RegisterRoutes(
	store *types.HandlersStore,
	sync *handlers.SyncHandler,
	getMe *handlers.GetMeHandler,
	updateMe *handlers.UpdateMeHandler,
) {
	store.Handlers = append(store.Handlers, types.SliceHandlers{
		Prefix: "auth",
		Routes: []types.HandlerModule{
			{Handler: sync.Handle, Route: "/sync", Method: http.MethodPost, RequiresAuth: true},
			{Handler: getMe.Handle, Route: "/me", Method: http.MethodGet, RequiresAuth: true},
			{Handler: updateMe.Handle, Route: "/me", Method: http.MethodPatch, RequiresAuth: true},
		},
	})
}
