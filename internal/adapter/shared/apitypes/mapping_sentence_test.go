package apitypes_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/words"
)

func TestASentenceMapsFieldByField(t *testing.T) {
	at := time.Date(2026, 11, 25, 13, 41, 0, 0, time.FixedZone("x", 3600))
	got, err := json.Marshal(apitypes.FromSentence(words.Sentence{
		words.Text("Tetragon is connected. "),
		words.Strong("1 enforces"),
		words.Code("/usr/bin/curl"),
		words.Toned(words.Success, "None were lost."),
		words.At(at, "3 events were lost at {at}", words.Warning),
		words.At(at, "what you see ends at {at}", ""),
		words.Link("ometsuke-lab-exec", "/policies/ometsuke-lab-exec", true),
		words.Link("Open the ledger", "/events", false),
		words.Ref(4),
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"kind":"text","text":"Tetragon is connected. "},` +
		`{"kind":"strong","text":"1 enforces"},` +
		`{"kind":"code","text":"/usr/bin/curl"},` +
		`{"kind":"tone","text":"None were lost.","tone":"success"},` +
		`{"at":"2026-11-25T12:41:00Z","kind":"at","text":"3 events were lost at {at}","tone":"warning"},` +
		`{"at":"2026-11-25T12:41:00Z","kind":"at","text":"what you see ends at {at}"},` +
		`{"code":true,"kind":"link","text":"ometsuke-lab-exec","to":"/policies/ometsuke-lab-exec"},` +
		`{"code":false,"kind":"link","text":"Open the ledger","to":"/events"},` +
		`{"kind":"ref","ref":4,"text":""}]`
	if string(got) != want {
		t.Errorf("sentence =\n%s\nwant\n%s", got, want)
	}
}

func TestAnEmptySentenceIsAnEmptyArray(t *testing.T) {
	got, _ := json.Marshal(apitypes.FromSentence(nil))
	if string(got) != "[]" {
		t.Errorf("FromSentence(nil) = %s, want []", got)
	}
}

func TestEveryKindAndToneIsAContractValue(t *testing.T) {
	for _, k := range []string{words.KindText, words.KindStrong, words.KindCode, words.KindTone, words.KindAt, words.KindLink, words.KindRef} {
		if !apitypes.SentencePartKind(k).Valid() {
			t.Errorf("kind %q is not in the contract", k)
		}
	}
	for _, tone := range []string{words.Danger, words.Warning, words.Info, words.Live, words.Success} {
		if !apitypes.Tone(tone).Valid() {
			t.Errorf("tone %q is not in the contract", tone)
		}
	}
	if n := len(generated(t, "SentencePartKind")); n != 7 {
		t.Errorf("the contract has %d kinds, words 7", n)
	}
	if n := len(generated(t, "Tone")); n != 5 {
		t.Errorf("the contract has %d tones, words 5", n)
	}
}
