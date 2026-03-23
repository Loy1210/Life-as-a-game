package main

import (
	"fmt"
	"os"
	"os/signal"

	"github.com/Loy1210/Life-as-a-game/internal/bot"
	"github.com/Loy1210/Life-as-a-game/internal/database"
	"github.com/Loy1210/Life-as-a-game/internal/config"
)



func main() {
	// Loading env vars
	config, err := config.Load()
	if err != nil {
		panic(err)
	}
	fmt.Println("Loaded environment variables")

	// Connecting to DB
	db, err := database.Connect(config.DatabaseURL)
	if err != nil {
		panic(err)
	}
	fmt.Println("Connected to Db")
	defer db.Close()
	
	// Connecting to discord bot
	b := bot.New(config.BotToken, db, config.ChannelIDs)
	
	err = b.Start()
	if err != nil {
		panic(err)
	}
	defer b.Close()
	fmt.Println("Bot running")
	

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop
}
