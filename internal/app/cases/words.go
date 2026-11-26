package cases

import (
	"fmt"
	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"net/url"
	"strconv"
	"strings"
)

const (
	evidenceNote = "These entries can be forged by a process running as root on this host. The command lines are written by the processes themselves."
	askNote      = "It answers only from the ledger of this host, and it cannot act: every action still needs your seal."
	sealNote     = "Sealing records your decision. This release does not carry the action out: do it yourself, then seal."
)

func caseID(id int) string { return fmt.Sprintf("%04d", id) }
func caseTo(id int) string { return "/decisions/" + caseID(id) }
func lineageTo(c casework.Case) string {
	return "/tree/" + url.PathEscape(string(c.Container)) + "?process=" + url.QueryEscape(string(c.Process))
}
func fallbackTitle(c casework.Case) string {
	return "Graph " + c.Graph + " proposes to " + words.ProposalHop(c.Propose)
}
func number(n int) string {
	names := [...]string{"Zero", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten"}
	if n >= 0 && n < len(names) {
		return names[n]
	}
	return strconv.Itoa(n)
}
func waitingClause(n int) words.Sentence {
	if n == 0 {
		return words.Sentence{words.Text("Nothing is waiting for your seal.")}
	}
	verb := " are"
	if n == 1 {
		verb = " is"
	}
	return words.Sentence{words.Link(number(n)+verb+" waiting for your seal.", "/decisions", false)}
}
func summary(n, reached, closed, person, dropped int) words.Sentence {
	subject := " cases are"
	if n == 1 {
		subject = " case is"
	}
	event, verb := "events", "were"
	if reached == 1 {
		event = "event"
	}
	if closed == 1 {
		verb = "was"
	}
	s := fmt.Sprintf("%s%s waiting for your seal. In the last 7 days, %d %s reached a graph: %d %s closed by the graph alone and %d came to a person.", number(n), subject, reached, event, closed, verb, person)
	if dropped > 0 {
		verb := "were"
		if dropped == 1 {
			verb = "was"
		}
		s += fmt.Sprintf(" %d %s not evaluated because the queue was full.", dropped, verb)
	}
	return words.Sentence{words.Text(s)}
}
func command(p ledger.ProcessRef) string {
	if p.Args == "" {
		return p.Binary
	}
	return p.Binary + " " + p.Args
}
func claimsText(claims []casework.Claim) words.Sentence {
	out := words.Sentence{}
	for i, c := range claims {
		if i > 0 {
			out = append(out, words.Text(" "))
		}
		out = append(out, words.Text(c.Text))
		for _, n := range c.Refs {
			out = append(out, words.Text(" "), words.Ref(n))
		}
	}
	return out
}
func explanationNote(state string) string {
	switch state {
	case "ready":
		return "The numbers point to the entries below. This is the model's reading: check it against them."
	case "writing":
		return "The explanation is still being written. Read the case again in a moment."
	case "declined":
		return "The model declined to explain these entries."
	case "failed":
		return "The model did not return a usable explanation."
	default:
		return "No language model is configured. Settings shows the selected protocol and key source. The route and the entries below are complete without it."
	}
}
func notJudged(j *decision.Judgment) string {
	if j != nil {
		switch j.Why {
		case "no-judge":
			key := "TYPESAFE_API_KEY"
			if j.Pin.Name == "liquid" {
				key = "LIQUID_API_KEY"
			}
			return fmt.Sprintf("No judge named %s is configured: set %s.", j.Pin.Name, key)
		case "pin-not-offered":
			return "The judge does not offer " + j.Pin.Version + "."
		case "budget":
			return "Today's budget is spent."
		}
	}
	return "The judge did not answer."
}
func answerWords(a decision.Answer) string {
	v := string(a)
	if v == "" {
		return ""
	}
	return strings.ToUpper(v[:1]) + v[1:]
}
