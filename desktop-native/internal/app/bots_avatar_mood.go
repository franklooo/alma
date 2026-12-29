package app

import (
	"strings"

	"github.com/yetone/alma/desktop-native/internal/api"
)

// botMoodOf is what a bot is doing, as its live avatar shows it: asleep
// while turned off; thinking while it replies, in its DM or in a room;
// listening while voice dictation is recording into its DM;
// failed while its last DM reply failed unseen; with news while its DM has
// unread replies; else idle.
//
// Note: botMoodWork has no dedicated per-bot tool-execution event source yet,
// so it is intentionally left unwired here.
func (a *App) botMoodOf(bot *api.BotProfile) botMood {
	if bot == nil {
		return botMoodIdle
	}
	if !bot.Enabled {
		return botMoodSleep
	}
	dm := ""
	if bot.DmThreadID != nil {
		dm = *bot.DmThreadID
	}
	if dm != "" && a.generating[dm] {
		return botMoodThinking
	}
	for tid, ba := range a.bots.speaking {
		if ba != nil && ba.BotID == bot.ID && a.generating[tid] {
			return botMoodThinking
		}
	}
	if dm != "" && a.sp.phase == spRecording && a.sp.key == dm {
		return botMoodListen
	}
	if dm != "" && a.current != dm {
		if a.ux26Failed(dm) {
			return botMoodError
		}
		if a.threadUnread(dm) {
			return botMoodNotify
		}
	}
	return botMoodIdle
}

// botMessageMood is a bot's message header's: working while a tool call in
// the streaming reply is still in flight; speaking while the reply streams;
// failed when it is the thread's last and its turn failed.
func (a *App) botMessageMood(m *api.Message, streaming, last bool) botMood {
	switch {
	case streaming:
		if botMessageHasActiveTool(m) {
			return botMoodWork
		}
		return botMoodSpeak
	case last && a.w8().failed[m.ThreadID]:
		return botMoodError
	}
	return botMoodIdle
}

// botMessageHasActiveTool reports whether m contains a tool-call part that has
// not yet reached a terminal state (output-available / output-error /
// output-denied).
func botMessageHasActiveTool(m *api.Message) bool {
	if m == nil {
		return false
	}
	for i := range m.Message.Parts {
		pt := &m.Message.Parts[i]
		if (strings.HasPrefix(pt.Type, "tool-") || pt.ToolCallID != "") && bpgStreaming(pt) {
			return true
		}
	}
	return false
}
