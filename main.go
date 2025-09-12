package go_grpc_template

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 1) migrate register

	// 2) server setting(signal notify)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	defer stop()

	secondSig := make(chan os.Signal, 1)
	signal.Notify(secondSig, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	defer signal.Stop(secondSig)
	go func() {
		<-ctx.Done()
		<-secondSig
		os.Exit(1)
	}()

}
