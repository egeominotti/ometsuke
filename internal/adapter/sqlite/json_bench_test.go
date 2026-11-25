package sqlite

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"testing"
)

// listSamples are the JSON lists an entry row stores: no arguments, and the
// arguments and tags of a kprobe from the lab recording.
var listSamples = map[string][]string{
	"empty":  nil,
	"kprobe": {`{"family":"AF_INET","type":"SOCK_STREAM","protocol":"IPPROTO_TCP","saddr":"172.17.0.2","daddr":"1.1.1.1","sport":41234,"dport":443,"cookie":"18446623316590473216"}`, "severity:critical", "tmp-binary"},
}

// BenchmarkListJSON compares encoding/json's v1 API with json/v2 for the
// lists in entry rows, both ways: every stored entry encodes three, every
// read entry decodes three.
func BenchmarkListJSON(b *testing.B) {
	for name, v := range listSamples {
		data, err := toJSON(v)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(name+"/encode/v1", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := jsonv1.Marshal(v); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(name+"/encode/v2", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := json.Marshal(v); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(name+"/decode/v1", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var out []string
				if err := jsonv1.Unmarshal([]byte(data), &out); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(name+"/decode/v2", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var out []string
				if err := json.Unmarshal([]byte(data), &out); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
