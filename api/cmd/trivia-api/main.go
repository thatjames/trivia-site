package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"

	log "github.com/sirupsen/logrus"
	"github.com/thatjames/trivia-site/internal/config"
	"github.com/thatjames/trivia-site/internal/web"
)

// flags
var (
	trace      bool
	debug      bool
	configFile string
)

var (
	version = "development"
)

func main() {
	flag.BoolVar(&trace, "trace", false, "trace logging")
	flag.BoolVar(&debug, "debug", false, "debug logging")
	flag.StringVar(&configFile, "config", "config.yaml", "path to config file")
	flag.Parse()

	log.SetFormatter(logFormatFunc(formatLogEntry))
	switch {
	case debug:
		log.SetLevel(log.DebugLevel)
	case trace:
		log.SetLevel(log.TraceLevel)
	}
	log.Info("Starting version ", version)
	log.Debug("Loading config file ", configFile)
	if err := config.LoadConfig(configFile); err != nil {
		log.Fatal(err)
	}
	secretKey := os.Getenv("SECRET_KEY")
	if secretKey == "" {
		log.Fatal("SECRET_KEY environment variable not set")
	}
	webServer := web.NewWebServer(web.WebServerOpts{
		Address:   config.Config.Address,
		SecretKey: secretKey,
	})
	webServer.Start()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
}

type logFormatFunc func(*log.Entry) ([]byte, error)

func (fn logFormatFunc) Format(e *log.Entry) ([]byte, error) {
	return fn(e)
}

func formatLogEntry(e *log.Entry) ([]byte, error) {
	var msg []byte
	if trace {
		msg = []byte(fmt.Sprintf("%s %s %s - %s\n", e.Time.Format("2006-01-02 15:04:05"), shortFunction(e.Caller.Function), strings.ToUpper(e.Level.String()), e.Message))
	} else {
		msg = []byte(fmt.Sprintf("%s %s - %s\n", e.Time.Format("2006-01-02 15:04:05"), strings.ToUpper(e.Level.String()), e.Message))
	}
	if len(e.Data) > 0 {
		for key, dataField := range e.Data {
			msg = append(msg, []byte(fmt.Sprintf("  - %s: %v\n", key, dataField))...)
		}
	}
	return msg, nil
}

func shortFunction(longname string) string {
	return path.Base(longname)
}
