// Package defense describes the socket response an operator can delegate.
package defense

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

var temporaryRoots = []string{"/tmp", "/var/tmp", "/dev/shm"}

func validPath(s string, maxBytes int) bool {
	return path.IsAbs(s) && path.Clean(s) == s && len(s) <= maxBytes && utf8.ValidString(s) &&
		!strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) })
}

// ValidScope allows a temporary directory and leaves room for the trailing
// slash required for a Tetragon binary-prefix selector.
func ValidScope(scope string) bool {
	return validPath(scope, 254) && slices.ContainsFunc(temporaryRoots, func(root string) bool { return scope == root || strings.HasPrefix(scope, root+"/") })
}

func InScope(scope, executable string) bool {
	return ValidScope(scope) && validPath(executable, 255) && strings.HasPrefix(executable, scope+"/")
}

func Observer(name, scope string) (string, error) {
	if !policy.ValidName(name) || !ValidScope(scope) {
		return "", errors.New("invalid name or delegated directory for TCP observation")
	}
	return fmt.Sprintf(observerYAML, name, scope+"/"), nil
}

// SocketPolicy fixes the hook, selector, errno and action. Only the exact
// executable path, managed name and requested mode vary.
func SocketPolicy(name, executable string, enforce bool) (string, error) {
	if !policy.ValidName(name) || !slices.ContainsFunc(temporaryRoots, func(root string) bool { return InScope(root, executable) }) {
		return "", errors.New("invalid name or temporary executable for socket protection")
	}
	mode := "monitor"
	if enforce {
		mode = "enforce"
	}
	return fmt.Sprintf(socketResponseYAML, name, mode, executable), nil
}

const observerYAML = `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: %s
spec:
  options:
    - name: policy-mode
      value: monitor
  kprobes:
    - call: tcp_connect
      syscall: false
      args:
        - {index: 0, type: sock}
      selectors:
        - matchBinaries:
            - operator: Prefix
              values: [%q]
          matchActions:
            - action: Post
`

const socketResponseYAML = `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: %s
spec:
  options:
    - name: policy-mode
      value: %s
    - name: disable-kprobe-multi
      value: "1"
  kprobes:
    - call: security_socket_connect
      syscall: false
      selectors:
        - matchBinaries:
            - operator: In
              values: [%q]
          matchActions:
            - action: Override
              argError: -1
`
