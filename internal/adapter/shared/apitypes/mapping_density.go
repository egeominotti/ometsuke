package apitypes

import (
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// FromContainers converts containers to their wire form; no containers is an
// empty list, never null.
func FromContainers(cs []ledger.Container) ContainerList {
	out := make([]Container, 0, len(cs))
	for _, c := range cs {
		out = append(out, Container{ID: string(c.ID), Name: c.Name, Image: c.Image})
	}
	return ContainerList{Containers: out}
}

// FromDensity converts a density to its wire form, with every time in UTC and
// the buckets never null.
func FromDensity(d ledger.Density) Density {
	buckets := make([]DensityBucket, 0, len(d.Buckets))
	for _, b := range d.Buckets {
		buckets = append(buckets, DensityBucket{
			Start: b.Start.UTC(), Low: b.Low, Medium: b.Medium, High: b.High, Critical: b.Critical,
		})
	}
	return Density{
		From:          d.Window.From.UTC(),
		Until:         d.Window.Until.UTC(),
		BucketSeconds: int(d.Window.Step / time.Second),
		Total:         int64(d.Total),
		Buckets:       buckets,
	}
}
