package alertdelivery

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func TestChannelSenderContracts(t *testing.T) {
	t.Run("email", func(t *testing.T) {
		d := smtpListener(t, func(c net.Conn) error { return smtpConversation(c, "loopback", nil, make(chan string, 1)) })
		porttest.RunChannelSenderContract(t, New(), d)
	})
	t.Run("telegram", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, `{"ok":true,"result":{"message_id":1}}`)
		}))
		defer srv.Close()
		s, err := NewWithTelegramLoopback(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		porttest.RunChannelSenderContract(t, s, telegramDest)
	})
}
