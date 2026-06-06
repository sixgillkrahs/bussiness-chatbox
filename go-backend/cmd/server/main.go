package main

import (
	"business-chatbot/cmd/cli/viper"
	"business-chatbot/internal/app"
	"business-chatbot/internal/server"
)

func main() {
	app := app.NewApp()

	srv := server.NewServer(viper.ENV().Server.Port, app)

	srv.Run()
}
