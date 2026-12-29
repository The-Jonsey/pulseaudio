// List-sinks prints the available outputs and marks the default with *.
package main

import (
	"fmt"
	"log"

	"github.com/the-jonsey/pulseaudio"
)

func main() {
	if err := listSinks(); err != nil {
		log.Fatal(err)
	}
}

func listSinks() error {
	client, err := pulseaudio.NewClient()
	if err != nil {
		return fmt.Errorf("connect to PulseAudio: %w", err)
	}
	defer client.Close()

	server, err := client.ServerInfo()
	if err != nil {
		return fmt.Errorf("get server info: %w", err)
	}
	sinks, err := client.Sinks()
	if err != nil {
		return fmt.Errorf("list sinks: %w", err)
	}
	for _, sink := range sinks {
		fmt.Println(describe(sink, server.DefaultSink))
	}
	return nil
}

func describe(sink pulseaudio.Sink, defaultName string) string {
	marker := " "
	if sink.Name == defaultName {
		marker = "*"
	}
	return fmt.Sprintf("%s %s (muted: %t)", marker, sink.GetFriendlyName(), sink.IsMute())
}
