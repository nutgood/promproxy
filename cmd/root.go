package cmd

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/nutgood/promproxy/config"
	"github.com/nutgood/promproxy/internal/proxy"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var logger *slog.Logger
var mux *http.ServeMux

var rootCmd = &cobra.Command{
	Use:   "promproxy",
	Short: "Proxy prometheus federation",
	Run: func(cmd *cobra.Command, args []string) {

		if err := viper.ReadInConfig(); err != nil {
			log.Fatalf("Error reading config file, %s", err)
		}

		cfg, err := config.LoadConfig()
		if err != nil {
			log.Fatalf("Error loading config: %s", err)
		}

		mux = http.NewServeMux()

		for upstreamName, upstream := range cfg.Upstream {
			proxy.Proxy(logger, mux, upstreamName, upstream)
		}

		listen := viper.GetString("listen")
		logger.Info("Starting server", "listen", listen)
		http.ListenAndServe(listen, mux)
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	viper.SetConfigName("config")
	viper.AddConfigPath(".")
	viper.AddConfigPath("/etc/promproxy")
	viper.AutomaticEnv()

	logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	rootCmd.PersistentFlags().String("listen", ":8080", "listen address")
	viper.BindPFlag("listen", rootCmd.PersistentFlags().Lookup("listen"))

}
