package bot

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestSafeRecoversPanic(t *testing.T) {
	// Must keep the exact handler type discordgo dispatches on.
	var h func(*discordgo.Session, *discordgo.MessageCreate) = Safe("test", func(s *discordgo.Session, m *discordgo.MessageCreate) {
		_ = m.Member.Roles // nil Member, panics
	})
	h(nil, &discordgo.MessageCreate{Message: &discordgo.Message{}})
}

func TestMemberRolesNil(t *testing.T) {
	if memberRoles(nil) != nil {
		t.Fatal("expected nil roles for nil member")
	}
	if IsMod(memberRoles(nil), "someone") {
		t.Fatal("nil member must not be a mod")
	}
}
