package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/WilliamSampaio/cerne-cli/internal/localization"
)

func runConfig(args []string, stdout, stderr io.Writer, messages localizer, home string) int {
	if len(args) == 1 && args[0] == "--help" {
		fmt.Fprint(stdout, messages.text(messageConfigHelp))
		return 0
	}
	if home == "" {
		fmt.Fprint(stderr, messages.text(messageHomeUnavailable))
		return 1
	}
	if len(args) == 3 && args[0] == "set" && args[1] == "language" {
		language, err := localization.Parse(args[2])
		if err != nil {
			fmt.Fprint(stderr, messages.text(messageInvalidLanguage, args[2]))
			return 2
		}
		if err := localization.Set(home, language); err != nil {
			renderConfigFailure(stderr, messages, err)
			return 1
		}
		fmt.Fprint(stdout, messages.text(messageConfigSet, language))
		return 0
	}
	if len(args) == 2 && args[0] == "get" && args[1] == "language" {
		config, present, err := localization.Load(home)
		if err != nil {
			renderConfigFailure(stderr, messages, err)
			return 1
		}
		if !present {
			fmt.Fprint(stdout, messages.text(messageConfigGetUnset))
		} else {
			fmt.Fprint(stdout, messages.text(messageConfigGet, config.Language))
		}
		return 0
	}
	if len(args) == 2 && args[0] == "unset" && args[1] == "language" {
		if err := localization.Unset(home); err != nil {
			renderConfigFailure(stderr, messages, err)
			return 1
		}
		fmt.Fprint(stdout, messages.text(messageConfigUnset))
		return 0
	}
	fmt.Fprint(stderr, messages.text(messageConfigUsage))
	return 2
}

func renderConfigFailure(stderr io.Writer, messages localizer, err error) {
	var failure localization.ConfigFailure
	if !errors.As(err, &failure) {
		fmt.Fprint(stderr, messages.text(messageConfigRead))
		return
	}
	id := map[string]messageID{
		localization.ConfigUnsafe:  messageConfigUnsafe,
		localization.ConfigRead:    messageConfigRead,
		localization.ConfigInvalid: messageConfigInvalid,
		localization.ConfigWrite:   messageConfigWrite,
	}[failure.Code]
	if id == "" {
		id = messageConfigRead
	}
	fmt.Fprint(stderr, messages.text(id))
}
