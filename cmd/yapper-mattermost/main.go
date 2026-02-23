package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/AleksaSvitlica/yapper"
	mattermost "github.com/AleksaSvitlica/yapper-mattermost"
	"github.com/AleksaSvitlica/yapper/history"
	"github.com/AleksaSvitlica/yapper-mattermost/config"
)

const (
	exitCodeSuccess          = 0
	exitCodeError            = 1
	exitCodeInvalidArguments = 2
)

func main() {
	os.Exit(execute(os.Args[1:]))
}

func execute(args []string) int {
	cmd := flag.NewFlagSet("yapper-mattermost", flag.ContinueOnError)
	yapperConfigPath := cmd.String("yapper-config", "", "Path to a yapper config file.")
	mmConfigPath := cmd.String("mattermost-config", "", "Path to a yapper-mattermost config file.")
	pathToHistory := cmd.String("history", "history.json", "Path to a yapper history file. The updated history will be written to this file as well.")
	weeksOfPairings := cmd.Int("weeks", 1, "Number of weeks of pairings to generate.")
	if err := cmd.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing arguments: %v\n", err)
		return exitCodeInvalidArguments
	}

	yapperConfig, err := yapper.NewConfigFromFile(*yapperConfigPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing config file: %v\n", err)
		return exitCodeError
	}

	mmConfig, err := config.NewConfigFromFile(*mmConfigPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing config file: %v\n", err)
		return exitCodeError
	}

	hist, err := getHistoryFromFile(*pathToHistory, true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting history from file: %v\n", err)
		return exitCodeError
	}

	weeklyPairings, err := yapper.GeneratePairings(yapperConfig, &hist, *weeksOfPairings)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating pairings: %v\n", err)
		return exitCodeError
	}

	if err := writeHistoryToFile(hist, *pathToHistory); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing updated history to file: %s, %v\n", *pathToHistory, err)
		return exitCodeError
	}

	if err := sendPairingsNotification(weeklyPairings, mmConfig); err != nil {
		fmt.Fprintf(os.Stderr, "Error sending notification: %v\n", err)
		return exitCodeError
	}

	return exitCodeSuccess
}

func sendPairingsNotification(weeklyPairings []yapper.Pairings, cfg *config.Config) error {
	if len(weeklyPairings) == 1 {
		return sendSingleWeekNotification(weeklyPairings[0], cfg)
	}

	return sendMultiWeekNotification(weeklyPairings)
}

func sendSingleWeekNotification(pairings yapper.Pairings, cfg *config.Config) error {
	yapClient, err := mattermost.NewYapperClient(cfg.ServerURL, cfg.Token, cfg.BotUsername)
	if err != nil {
		return err
	}

	switch cfg.ChannelType {
	case "direct":
		if err := yapClient.ConfigureForDirectMessage(cfg.ChannelName); err != nil {
			return fmt.Errorf("failed to configure direct message: %w", err)
		}
	default:
		if err := yapClient.ConfigureForChannel(cfg.TeamName, cfg.ChannelName); err != nil {
			return fmt.Errorf("failed to configure channel: %w", err)
		}
	}

	year, week := time.Now().ISOWeek()
	introMsg := fmt.Sprintf("%d, week %d :partyparrot: One-on-one pairings :pika-wave:", year, week)
	yapClient.SendMessage(introMsg)
	for id1, id2 := range pairings.All() {
		msg := fmt.Sprintf("Pairing: @%s and @%s", id1, id2)
		if err := yapClient.SendMessage(msg); err != nil {
			return err
		}
	}

	return nil
}

func sendMultiWeekNotification(weeklyPairings []yapper.Pairings) error {
	return fmt.Errorf("multi-week notifications not implemented yet")
}

// getHistoryFromFile will get the history from a file at the given path.
// If allowMissing is true then an empty history will be returned if the file does not exist.
func getHistoryFromFile(path string, allowMissing bool) (history.History, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		if allowMissing {
			return history.History{}, nil
		}
		return history.History{}, fmt.Errorf("history file does not exist: %s, %w", path, err)
	} else if err != nil {
		return history.History{}, err
	}

	hist, err := history.NewHistoryFromFile(file)
	if err != nil {
		return history.History{}, err
	}

	if err := file.Close(); err != nil {
		return history.History{}, err
	}

	return hist, nil
}

func writeHistoryToFile(hist history.History, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("error creating history output file: %s, %w", path, err)
	}

	if err := hist.Export(file); err != nil {
		return fmt.Errorf("error exporting history to file: %s, %w", path, err)
	}

	if err := file.Close(); err != nil {
		return err
	}

	return nil
}
