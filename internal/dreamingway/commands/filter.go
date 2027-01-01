package commands

import "fmt"

// FilterCommands returns the commands whose name is in names, or an error if a name has no command.
// If names is empty, the result is empty, and a sync then deletes every command.
func FilterCommands(commands map[string]Command, names []string) (map[string]Command, error) {
	filtered := make(map[string]Command, len(names))

	for _, name := range names {
		found := false
		for key, cmd := range commands {
			if cmd.Command.CommandName() == name {
				filtered[key] = cmd
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown command: %q", name)
		}
	}

	return filtered, nil
}
