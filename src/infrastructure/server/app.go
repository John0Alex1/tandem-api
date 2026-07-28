package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	config "tandem-api/src/common/config"
	types "tandem-api/src/common/types"
	middleware "tandem-api/src/infrastructure/http"

	"go.uber.org/fx"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

// methodRegistrars mapea el verbo HTTP a la función de registro de Fiber, lo que
// evita el switch duplicado por método y por requiere-auth.
var methodRegistrars = map[string]func(fiber.Router, string, ...fiber.Handler) fiber.Router{
	http.MethodGet:    fiber.Router.Get,
	http.MethodPost:   fiber.Router.Post,
	http.MethodPut:    fiber.Router.Put,
	http.MethodDelete: fiber.Router.Delete,
	http.MethodPatch:  fiber.Router.Patch,
}

func setRoutesByModule(app *fiber.App, h *types.HandlersStore, auth *middleware.AuthMiddleware) {
	api := app.Group("/api/v1")
	for _, handlerModule := range h.Handlers {
		route := api.Group("/" + handlerModule.Prefix)
		for _, routeItem := range handlerModule.Routes {
			method, ok := routeItem.Method.(string)
			if !ok {
				continue
			}
			register, ok := methodRegistrars[method]
			if !ok {
				continue
			}

			// La cadena de handlers antepone el middleware de auth solo cuando la ruta lo requiere.
			handlers := make([]fiber.Handler, 0, 2)
			if routeItem.RequiresAuth {
				handlers = append(handlers, auth.Handle)
			}
			handlers = append(handlers, routeItem.Handler)

			register(route, routeItem.Route, handlers...)
		}
	}
}

func errorHandler(c *fiber.Ctx, err error) error {
	// Errores controlados de Fiber: su mensaje es seguro de exponer.
	var e *fiber.Error
	if errors.As(err, &e) {
		return c.Status(e.Code).JSON(fiber.Map{"isError": true, "data": e.Message})
	}
	// Error no controlado: registrar el detalle internamente y devolver un mensaje genérico
	// para no filtrar información interna (gorm, etc.).
	log.Printf("[error] %v", err)
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"isError": true,
		"data":    "error interno del servidor",
	})
}

func NewHttpFiberServer(lc fx.Lifecycle, h *types.HandlersStore, cfg *config.Config, auth *middleware.AuthMiddleware) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		BodyLimit:    10 * 1024 * 1024, // 10 MB
	})

	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			return strings.HasPrefix(origin, "http://localhost:") ||
				strings.HasPrefix(origin, "http://127.0.0.1:")
		},
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,Access-Control-Allow-Origin",
		AllowCredentials: true,
	}))
	app.Use(logger.New())

	// Límite global como defensa básica frente a abuso/DoS.
	app.Use(limiter.New(limiter.Config{
		Max:        120,
		Expiration: time.Minute,
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	setRoutesByModule(app, h, auth)

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			// Reservar el puerto de forma síncrona para que un fallo de bind (puerto ocupado)
			// aborte el arranque de fx en lugar de quedar oculto en la goroutine.
			ln, err := net.Listen("tcp", ":"+cfg.App.Port)
			if err != nil {
				return err
			}
			fmt.Println("Starting fiber server on port " + cfg.App.Port)
			go func() {
				if err := app.Listener(ln); err != nil {
					log.Printf("[server] fallo del servidor http: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return app.Shutdown()
		},
	})

	return app
}
