package fix

import (
	"fmt"
	"log"
	"os"

	"github.com/quickfixgo/quickfix"
	filelog "github.com/quickfixgo/quickfix/log/file"
	filestore "github.com/quickfixgo/quickfix/store/file"
)

const (
	DefaultFixConfigPath = "internal/fix/config.cfg"
)

// StartFIX initializes and starts the FIX session
func (a *PricingApplication) StartFIX() error {
	log.Println("Starting FIX session...")

	path := os.Getenv("FIX_CONFIG_PATH")
	if path == "" {
		path = DefaultFixConfigPath
		log.Printf("FIX_CONFIG_PATH not set, using default: %s", path)
	}

	cfg, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open FIX config file '%s': %w", path, err)
	}
	defer func(cfg *os.File) {
		err := cfg.Close()
		if err != nil {
			log.Printf("Error closing config file: %v", err)
		}
	}(cfg)

	//log.Println("DEBUG: Dumping FIX config file content:")
	//{
	//	content, _ := os.ReadFile(path)
	//	log.Println("--------------------------------------------------")
	//	log.Println(string(content))
	//	log.Println("--------------------------------------------------")
	//}

	settings, err := quickfix.ParseSettings(cfg)
	if err != nil {
		return fmt.Errorf("failed to parse FIX settings: %w", err)
	}

	storeFactory := filestore.NewStoreFactory(settings)
	logFactory, err := filelog.NewLogFactory(settings)
	if err != nil {
		return fmt.Errorf("failed to create log factory: %w", err)
	}

	a.settings = settings
	a.loadCredentials()

	initiator, err := quickfix.NewInitiator(a, storeFactory, settings, logFactory)
	if err != nil {
		return fmt.Errorf("failed to create initiator: %w", err)
	}

	if err := initiator.Start(); err != nil {
		return fmt.Errorf("failed to start initiator: %w", err)
	}

	a.Initiator = initiator
	log.Println("FIX session started successfully")

	return nil
}

func (a *PricingApplication) loadCredentials() {
	if a.settings == nil {
		log.Println("Warning: settings is nil, cannot load credentials")
		return
	}

	for sessionID, sessionSettings := range a.settings.SessionSettings() {
		username, errU := sessionSettings.Setting("Username")
		password, errP := sessionSettings.Setting("Password")

		if errU == nil && errP == nil {
			a.username = username
			a.password = password
			log.Printf("Credentials loaded for session: %s\n", sessionID.String())
			return
		}
	}

	log.Println("WARNING: No session had Username/Password in config.")
}
