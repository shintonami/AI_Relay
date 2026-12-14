package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/shintonami/AI_Relay/internal/runtime/ollama"
)

func listModels(args []string) error {
	flags := flag.NewFlagSet("models", flag.ExitOnError)
	address := flags.String("url", "http://127.0.0.1:8080", "Relay base URL")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("usage: relay models [-url http://127.0.0.1:8080]")
	}
	client, err := ollama.NewClient(*address)
	if err != nil {
		return fmt.Errorf("invalid Relay base URL: %w", err)
	}
	list, err := client.ListModels(context.Background())
	if err != nil {
		return fmt.Errorf("list models through Relay: %w", err)
	}
	if len(list.Data) == 0 {
		_, err := fmt.Fprintln(os.Stdout, "No models available.")
		return err
	}
	table := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(table, "NODE\tMODEL ID")
	for _, model := range list.Data {
		node, _, qualified := strings.Cut(model.ID, "::")
		if !qualified {
			node = "local"
		}
		fmt.Fprintf(table, "%s\t%s\n", node, model.ID)
	}
	return table.Flush()
}
