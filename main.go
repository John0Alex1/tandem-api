package main

import (
	migration "tandem-api/src/infrastructure/db/migration"
	server "tandem-api/src/infrastructure/server"
	users "tandem-api/src/modules/users"
)

func main() {
	app := server.ProvidersStore{}
	app.Init()

	// Los modulos se registran ANTES de Up(), que anade el invoke del servidor al final.
	app.AddModule(migration.Module)
	app.AddModule(users.Module)

	app.Up()
}
