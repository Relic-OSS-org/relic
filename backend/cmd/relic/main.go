package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Koded0214h/relic/backend/internal/api/archive"
	authapi "github.com/Koded0214h/relic/backend/internal/api/auth"
	"github.com/Koded0214h/relic/backend/internal/api/files"
	"github.com/Koded0214h/relic/backend/internal/api/shoots"
	"github.com/Koded0214h/relic/backend/internal/codec"
	"github.com/Koded0214h/relic/backend/internal/codec/generic"
	"github.com/Koded0214h/relic/backend/internal/codec/jpg"
	"github.com/Koded0214h/relic/backend/internal/codec/raw"
	"github.com/Koded0214h/relic/backend/internal/config"
	"github.com/Koded0214h/relic/backend/internal/db"
	"github.com/Koded0214h/relic/backend/internal/job"
	"github.com/Koded0214h/relic/backend/internal/server"
	"github.com/Koded0214h/relic/backend/internal/store"
	"github.com/Koded0214h/relic/backend/internal/thumb"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) > 1 && os.Args[1] == "parity" {
		return runParity(os.Args[2:])
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	database, err := db.Open(cfg.DataDir + "/relic.db")
	if err != nil {
		return err
	}
	defer database.Close()
	if err := db.Migrate(database); err != nil {
		return err
	}

	objStore, err := store.New(cfg.DataDir + "/objects")
	if err != nil {
		return err
	}
	reg := codec.NewRegistry(generic.New(), jpg.New(), raw.New())
	runner := job.NewRunner(objStore, reg)

	thumbs, err := thumb.NewCache(cfg.DataDir + "/thumbs")
	if err != nil {
		return err
	}

	archive.Init(runner, database, objStore, reg, thumbs)
	files.Init(database, objStore, reg, thumbs, cfg.DataDir)
	authapi.Init(database, !cfg.Dev())
	shoots.Init(database, cfg.DataDir)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           server.New(cfg, database).Router,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("relic listening on %d (%s)", cfg.Port, cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

// runParity handles `relic parity create|verify|repair`. It works
// directly on the object store under RELIC_DATA_DIR, with no database
// or server involved, so it can run while the server is stopped.
// create groups every not-yet-protected object (8 data + 2 parity by
// default) under <objects>/_parity/; verify is a read-only check;
// repair additionally rebuilds corrupt or missing objects from parity.
func runParity(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: relic parity create|verify|repair")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	objStore, err := store.New(cfg.DataDir + "/objects")
	if err != nil {
		return err
	}

	switch args[0] {
	case "create":
		groups, err := objStore.CreateParityForAll(store.DefaultGroupSize, store.DefaultParityCount)
		if err != nil {
			return err
		}
		if len(groups) == 0 {
			fmt.Println("parity: no ungrouped objects to protect")
			return nil
		}
		for _, g := range groups {
			fmt.Printf("parity group %s: %d data + %d parity shards, %d bytes per shard\n",
				g.ID, g.DataShards, g.ParityShards, g.ShardSize)
		}
		return nil
	case "verify", "repair":
		report, err := objStore.VerifyAndRepair(args[0] == "repair")
		if err != nil {
			return err
		}
		printParityReport(report)
		if len(report.Unrecoverable) > 0 || len(report.Errors) > 0 {
			return fmt.Errorf("parity %s: %d unrecoverable, %d errors", args[0], len(report.Unrecoverable), len(report.Errors))
		}
		if args[0] == "verify" && report.HasProblems() {
			return fmt.Errorf("parity verify: problems found (run 'relic parity repair')")
		}
		return nil
	default:
		return fmt.Errorf("usage: relic parity create|verify|repair")
	}
}

func printParityReport(report store.RepairReport) {
	fmt.Printf("parity: %d groups, %d ok, %d repaired, %d would-repair, %d unrecoverable, %d parity-repaired, %d parity-broken\n",
		report.Groups, report.OK, len(report.Repaired), len(report.WouldRepair),
		len(report.Unrecoverable), report.ParityRepaired, report.ParityBroken)
	for _, h := range report.Repaired {
		fmt.Printf("  repaired %s\n", h)
	}
	for _, h := range report.WouldRepair {
		fmt.Printf("  would repair %s\n", h)
	}
	for _, h := range report.Unrecoverable {
		fmt.Printf("  unrecoverable %s\n", h)
	}
	for _, e := range report.Errors {
		fmt.Printf("  error %s\n", e)
	}
}
