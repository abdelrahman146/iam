package cmd

import (
	"errors"
	"fmt"
	"github.com/abdelrahman146/iam/internal/shared"
	"github.com/abdelrahman146/iam/internal/transport/rest/route"
	"github.com/abdelrahman146/iam/internal/transport/rest/server"
	"github.com/go-chi/chi/v5"
	"net/http"

	"github.com/spf13/cobra"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "run the iam service",
	Long:  `this command will run the iam service. `,
	Run:   runServe,
}

func init() {
	rootCmd.AddCommand(serveCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// serveCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// serveCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func runServe(cmd *cobra.Command, args []string) {
	logger := shared.NewLogger()
	r := route.NewRouter(logger)
	r.Route("/v1", func(r chi.Router) {
		route.RegisterSessionRoutes(r)
	})

	s := server.NewServer(router)

	// Create a done channel to signal when the shutdown is complete
	done := make(chan bool, 1)

	// Run graceful shutdown in a separate goroutine
	go server.GracefulShutdown(s, done)

	err := s.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		panic(fmt.Sprintf("http s error: %s", err))
	}

	// Wait for the graceful shutdown to complete
	<-done
	logger.Info("Graceful shutdown complete.")
}
