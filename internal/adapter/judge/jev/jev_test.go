package jev_test

import (
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/judge/jev"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/systemone/systemonetest"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestMeetsContract(t *testing.T) {
	porttest.RunJudgeContract(t, systemonetest.Fixture("jev", "/v1/systemone", "TYPESAFE_API_KEY", "jev-1.14.0", jev.New))
}

func TestPostsToItsOwnPath(t *testing.T) {
	srv := systemonetest.Serve(t, "/v1/systemone", false)
	j, err := jev.New(srv.URL+"/", "TYPESAFE_API_KEY", func() string { return systemonetest.Key })
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := j.Judge(t.Context(), "jev-1.14.0", porttest.JudgeProposition, porttest.JudgeDocument(t))
	if err != nil || got.Probability != systemonetest.Probability {
		t.Errorf("Judge at /v1/systemone = %+v, %v; want the service's answer", got, err)
	}
}

func TestRefusesAnAddressAKeyMustNotReach(t *testing.T) {
	key := func() string { return "k" }
	for _, base := range []string{"http://example.com", "http://10.0.0.1:8080", "ftp://127.0.0.1", "https://user@api.example.com", "https://api.example.com?x=1", "https://api.example.com/#f", "", "https://"} {
		if _, err := jev.New(base, "TYPESAFE_API_KEY", key); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("New(%q) = %v; want errs.ErrInvalid", base, err)
		}
	}
	for _, base := range []string{"https://api.example.com", "http://127.0.0.1:8080", "http://[::1]:8080", "http://localhost:9"} {
		if _, err := jev.New(base, "TYPESAFE_API_KEY", key); err != nil {
			t.Errorf("New(%q) = %v; want it accepted", base, err)
		}
	}
	if _, err := jev.New("https://api.example.com", "TYPESAFE_API_KEY", nil); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("New without a key function = %v; want errs.ErrInvalid", err)
	}
}
