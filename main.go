package main

import (
	"log"

	"task1/utils"

	"github.com/robfig/cron/v3"
)

func main() {
	c := cron.New()
	_, err := c.AddFunc("57 17 * * *", func() {
		utils.DownloadAndInsertFiles()
	})
	if err != nil {
		log.Fatalf("[FATAL] Failed to schedule cron job: %v", err)
	}

	c.Start()
	select {}
}
