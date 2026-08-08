package main

import (
	// Embebe tzdata: sin esto un contenedor sin zonas no encuentra America/Bogota.
	_ "time/tzdata"

	migration "tandem-api/src/infrastructure/db/migration"
	server "tandem-api/src/infrastructure/server"
	habits "tandem-api/src/modules/habits"
	users "tandem-api/src/modules/users"
)

func main() {
	app := server.ProvidersStore{}
	app.Init()

	// Los modulos se registran ANTES de Up(), que anade el invoke del servidor al final.
	app.AddModule(migration.Module)
	app.AddModule(users.Module)
	app.AddModule(habits.Module)

	app.Up()
}
