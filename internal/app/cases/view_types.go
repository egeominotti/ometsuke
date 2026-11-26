package cases

import (
	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"time"
)

type Decisions struct {
	Summary words.Sentence
	Waiting []WaitingCase
	Sealed  []SealedCase
}
type WaitingCase struct {
	ID, Label, To, Severity, Title, Command, Action string
	At                                              time.Time
	Confidence                                      float64
	Uncertain                                       bool
}
type SealedCase struct {
	ID, Title, Reason, Action, By string
	Verdict                       audit.Verdict
	At                            time.Time
}
type Overview struct {
	Clause words.Sentence
	Cases  []OverviewCase
}
type OverviewCase struct {
	ID, To, Severity, Container, Title, Command string
	At                                          time.Time
	Hops                                        []Hop
	Primary                                     bool
}
type Hop struct {
	Text, Value       string
	Uncertain, Action bool
}
type Detail struct {
	ID, Label, Status, Severity, Container, Host, Title, Command string
	OpenedAt                                                     time.Time
	Explanation                                                  words.Sentence
	ExplanationNote                                              string
	Confidence                                                   Confidence
	Graph                                                        Link
	Steps                                                        []Step
	Backing                                                      Reading
	Evidence                                                     []EvidenceRow
	EvidenceNote                                                 string
	Ask                                                          AskForm
	Seal                                                         SealForm
	CanSeal                                                      bool
	Sealed                                                       *RecordedSeal
}
type Confidence struct {
	Value float64
	Note  string
}
type Link struct{ Label, To string }
type Reading struct{ Text, Tone string }
type Step struct {
	Kind, Question, Note, Answer, Target string
	Probability, Low, High               *float64
}
type EvidenceRow struct {
	N          int
	At         time.Time
	Kind, Text string
	PID        int
	Severity   string
}
type AskForm struct {
	Note    string
	Answers []Answer
}
type Answer struct {
	Question string
	Answer   words.Sentence
}
type SealForm struct{ Note, ReasonDraft, ApproveLabel, LineageTo string }
type RecordedSeal struct {
	Verdict    audit.Verdict
	At         time.Time
	By, Reason string
}
type EntryView struct {
	Title, AskTo, CaseTo string
	Explanation          words.Sentence
}
type ProcessView struct{ CaseLabel, CaseTo string }
