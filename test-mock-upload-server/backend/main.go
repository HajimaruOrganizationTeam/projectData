package main

import (
	"log"

	"example.com/r2-upload-backend/apps/repositories"
	"example.com/r2-upload-backend/apps/routers"
	"example.com/r2-upload-backend/shared/config"
	"example.com/r2-upload-backend/shared/database"
	"example.com/r2-upload-backend/shared/health"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	var dbChecker health.Checker
	dbCfg := config.LoadDatabase()
	if dbCfg.Enabled() {
		db, err := database.Connect(dbCfg)
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		dbChecker = database.Pinger{DB: db}
		log.Print("PostgreSQL connected")
	} else {
		log.Print("PostgreSQL is not configured")
	}

	client := repositories.NewR2Client(cfg.AccountID, cfg.AccessKey, cfg.SecretKey)
	app := routers.NewAppWithDatabase(client, cfg.Bucket, cfg.PublicBase, s3.NewPresignClient(client), dbChecker)
	log.Fatal(app.Listen(config.ListenAddress()))
}
