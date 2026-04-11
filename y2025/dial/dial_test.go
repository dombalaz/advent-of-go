package dial_test

import (
	"testing"

	"github.com/dombalaz/advent-of-go/y2025/dial"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	d := dial.New(0)
	require.Equal(t, 0, d.V())
	require.Equal(t, 0, d.StepZeroCounter())
	require.Equal(t, 0, d.StopZeroCounter())
}

func TestDial_Up_Simple(t *testing.T) {
	d := dial.New(0)
	d.Up(1)
	require.Equal(t, 1, d.V())
}

func TestDial_Up_Overflow_Low(t *testing.T) {
	d := dial.New(0)
	n := 99
	d.Up(n)
	d.Up(1)
	require.Equal(t, 0, d.V())
}

func TestDial_Up_Overflow_High(t *testing.T) {
	d := dial.New(0)
	n := 100
	d.Up(n)
	require.Equal(t, 0, d.V())
}

func TestDial_Down_Simple(t *testing.T) {
	d := dial.New(0)
	d.Up(1)
	d.Down(1)
	require.Equal(t, 0, d.V())
}

func TestDial_Down_Overflow_Low(t *testing.T) {
	d := dial.New(0)
	n := 1
	d.Down(n)
	expected := 99
	require.Equal(t, expected, d.V())
}

func TestDial_Down_Overflow_High(t *testing.T) {
	d := dial.New(0)
	n := 100
	d.Down(n)
	require.Equal(t, 0, d.V())
}

func TestDial_StopZeroCounter_Simple(t *testing.T) {
	d := dial.New(0)
	d.Up(1)
	d.Down(1)
	require.Equal(t, 1, d.StopZeroCounter())
}

func TestDial_StopZeroCounter_Miss(t *testing.T) {
	d := dial.New(0)
	d.Up(1)
	d.Down(2)
	require.Equal(t, 0, d.StopZeroCounter())
}

func TestDial_StepZeroCounter_Simple(t *testing.T) {
	d := dial.New(0)
	d.Up(1)
	d.Down(1)
	require.Equal(t, 1, d.StepZeroCounter())
}

func TestDial_StepZeroCounter_Miss(t *testing.T) {
	d := dial.New(0)
	d.Up(1)
	d.Down(2)
	require.Equal(t, 1, d.StepZeroCounter())
}

func TestDial_StepZeroCounter_SingleBig(t *testing.T) {
	d := dial.New(0)
	d.Up(1000)
	require.Equal(t, 10, d.StepZeroCounter())
}
