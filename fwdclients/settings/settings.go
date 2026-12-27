package dcenter_fwd_clients_settings

import (
	fwork_go_common "fwork/fwork-go-common"
	"log"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

type Settings struct {
	DCenterFwdDbName    string
	DCenterFwdDbHost    string
	DCenterFwdDbPort    string
	DCenterFwdReaderPwd string
}

var (
	instance *Settings
	once     sync.Once
)

func Instance() Settings {
	once.Do(func() {
		if os.Getenv("APP_ENV") != "docker" {
			if err := godotenv.Load(); err != nil {
				log.Fatalf("Erro ao carregar .env (dcenter.fwdclients.settings): %s", err)
			}
		}

		instance = &Settings{
			DCenterFwdDbName:    os.Getenv("DCENTER_FWD_DB_NAME"),
			DCenterFwdDbHost:    os.Getenv("DCENTER_FWD_DB_HOST"),
			DCenterFwdDbPort:    os.Getenv("DCENTER_FWD_DB_PORT"),
			DCenterFwdReaderPwd: os.Getenv("DCENTER_FWD_READER_PWD"),
		}

		if fwork_go_common.IsEmpty(&instance.DCenterFwdDbName) {
			log.Fatal("Configuração inválida em .env: DCENTER_FWD_DB_NAME")
		}
		if fwork_go_common.IsEmpty(&instance.DCenterFwdDbHost) {
			log.Fatal("Configuração inválida em .env: DCENTER_FWD_DB_HOST")
		}
		if fwork_go_common.IsEmpty(&instance.DCenterFwdDbPort) {
			log.Fatal("Configuração inválida em .env: DCENTER_FWD_DB_PORT")
		}
		if fwork_go_common.IsEmpty(&instance.DCenterFwdReaderPwd) {
			log.Fatal("Configuração inválida em .env: DCENTER_FWD_READER_PWD")
		}
	})

	return *instance
}
