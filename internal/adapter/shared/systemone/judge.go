package systemone

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// modelRunes is the most characters of a model's name an error quotes.
const modelRunes = 64

// Judge is a port.Judge on a System One endpoint.
type Judge struct {
	name   string
	client Client
}

var _ port.Judge = Judge{}

// NewJudge is the judge called name that asks at baseURL followed by path,
// with the key key returns, which comes from the variable keyName. baseURL
// must be https, or http on a loopback host, with no user, query or
// fragment: the key is sent to nothing else.
func NewJudge(name, baseURL, path, keyName string, key func() string) (Judge, error) {
	endpoint, err := Endpoint(baseURL, path)
	if err != nil {
		return Judge{}, err
	}
	if key == nil || keyName == "" {
		return Judge{}, errs.Invalid("The judge needs its key", "Name the variable the key comes from")
	}
	return Judge{name: name, client: Client{URL: endpoint, Key: key, KeyName: keyName}}, nil
}

// Endpoint joins baseURL and path after checking baseURL as NewJudge says.
func Endpoint(baseURL, path string) (string, error) {
	u, err := url.Parse(baseURL)
	ok := err == nil && u.User == nil && u.Host != "" && u.Hostname() != "" &&
		u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" &&
		(u.Scheme == "https" || u.Scheme == "http" && loopback(u.Hostname()))
	if !ok {
		return "", errs.Invalid("The judge's address is refused",
			"Use an https URL, or http on a loopback host, without a user, a query or a fragment")
	}
	return strings.TrimSuffix(u.String(), "/") + path, nil
}

func loopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// Name returns the judge's name.
func (j Judge) Name() string { return j.name }

// Judge asks proposition about document with model. An answer whose model
// is set and is not model is an error and no judgment; its usage is
// returned all the same, since the question was billed.
func (j Judge) Judge(ctx context.Context, model, proposition, document string) (decision.Judgment, budget.Usage, error) {
	if strings.TrimSpace(model) == "" || strings.TrimSpace(proposition) == "" {
		return decision.Judgment{}, budget.Usage{}, errs.Invalid("The judge needs a model and a proposition", "Pin an exact model and ask a proposition")
	}
	ans, err := j.client.Ask(ctx, model, document, proposition)
	if err != nil {
		return decision.Judgment{}, ans.Usage, err
	}
	if ans.Model != "" && ans.Model != model {
		return decision.Judgment{}, ans.Usage, errs.Unavailable("The judge answered as another model",
			fmt.Sprintf("asked %s, answered as %s", excerpt(model, ""), quoteModel(ans.Model, j.client.Key())))
	}
	return decision.Judgment{Judged: true, Probability: ans.Probability, Pin: decision.JudgePin{Name: j.name, Version: model}}, ans.Usage, nil
}

// quoteModel is a model's name from an answer, fit to quote, without key.
func quoteModel(m, key string) string {
	m = excerpt(m, key)
	if r := []rune(m); len(r) > modelRunes {
		return string(r[:modelRunes]) + "…"
	}
	return m
}

// Offers answers true: neither judge documents the shape of its list of
// models (docs/research/decision-models.md), so neither can say.
func (Judge) Offers(ctx context.Context, _ string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return true, nil
}
