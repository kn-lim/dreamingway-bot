package constants

const (
	// MaxReplyText is the most variable text, in bytes, that a reply shows.
	// It leaves room for the rest of the reply, because Discord refuses a message of more than 2000 characters.
	MaxReplyText = 1800

	Unauthorized = "You do not have permission to run the command."
	ServerOnly   = "You can only use this command in a Discord server."

	CommandFailed   = "Something went wrong with `/%s`. Check the bot's logs for details."
	CommandNotFound = "The command `/%s` does not exist."
	CommandNoReply  = "`/%s` finished without a reply."

	InvalidRoll = "Invalid roll: %s."
)
