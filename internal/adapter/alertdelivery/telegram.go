package alertdelivery

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
)

func (s *Sink) sendTelegram(ctx context.Context, d alert.Destination, n alert.Notification) error {
	var chat any = d.ChatID
	if number, err := strconv.ParseInt(d.ChatID, 10, 64); err == nil {
		chat = number
	}
	body, err := json.Marshal(struct {
		Chat any    `json:"chat_id"`
		Text string `json:"text"`
	}{chat, notificationText(n)})
	if err != nil {
		return errors.New("cannot encode Telegram notification")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.telegramOrigin+"/bot"+d.BotToken+"/sendMessage", bytes.NewReader(body))
	if err != nil {
		return errors.New("invalid Telegram request")
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("Telegram request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("Telegram returned HTTP %d", resp.StatusCode)
	}
	const maxReply = 64 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxReply+1))
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	var answer struct {
		OK bool `json:"ok"`
	}
	if err != nil || len(data) > maxReply || json.Unmarshal(data, &answer) != nil || !answer.OK {
		return errors.New("Telegram did not acknowledge the message")
	}
	return nil
}
