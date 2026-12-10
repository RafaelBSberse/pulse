// Command pulso runs the Pulso server: API, scheduler and the embedded web app.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"pulso/internal/api"
	"pulso/internal/auth"
	"pulso/internal/notify"
	"pulso/internal/pack"
	"pulso/internal/push"
	"pulso/internal/scheduler"
	"pulso/internal/store"
	"pulso/internal/webui"
)

var version = "dev"

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	addr := flag.String("addr", env("PULSO_ADDR", ":8080"), "listen address")
	data := flag.String("data", env("PULSO_DATA", "./data"), "data directory")
	packPath := flag.String("pack", env("PULSO_PACK", ""), "content pack JSON (default: embedded)")
	subject := flag.String("vapid-subject", env("PULSO_VAPID_SUBJECT", "mailto:pulso@example.com"), "VAPID subject (mailto: or https: URL)")
	trust := flag.Bool("trust-proxy", env("PULSO_TRUST_PROXY", "") == "1", "trust X-Forwarded-* headers (set behind a reverse proxy)")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("pulso", version)
		return
	}

	if flag.Arg(0) == "healthcheck" {
		healthcheck(*addr)
		return
	}
	st, err := store.Open(*data)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	if flag.Arg(0) == "passwd" {
		resetPassword(st)
		return
	}
	pk, err := pack.Load(*packPath)
	if err != nil {
		log.Fatalf("pack: %v", err)
	}
	keys, err := notify.EnsureVAPID(st)
	if err != nil {
		log.Fatalf("vapid: %v", err)
	}
	notifier := notify.New(st, push.NewSender(keys, *subject))

	srv := &http.Server{
		Addr: *addr,
		Handler: api.New(api.Config{
			Store: st, Pack: pk, Notifier: notifier, Static: webui.Handler(), TrustProxy: *trust,
		}),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go scheduler.New(st, notifier).Run(ctx)

	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()

	log.Printf("pulso %s listening on %s (pack %s %s, data %s)", version, *addr, pk.ID, pk.Version, *data)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server: %v", err)
	}
}

// resetPassword implements `pulso passwd`: read a new password from stdin (or
// PULSO_NEW_PASSWORD) and store it. Useful if the password was forgotten.
func resetPassword(st *store.Store) {
	pw := os.Getenv("PULSO_NEW_PASSWORD")
	if pw == "" {
		fmt.Fprint(os.Stderr, "New password: ")
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		pw = strings.TrimRight(line, "\r\n")
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		log.Fatal(err)
	}
	err = st.Update(func(d *store.Data) error {
		if d.User == nil {
			return errors.New("no account yet: open the app and complete the setup first")
		}
		d.User.PasswordHash = hash
		d.Sessions = nil
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Password updated; all sessions were signed out.")
}

// healthcheck implements `pulso healthcheck` for container health probes
// (the image has no shell or curl). Exit status 0 means the server answered.
func healthcheck(addr string) {
	host := addr
	if strings.HasPrefix(host, ":") {
		host = "127.0.0.1" + host
	}
	c := &http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://" + host + "/api/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		os.Exit(1)
	}
}
