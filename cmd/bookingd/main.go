// Command bookingd est le point d'entree unique de l'application.
//
// Deux modes, comme la meme codebase PHP servie par php-fpm (HTTP) et par le
// scheduler (CLI), ou le meme jar Quarkus selon ses arguments :
//   - aucun argument -> demarre le serveur HTTP normalement (API REST) ;
//   - des arguments -> execute la commande CLI correspondante, puis quitte.
//
// C'est le pendant du docker-compose ou "app"/"web" servent l'API et
// "scheduler" boucle sur une commande CLI : ici, le meme binaire statique
// joue les deux roles selon les arguments qu'on lui passe.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/xPiston/poc-hexa-go/internal/infrastructure/config"
	"github.com/xPiston/poc-hexa-go/internal/ui/cli"
)

func main() {
	container, err := config.Load()
	if err != nil {
		log.Fatalf("demarrage: %v", err)
	}
	defer container.Close()

	if len(os.Args) > 1 {
		// Annulable par SIGTERM/SIGINT : necessaire pour `booking:expire-pending
		// --every=5m`, qui boucle indefiniment (le conteneur "scheduler" du
		// docker-compose s'arrete proprement sur `docker compose down`).
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()

		root := cli.NewRootCommand(container.CreateBooking, container.Expire)
		root.SetArgs(os.Args[1:])
		if err := root.ExecuteContext(ctx); err != nil {
			log.Fatal(err)
		}
		return
	}

	runServer(container)
}

func runServer(container *config.Container) {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	srv := &http.Server{Addr: addr, Handler: container.HTTPHandler}

	go func() {
		log.Printf("API demarree sur %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serveur HTTP: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("arret du serveur HTTP: %v", err)
	}
}
