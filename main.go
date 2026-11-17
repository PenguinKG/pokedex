package main

func main() {
	cfg := config{
		registry: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    commandHelp,
			},
		},
	}
	startRepl(&cfg)
}
