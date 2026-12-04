// Package main is the main entrypoint of the program.
package main

import (
	"context"
	"fmt"
	"metarr/internal/cfg"
	"metarr/internal/domain/logger"
	"metarr/internal/domain/paths"
	"metarr/internal/domain/vars"
	"metarr/internal/file"
	"metarr/internal/metadata/metabuilder"
	"metarr/internal/models"
	"metarr/internal/processing"
	"metarr/internal/report"
	"metarr/internal/transformations"
	"metarr/internal/utils/prompt"
	"net/url"
	"os"
	"os/signal"
	"runtime/debug"
	"sync"
	"syscall"
	"time"

	"github.com/TubarrApp/gocommon/abstractions"
	"github.com/TubarrApp/gocommon/benchmark"
	"github.com/TubarrApp/gocommon/buildinfo"
	"github.com/TubarrApp/gocommon/logging"
	"github.com/TubarrApp/gocommon/sharedconsts"
)

// Main program string constants.
const (
	timeFormat     = "2006-01-02 15:04:05.00 MST"
	buildLogFormat = "Metarr binary %s"
	startLogFormat = "Metarr started at: %s"
	endLogFormat   = "Metarr finished at: %s"
	elapsedFormat  = "Time elapsed: %.2f seconds\n"
)

// init before program run.
func init() {
	if err := paths.InitProgFilesDirs(); err != nil {
		fmt.Fprintf(os.Stderr, "Metarr exiting with error: %v\n", err)
		os.Exit(1)
	}
}

// main is the program entrypoint.
func main() {
	os.Exit(run())
}

// run runs the program, returning its exit code.
func run() (exitCode int) {
	startTime := time.Now()

	// Setup logging.
	logConfig := logging.Config{
		LogFilePath: paths.MetarrLogFilePath,
		MaxSizeMB:   1,
		MaxBackups:  3,
		Console:     os.Stderr,
		Program:     "Metarr",
	}
	pl, err := logging.SetupLogging(logConfig)
	if err != nil {
		fmt.Printf("Metarr exiting with error: %v\n", err)
		return 1
	}
	logger.Pl = pl
	logging.TestLogger(pl)

	// Tag every line with the channel Tubarr ran Metarr for, if any.
	if u, err := url.Parse(os.Getenv(sharedconsts.EnvTubarrLogURL)); err == nil {
		if channel := u.Query().Get(sharedconsts.TubarrLogURLChannelParam); channel != "" {
			pl.SetChannel(channel)
		}
	}

	// Log build provenance and start time.
	logger.Pl.I(buildLogFormat, buildinfo.Get())
	logger.Pl.I(startLogFormat, startTime.Format(timeFormat))

	// Panic recovery with proper cleanup.
	defer func() {
		if r := recover(); r != nil {
			logger.Pl.E("Panic recovered: %v", r)
			logger.Pl.E("Stack trace:\n\n%s", debug.Stack())
			exitCode = 1
		}
	}()

	// Ensure benchmarking is closed on all exit paths, reading the files once the flags have set them up.
	defer func() { benchmark.CloseBenchFiles(logger.Pl, vars.BenchmarkFiles, "", nil) }()

	// Parse configuration.
	if err := cfg.Execute(); err != nil {
		report.Error(err)
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintf(os.Stderr, "\n")
		return 1
	}

	// Early exit if not executing.
	if !abstractions.GetBool("execute") {
		fmt.Fprintf(os.Stderr, "\n")
		return 0
	}

	// Setup context for cancellation.
	// Skip SIGHUP if ignored at startup (e.g. nohup), else Notify re-enables it.
	sigs := []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT}
	if !signal.Ignored(syscall.SIGHUP) {
		sigs = append(sigs, syscall.SIGHUP)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), sigs...)
	defer cancel()

	// Log POST goroutine.
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				logger.SendLogs()
			}
		}
	}()

	// Ensure log POST on main() exit.
	defer logger.SendLogs()

	// Initialize cached variables.
	if err := file.InitFetchFilesVars(); err != nil {
		logger.Pl.E("Failed to initialize variables to fetch files. Exiting...")
		cancel()
		return 1
	}

	// Initialize user input reader (used for prompting the user during program run).
	prompt.InitUserInputReader()

	// Process batches.
	wg := new(sync.WaitGroup)
	core := &models.Core{
		Ctx: ctx,
		Wg:  wg,
	}

	fdArray, err := processing.ProcessBatches(core)
	if err != nil {
		logger.Pl.E("error during batch loop: %v", err)
		cancel()
		wg.Wait()
		return 1
	}

	// Wait for all goroutines to finish.
	wg.Wait()

	// Process renames.
	if len(fdArray) > 0 {
		logger.Pl.I("Processing file renames for %d file(s)...", len(fdArray))

		if err := transformations.RenameFiles(ctx, fdArray); err != nil {
			logger.Pl.E("Error during file renaming: %v", err)
		}
		logger.Pl.S("File renaming complete!")

		// Write additional metadata files (NFOs) if requested.
		metabuilder.WriteNFOs(fdArray)

		// Save or strip the thumbnail sidecar beside each video, now it's in its final spot.
		file.UpdateThumbnailSidecars(ctx, fdArray)
	}

	// Check if shutdown was triggered by signal.
	select {
	case <-ctx.Done():
		logger.Pl.I("Shutdown was triggered by signal")
		exitCode = 1
	default:
	}
	if errs := vars.GetErrorArray(); len(errs) > 0 {
		logger.Pl.E("Finished with %d error(s)", len(errs))
		for _, err := range errs {
			report.Error(err)
		}
		exitCode = 1
	}

	// End program run.
	endTime := time.Now()
	fmt.Fprintf(os.Stderr, "\n")
	logger.Pl.I(endLogFormat, endTime.Format(timeFormat))
	logger.Pl.I(elapsedFormat, endTime.Sub(startTime).Seconds())
	return exitCode
}
