package dcenter_settings

import (
	"fmt"
	fwork_go_common "fwork/fwork-go-common"
	"log"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

type Settings struct {
	dcenterDbConnStr    string
	dcenterFdwReaderPwd string
}

func (s *Settings) DCenterDbConnStr() string {
	v := instance.dcenterDbConnStr
	if fwork_go_common.IsEmpty(&v) {
		panic(fmt.Sprintf("Invalid .env setting %s", SETTING_NAME_DCenterDbConnStr))
	}
	return v
}
func (s *Settings) DCenterFwdReaderPwd() string {
	v := instance.dcenterFdwReaderPwd
	if fwork_go_common.IsEmpty(&v) {
		panic(fmt.Sprintf("Invalid .env setting %s", SETTING_NAME_DCenterFdwReaderPwd))
	}
	return v
}

var (
	instance *Settings
	once     sync.Once
)

const (
	SETTING_NAME_DCenterDbConnStr    = "DCENTER_DB_CONN_STR"
	SETTING_NAME_DCenterFdwReaderPwd = "DCENTER_FDW_READER_PWD"
)

func Instance() Settings {
	once.Do(func() {
		if os.Getenv("APP_ENV") != "docker" {
			if err := godotenv.Load(); err != nil {
				log.Fatalf("Erro ao carregar .env (dcenter.settings): %s", err)
			}
		}

		instance = &Settings{
			dcenterDbConnStr:    os.Getenv(SETTING_NAME_DCenterDbConnStr),
			dcenterFdwReaderPwd: os.Getenv(SETTING_NAME_DCenterFdwReaderPwd),
		}
	})

	return *instance
}

func init() {
	Instance()
}
