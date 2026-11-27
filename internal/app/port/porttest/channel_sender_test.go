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
	porttest.RunChannelSenderContract(t, s, alert.Destination{Channel: alert.Email, SMTPHost: "127.0.0.1", SMTPPort: 25, SMTPMode: "loopback", From: "from@example.test", To: "to@example.test"})
	failed := errors.New("simulated failure")
	s.Errors = map[alert.Channel]error{alert.Telegram: failed}
	if !errors.Is(s.Send(t.Context(), d, alert.Notification{}, nil), failed) {
		t.Fatal("lost configured Telegram failure")
	}
}
