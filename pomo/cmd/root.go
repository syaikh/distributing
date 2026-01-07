/*
Copyright © 2025 Syaikhuddin
Copyrights apply to this source code.
Check LICENSE for details.
*/
package cmd

import (
	"errors"
	"fmt"
	"interactivetools/pomo/app"
	"interactivetools/pomo/pomodoro"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "pomo",
	Short: "Interactive Pomodoro Timer",
	// Uncomment the following line if your bare application
	// has an action associated with it:
	RunE: func(cmd *cobra.Command, args []string) error {
		repo, err := getRepo()
		if err != nil {
			return err
		}
		config := pomodoro.NewConfig(repo, viper.GetDuration("pomo"), viper.GetDuration("short"), viper.GetDuration("long"))
		return rootAction(config)
	},
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return initConfig(cmd)
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.pomo.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	// rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.pomo.yaml)")
	rootCmd.Flags().StringP("db", "d", "pomo.db", "Database file")
	rootCmd.Flags().DurationP("pomo", "p", 25*time.Minute, "Pomodoro duration")
	rootCmd.Flags().DurationP("short", "s", 5*time.Minute, "short duration")
	rootCmd.Flags().DurationP("long", "l", 15*time.Minute, "long duration")
}

func initConfig(cmd *cobra.Command) error {
	viper.SetEnvPrefix("POMO")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()

	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		// search for a config file in default location
		home, err := os.UserHomeDir()
		// cobra.CheckErr(err)
		if err != nil {
			os.Exit(1)
		}

		// viper.AddConfigPath(".")
		viper.AddConfigPath(home)
		// viper.SetConfigFile(".pomo")
		viper.SetConfigName(".pomo")
		viper.SetConfigType("yaml")
	}
	if err := viper.ReadInConfig(); err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFoundError) {
			return err
		}
	}
	err := viper.BindPFlags(cmd.Flags())
	if err != nil {
		return err
	}
	if file := viper.ConfigFileUsed(); file != "" {
		fmt.Println("Configuration inititalized. Using config file:", viper.ConfigFileUsed())
	}
	return nil
}

func rootAction(config *pomodoro.IntervalConfig) error {
	a, err := app.New(config)
	if err != nil {
		return err
	}
	return a.Run()
}
