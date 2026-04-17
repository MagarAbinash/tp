package fix

import (
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"

	"github.com/quickfixgo/quickfix"
	filelog "github.com/quickfixgo/quickfix/log/file"
	filestore "github.com/quickfixgo/quickfix/store/file"
)

const (
	DefaultFixConfigPath = "internal/fix/config.cfg"
	ProxyPort            = "9000"
)

// startInternalProxy creates a local bridge that handles the "dirty" SSL
func startInternalProxy() {
	ln, err := net.Listen("tcp", "127.0.0.1:"+ProxyPort)
	if err != nil {
		log.Fatalf("Failed to start internal FIX proxy: %v", err)
	}

	log.Printf("Internal SSL Proxy listening on 127.0.0.1:%s", ProxyPort)

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				continue
			}

			go func(localConn net.Conn) {
				defer localConn.Close()

				centroidAddr := os.Getenv("CENTROID_FIX_ADDRESS")
				if centroidAddr == "" {
					centroidAddr = "amanauk2.centroidsol.com:13011"
				}

				useSSL := os.Getenv("FIX_USE_SSL") == "true"

				// Connect to Centroid with SSL and BYPASS certificate check
				var remoteConn net.Conn
				if useSSL {
					log.Printf("[Proxy] Attempting TLS connection to: %s", centroidAddr)
					remoteConn, err = tls.DialWithDialer(&net.Dialer{
						Timeout: 30 * time.Second,
					}, "tcp", centroidAddr, &tls.Config{
						InsecureSkipVerify: true,
						MinVersion:         tls.VersionTLS10,
					})
				} else {
					log.Printf("[Proxy] Attempting Plain TCP connection to: %s", centroidAddr)
					remoteConn, err = net.DialTimeout("tcp", centroidAddr, 30*time.Second)
				}

				if err != nil {
					log.Printf("Proxy failed to connect to Centroid: %v", err)
					return
				}
				defer remoteConn.Close()

				// Pipe data bidirectionally
				errChan := make(chan error, 2)
				go func() {
					_, err := io.Copy(remoteConn, localConn)
					errChan <- err
				}()
				go func() {
					_, err := io.Copy(localConn, remoteConn)
					errChan <- err
				}()

				// Wait for either side to close
				<-errChan
			}(conn)
		}
	}()
}

// StartFIX initializes and starts the FIX session
func (a *PricingApplication) StartFIX() error {
	log.Println("Starting FIX session...")

	startInternalProxy()
	time.Sleep(500 * time.Millisecond)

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
