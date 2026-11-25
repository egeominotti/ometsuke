package tetragonmap

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/protobuf/encoding/protojson"
)

// argTexts renders every argument of a policy-driven event as text.
func argTexts(args []*tetragon.KprobeArgument) []string {
	if len(args) == 0 {
		return nil
	}
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = argText(a)
	}
	return out
}

// argText renders one argument. Known scalar and path arguments become plain
// text; anything else becomes its compact protobuf JSON.
func argText(a *tetragon.KprobeArgument) string {
	switch v := a.GetArg().(type) {
	case *tetragon.KprobeArgument_StringArg:
		return v.StringArg
	case *tetragon.KprobeArgument_IntArg:
		return strconv.FormatInt(int64(v.IntArg), 10)
	case *tetragon.KprobeArgument_UintArg:
		return strconv.FormatUint(uint64(v.UintArg), 10)
	case *tetragon.KprobeArgument_LongArg:
		return strconv.FormatInt(v.LongArg, 10)
	case *tetragon.KprobeArgument_SizeArg:
		return strconv.FormatUint(v.SizeArg, 10)
	case *tetragon.KprobeArgument_FileArg:
		return v.FileArg.GetPath()
	case *tetragon.KprobeArgument_PathArg:
		return v.PathArg.GetPath()
	case *tetragon.KprobeArgument_SockArg:
		return sockText(v.SockArg)
	}
	return compactJSON(a)
}

// sockText renders a socket as "<protocol> <saddr>:<sport> -> <daddr>:<dport>".
func sockText(s *tetragon.KprobeSock) string {
	proto := strings.ToLower(strings.TrimPrefix(s.GetProtocol(), "IPPROTO_"))
	return proto + " " + s.GetSaddr() + ":" + strconv.FormatUint(uint64(s.GetSport()), 10) +
		" -> " + s.GetDaddr() + ":" + strconv.FormatUint(uint64(s.GetDport()), 10)
}

// compactJSON renders a without whitespace. protojson deliberately varies its
// spacing between builds, so the output is compacted to keep the text stable.
func compactJSON(a *tetragon.KprobeArgument) string {
	b, err := protojson.Marshal(a)
	if err != nil {
		return ""
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, b); err != nil {
		return string(b)
	}
	return buf.String()
}
