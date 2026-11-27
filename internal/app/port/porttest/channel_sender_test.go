package porttest_test

import (
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
)

func TestChannelSenderContract(t *testing.T) {
	d := alert.Destination{Channel: alert.Telegram, ChatID: "@test_channel", BotToken: "123456:test"}
	s := &porttest.ChannelSender{}
	porttest.RunChannelSenderContract(t, s, d)
	failed := errors.New("simulated failure")
	s.Errors = map[alert.Channel]error{alert.Telegram: failed}
	if !errors.Is(s.Send(t.Context(), d, alert.Notification{}), failed) {
		t.Fatal("lost configured Telegram failure")
	}
}
