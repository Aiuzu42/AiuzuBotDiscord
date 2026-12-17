package main

import (
	"os"
	"runtime/debug"

	"github.com/aiuzu42/AiuzuBotDiscord/app"
	"github.com/aiuzu42/AiuzuBotDiscord/config"
	log "github.com/sirupsen/logrus"
)

func main() {
	setupLog()
	err := config.InitConfig()
	if err != nil {
		log.Fatal("[main]Error loading configuration: " + err.Error())
	}
	app.StartApp()
}

func setupLog() {
	file, err := os.OpenFile("discordLog.log", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}
	log.SetOutput(file)

	// Go writes fatal errors and unrecovered panics to stderr, which is lost when
	// the bot runs in the background. Also send them to crashLog.log.
	crashFile, err := os.OpenFile("crashLog.log", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}
	err = debug.SetCrashOutput(crashFile, debug.CrashOptions{})
	if err != nil {
		panic(err)
	}
	crashFile.Close()
}
