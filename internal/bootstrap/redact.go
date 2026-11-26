package bootstrap

import (
	"errors"
	"fmt"
	"strings"
)

// What an error may quote of what the operator typed. A command line or a
// config file can hold a pasted credential where a name was expected, so an
// error quotes a name only when it is shaped like one of Ometsuke's own and
// says "(not shown)" otherwise.
const (
	maxShownKey  = 40
	maxShownFlag = 24
)

// keyPrefixes are the established setting families with readable names.
var keyPrefixes = []string{"OMETSUKE_", "TYPESAFE_", "LIQUID_", "ANTHROPIC_"}

// showableKey reports whether an error may quote key: a variable name of at
// most 40 characters that starts like one of Ometsuke's settings.
func showableKey(key string) bool {
	if !isSettingName(key) || len(key) > maxShownKey {
		return false
	}
	if fileKeys[key] {
		return true
	}
	for _, p := range keyPrefixes {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}

// showableFlag reports whether an error may quote a flag name: lower-case
// letters and hyphens, at most 24 characters, as every flag of Ometsuke is.
func showableFlag(name string) bool {
	return name != "" && len(name) <= maxShownFlag &&
		!strings.ContainsFunc(name, func(r rune) bool { return r != '-' && (r < 'a' || r > 'z') })
}

// flagError rewrites an error of flag.FlagSet.Parse so that it quotes no
// value: the flag package quotes whole arguments in some of its errors.
func flagError(err error) error {
	msg := err.Error()
	if name, ok := strings.CutPrefix(msg, "flag provided but not defined: -"); ok {
		if showableFlag(name) {
			return fmt.Errorf("unknown flag -%s: ometsuke -h lists the flags", name)
		}
		return errors.New("unknown flag (not shown): ometsuke -h lists the flags")
	}
	if name, ok := strings.CutPrefix(msg, "flag needs an argument: -"); ok && showableFlag(name) {
		return fmt.Errorf("flag -%s needs a value", name)
	}
	return errors.New("the command line is malformed (not shown): give each flag as -name value or -name=value")
}

// unexpectedArgument is the error for a positional argument, which may be a
// setting typed as NAME=VALUE: it quotes NAME when it is showable, never VALUE.
func unexpectedArgument(arg string) error {
	if name, _, ok := strings.Cut(arg, "="); ok && showableKey(name) {
		return fmt.Errorf("unexpected argument %s=…: ometsuke takes only flags; a setting goes in the environment or the -config file", name)
	}
	return errors.New("unexpected argument (not shown): ometsuke takes only flags")
}
