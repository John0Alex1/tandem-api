package habits

import (
	"net/http"

	types "tandem-api/src/common/types"
	dao "tandem-api/src/infrastructure/db/dao"
	usecase "tandem-api/src/modules/habits/application/usecase"
	handlers "tandem-api/src/modules/habits/handlers"

	"go.uber.org/fx"
)

// Module se conecta desde main.go con AddModule ANTES de Up().
var Module = []fx.Option{
	// NewHabitRepository declara como retorno la interfaz del dominio.
	fx.Provide(dao.NewHabitRepository),

	fx.Provide(
		usecase.NewCreateHabitUseCase,
		usecase.NewListHabitsUseCase,
		usecase.NewUpdateHabitUseCase,
		usecase.NewCheckinUseCase,
	),

	fx.Provide(
		handlers.NewCreateHandler,
		handlers.NewListHandler,
		handlers.NewUpdateHandler,
		handlers.NewCheckinHandler,
	),

	fx.Invoke(RegisterRoutes),
}

// RegisterRoutes corre antes que el servidor porque Up() anade su invoke el ultimo.
func RegisterRoutes(
	store *types.HandlersStore,
	create *handlers.CreateHandler,
	list *handlers.ListHandler,
	update *handlers.UpdateHandler,
	checkin *handlers.CheckinHandler,
) {
	store.Handlers = append(store.Handlers, types.SliceHandlers{
		Prefix: "habits",
		Routes: []types.HandlerModule{
			{Handler: create.Handle, Route: "/", Method: http.MethodPost, RequiresAuth: true},
			{Handler: list.Handle, Route: "/", Method: http.MethodGet, RequiresAuth: true},
			{Handler: update.Handle, Route: "/:id", Method: http.MethodPut, RequiresAuth: true},
			{Handler: checkin.Handle, Route: "/:id/checkin", Method: http.MethodPost, RequiresAuth: true},
			{Handler: checkin.HandleUndo, Route: "/:id/checkin", Method: http.MethodDelete, RequiresAuth: true},
		},
	})
}
