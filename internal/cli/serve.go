package cli

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"hop.top/kit/go/transport/api"
)

func newServeCmd(app *App) *cobra.Command {
	var addr string

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the rsx API server",
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Logger.Info("starting API server", "addr", addr)
			
			handler := api.NewRouter()
			handler.Handle("GET", "/health", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"status":"ok"}`)
			})

			return api.ListenAndServe(cmd.Context(), addr, handler)
		},
	}

	cmd.Flags().StringVar(&addr, "addr", ":8080", "address to listen on")
	return cmd
}
