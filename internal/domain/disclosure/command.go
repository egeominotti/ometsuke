package disclosure

import (
	"path"
	"strings"
)

// redactCommand consumes whole rendered arguments. A shell's -c operand
// gets one further pass with shell command separators and quoting enabled.
func redactCommand(text string, shell bool) (string, int) {
	e := edits{source: text}
	tool, prev := "", ""
	for pos := 0; pos < len(text); {
		a := nextArg(text, pos, shell)
		if a.start == a.end {
			break
		}
		if strings.ContainsAny(text[pos:a.start], "();|&\n\r") {
			tool, prev = "", ""
		}
		pos = a.end
		v := text[a.lo:a.hi]
		if !shell && prev == "-c" && (tool == "sh" || tool == "bash" || tool == "dash" || tool == "") {
			clean, n := redactCommand(v, true)
			e.change(a.lo, a.hi, clean, n)
			prev = ""
			continue
		}
		if end, ok := redactHeader(&e, a); ok {
			pos = end
			prev = ""
			continue
		}
		name := path.Base(v[strings.LastIndexAny(v, "\"'(;|&")+1:])
		switch {
		case name == "sh" || name == "bash" || name == "dash" || name == "curl" || name == "redis-cli" || name == "sshpass" || strings.HasPrefix(name, "mysql") || strings.HasPrefix(name, "mariadb"):
			tool = name
		}
		if end, ok := toolValue(&e, a, tool, shell); ok {
			pos = end
		} else if offset, found := assignmentValue(v); found {
			if offset < len(v) {
				replaceValue(&e, a.lo+offset, a.hi)
			} else {
				pos = argumentValue(&e, a.end, shell)
			}
		} else if onlyName.MatchString(v) && secretValue(v) && (strings.HasPrefix(v, "-") || strings.EqualFold(prev, "WITH") || nextEquals(text, a.end)) {
			pos = argumentValue(&e, a.end, shell)
		} else if a.incomplete || shell && strings.ContainsAny(v, " \t") && credentialHint.MatchString(v) {
			e.replace(a.lo, a.hi)
		} else if !shell && strings.ContainsAny(v, " \t") {
			// Also inspect quoted command fragments in unstructured event
			// fields where the shell executable is absent.
			clean, n := redactCommand(v, true)
			e.change(a.lo, a.hi, clean, n)
		}
		prev = v
	}
	return e.result()
}

func nextEquals(s string, pos int) bool {
	for pos < len(s) && horizontal(s[pos]) {
		pos++
	}
	return pos < len(s) && s[pos] == '='
}

// Find only a name and separator before considering whether to skip it.
// A chain of password_file= names is scanned once, even when its final
// assignment holds a real secret.
func assignmentValue(v string) (int, bool) {
	for pos := 0; pos < len(v); {
		m := assignment.FindStringSubmatchIndex(v[pos:])
		if m == nil {
			break
		}
		name := v[pos+m[2] : pos+m[3]]
		pos += m[1]
		if secretValue(name) {
			return pos, true
		}
	}
	return 0, false
}

func toolValue(e *edits, a argument, tool string, shell bool) (int, bool) {
	v := e.source[a.lo:a.hi]
	switch {
	case tool == "curl" && (v == "-u" || v == "--user" || strings.HasPrefix(v, "--user=") || strings.HasPrefix(v, "-u") && len(v) > 2):
		if v == "-u" || v == "--user" {
			a = sameLineArg(e.source, a.end, shell)
			v = e.source[a.lo:a.hi]
		}
		i := strings.IndexByte(v, ':')
		if i < 0 {
			return a.end, false
		}
		e.replace(a.lo+i+1, a.hi)
	case (strings.HasPrefix(tool, "mysql") || strings.HasPrefix(tool, "mariadb")) && strings.HasPrefix(v, "-p") && len(v) > 2 && v != "-pass" && v != "-passin" && v != "-passout":
		e.replace(a.lo+2, a.hi)
	case tool == "redis-cli" && v == "-a" || tool == "sshpass" && v == "-p":
		return argumentValue(e, a.end, shell), true
	case v == "-pass" || v == "-passin" || v == "-passout":
		a = sameLineArg(e.source, a.end, shell)
		if !strings.HasPrefix(e.source[a.lo:a.hi], "pass:") {
			return a.end, false
		}
		e.replace(a.lo+5, a.hi)
	default:
		return a.end, false
	}
	return a.end, true
}
