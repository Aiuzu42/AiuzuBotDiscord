package bot

import (
	"runtime/debug"

	"github.com/bwmarrin/discordgo"
	log "github.com/sirupsen/logrus"
)

// Safe wraps a discordgo event handler so a panic inside it is logged with its
// stack trace instead of killing the whole bot. discordgo does not recover
// panics in handlers by itself.
func Safe[T any](name string, h func(*discordgo.Session, T)) func(*discordgo.Session, T) {
	return func(s *discordgo.Session, e T) {
		defer LogPanic(name)
		h(s, e)
	}
}

// LogPanic recovers a panic and logs it. Call it with defer at the top of any goroutine.
func LogPanic(where string) {
	if r := recover(); r != nil {
		log.Errorf("[%s]Recovered from panic: %v\n%s", where, r, debug.Stack())
	}
}
