package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"workflow/internal/engine"
	"workflow/internal/executor"
	"workflow/internal/scheduler"
	"workflow/internal/worker"

	"golang.org/x/sync/errgroup"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		fmt.Println("No arguments provided")
		os.Exit(1)
	}

	if args[0] != "server" {
		fmt.Println("Invalid argument. Please use 'server' as the first argument.")
		os.Exit(1)
	}

	if len(args) < 2 {
		fmt.Println("No service specified. Please provide a service name (executor, scheduler, worker).")
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop() // Always call to release resources.

	var services = make(map[string]func(context.Context) error, 4)
	services["executor"] = executor.Run
	services["scheduler"] = scheduler.Run
	services["worker"] = worker.Run
	services["engine"] = engine.Run

	wg, ctx := errgroup.WithContext(ctx)

	if args[1] == "standalone" {
		for name, run := range services {
			wg.Go(func() error {
				return startServices(name, run, ctx)
			})
		}
	} else if run, ok := services[args[1]]; ok {
		wg.Go(func() error {
			return startServices(args[1], run, ctx)
		})
	} else {
		fmt.Printf("Invalid service name: %s. Please provide a valid service name.\n", args[1])
		os.Exit(1)
	}

	<-ctx.Done() // Wait for signal
	fmt.Println("Shutdown requested")

	// Wait for all goroutines to finish cleanup
	err := wg.Wait()
	if err != nil {
		fmt.Printf("Error waiting for goroutines: %v\n", err)
	}

	fmt.Println("All services stopped")
}

func startServices(name string, run func(context.Context) error, ctx context.Context) error {
	fmt.Printf("Starting %s service...\n", name)
	err := run(ctx)
	if err != nil {
		fmt.Printf("Error running %s service: %v\n", name, err)
		return err
	}

	return nil
}
