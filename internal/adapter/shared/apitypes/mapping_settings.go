package apitypes

import "github.com/egeominotti/ometsuke/internal/app/settings"

func FromSettings(v settings.View) Settings {
	links := make([]SettingsLink, 0, len(v.Links))
	for _, l := range v.Links {
		links = append(links, SettingsLink{Name: l.Name, Role: l.Role, Address: l.Address, State: l.State, Tone: SettingsTone(l.Tone)})
	}
	choices := make([]BudgetChoice, 0, len(v.Judgment.WhenOut))
	for _, c := range v.Judgment.WhenOut {
		choices = append(choices, BudgetChoice{Label: c.Label, Selected: c.Selected})
	}
	rows := make([]SettingsAccessRow, 0, len(v.Access.Rows))
	for _, r := range v.Access.Rows {
		row := SettingsAccessRow{Label: r.Label, Value: r.Value}
		if r.Mono {
			mono := true
			row.Mono = &mono
		}
		rows = append(rows, row)
	}
	return Settings{
		Links: links, LinksNote: v.LinksNote,
		Judgment: JudgmentSettings{Low: v.Judgment.Low, High: v.Judgment.High, Cut: v.Judgment.Cut, Note: v.Judgment.Note,
			BudgetPercent: v.Judgment.BudgetPercent, WhenOut: choices, WhenOutNote: v.Judgment.WhenOutNote},
		Access: SettingsAccess{Rows: rows, Redact: SettingsRedact{Checked: v.Access.Redact.Checked,
			Label: v.Access.Redact.Label, Note: v.Access.Redact.Note}},
	}
}
