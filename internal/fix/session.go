package fix

import (
	"fmt"
	"log"
	"os"

	"github.com/quickfixgo/quickfix"
	filelog "github.com/quickfixgo/quickfix/log/file"
	filestore "github.com/quickfixgo/quickfix/store/file"
)

// StartFIX initializes and starts the FIX session
func (a *PricingApplication) StartFIX() error {
	log.Println("FIX session started")

	path := os.Getenv("FIX_CONFIG_PATH")
	if path == "" {
		return fmt.Errorf("FIX_CONFIG_PATH not set")
	}

	cfg, err := os.Open("internal/fix/config.cfg")
	if err != nil {
		return err
	}
	defer func(cfg *os.File) {
		err := cfg.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(cfg)

	settings, err := quickfix.ParseSettings(cfg)
	if err != nil {
		return err
	}

	storeFactory := filestore.NewStoreFactory(settings)
	logFactory, err := filelog.NewLogFactory(settings)
	if err != nil {
		return err
	}

	a.settings = settings

	a.loadCredentials()

	initiator, err := quickfix.NewInitiator(a, storeFactory, settings, logFactory)
	if err != nil {
		return err
	}

	if err := initiator.Start(); err != nil {
		return err
	}

	a.Initiator = initiator

	return nil
}

func (a *PricingApplication) loadCredentials() {
	if a.settings == nil {
		return
	}

	globalSettings := a.settings.GlobalSettings()

	if username, err := globalSettings.Setting("Username"); err == nil {
		a.username = username
	}
	if password, err := globalSettings.Setting("Password"); err == nil {
		a.password = password
	}
}
