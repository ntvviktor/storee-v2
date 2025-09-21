package cmd

import (
	"database/sql"
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"
	"storee.com/e-commerce/internal/config"
	"storee.com/e-commerce/internal/utils"
)

func main() {
	fmt.Println("Starting server...")
	if err := run(); err != nil {
		log.Errorf("stores exitted abnormally: %v", err)
		os.Exit(1)
	}
}

func run() error {
	log.SetFormatter(&log.TextFormatter{FullTimestamp: true, DisableTimestamp: false})
	// init config
	cfg, err := config.InitConfig("./configs/apiserver/config.local.yaml")
	if err != nil {
		log.Fatal("error loading server config")
	}
	log.Infof("cfg: %s", utils.MarshallFastYaml(cfg))

	sys, err := NewSystem(cfg)
	if err != nil {
		return err
	}
	defer func(db *sql.DB) {
		if err := db.Close(); err != nil {
			log.Errorf("db close failed: %v", err)
			return
		}
	}(sys.Db())

	err = internal.Root(sys)
	if err != nil {
		return err
	}

	err = sys.Router().Run(":8080")
	if err != nil {
		return err
	}

	return nil
}
