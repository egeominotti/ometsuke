package spend_test

import (
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestChangedCapRetainsOpenReservationsAndActualSpend(t *testing.T) {
	m := spend.NewMeter(porttest.NewStore(), 100, fixed(noon))
	settle := reserve(t, m, 80)
	m.SetCap(50)
	if _, err := m.Reserve(t.Context(), 1); !errors.Is(err, errs.ErrBudgetExhausted) {
		t.Fatalf("new reservation with outstanding hold = %v", err)
	}
	settle(60)
	m.SetCap(70)
	reserve(t, m, 10)
	if d := today(t, m); d.Cap != 70 || d.Spent != 60 {
		t.Fatalf("today = %+v", d)
	}
}
