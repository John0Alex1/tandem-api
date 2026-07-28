package main

import (
	server "tandem-api/src/infrastructure/server"
)

func main() {
	app := server.ProvidersStore{}
	app.Init()
	app.Up()
}
