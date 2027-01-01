package constants

// Replies of the game server commands.
// In "/%s", the value is the name of the command.
// Every other %s is the name of the game.
const (
	GameServerStart = "Starting the %s server..."
	GameServerStop  = "Stopping the %s server..."

	GameHostNotRunning = "The %s server is not running. Run `/%s start` first."
	GameRCONFailed     = "The %s server did not run the command. It may still be loading, so check `/%s status`."
	GameInvalidCommand = "The RCON command must not start with `-`."

	GameStartHostStopped = "The %s server stopped before it was online. Run `/%s start` to try again."
	GameStartLoading     = ":yellow_circle: Server is still loading, run `/%s status` :yellow_circle:"

	GameStatusOffline  = ":red_circle: %s Server is Offline :red_circle:"
	GameStatusChanging = ":yellow_circle: %s Server is starting or stopping :yellow_circle:"
	GameStatusLoading  = ":yellow_circle: %s Server is still loading :yellow_circle:"
	GameStatusOnline   = ":green_circle: %s Server is Online :green_circle:"
)
