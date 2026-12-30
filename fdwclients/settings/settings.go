package dcenter_fdw_clients_settings

import (
	fwork_go_common "fwork/fwork-go-common"
	"log"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

type Settings struct {
	DCenterFdwDbName    string
	DCenterFdwDbHost    string
	DCenterFdwDbPort    string
	DCenterFdwReaderPwd string
}

var (
	instance *Settings
	once     sync.Once
)

func Instance() Settings {
	once.Do(func() {
		if os.Getenv("APP_ENV") != "docker" {
			if err := godotenv.Load(); err != nil {
				log.Fatalf("Erro ao carregar .env (dcenter.fdwclients.settings): %s", err)
			}
		}

		instance = &Settings{
			DCenterFdwDbName:    os.Getenv("DCENTER_FDW_DB_NAME"),
			DCenterFdwDbHost:    os.Getenv("DCENTER_FDW_DB_HOST"),
			DCenterFdwDbPort:    os.Getenv("DCENTER_FDW_DB_PORT"),
			DCenterFdwReaderPwd: os.Getenv("DCENTER_FDW_READER_PWD"),
		}

		if fwork_go_common.IsEmpty(&instance.DCenterFdwDbName) {
			log.Fatal("Configuração inválida em .env: DCENTER_FDW_DB_NAME")
		}
		if fwork_go_common.IsEmpty(&instance.DCenterFdwDbHost) {
			log.Fatal("Configuração inválida em .env: DCENTER_FDW_DB_HOST")
		}
		if fwork_go_common.IsEmpty(&instance.DCenterFdwDbPort) {
			log.Fatal("Configuração inválida em .env: DCENTER_FDW_DB_PORT")
		}
		if fwork_go_common.IsEmpty(&instance.DCenterFdwReaderPwd) {
			log.Fatal("Configuração inválida em .env: DCENTER_FDW_READER_PWD")
		}
	})

	return *instance
}
