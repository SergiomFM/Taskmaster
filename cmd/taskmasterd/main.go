package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"syscall"

	"github.com/SergiomFM/Taskmaster/internal/taskmaster"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	configPath := flag.String("config", "taskmaster.json", "path to the JSON configuration file")
	socketPath := flag.String("socket", "taskmaster.sock", "Unix socket path used by taskmasterctl")
	flag.Parse()

	config, err := taskmaster.LoadConfig(*configPath)
	if err != nil {
		return err
	}
	manager, err := taskmaster.NewManager(config)
	if err != nil {
		return err
	}
	listener, err := taskmaster.Listen(*socketPath)
	if err != nil {
		return err
	}
	defer func() {
		listener.Close()
		os.Remove(*socketPath)
	}()
	defer func() {
		if err := manager.StopAll(); err != nil {
			log.Printf("stop managed programs: %v", err)
		}
	}()

	names := make([]string, 0, len(config.Programs))
	for name := range config.Programs {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		program := config.Programs[name]
		if program.Autostart {
			if err := manager.Start(name); err != nil {
				return err
			}
		}
	}

	server := &http.Server{Handler: taskmaster.NewHandler(manager)}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		if err := server.Shutdown(context.Background()); err != nil {
			log.Printf("shutdown server: %v", err)
		}
	}()

	fmt.Printf("taskmasterd listening on %s\n", *socketPath)
	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
