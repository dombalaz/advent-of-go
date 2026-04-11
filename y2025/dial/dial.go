package dial

const max = 100

type Dial struct {
	v               int
	stepZeroCounter int
	stopZeroCounter int
}

func New(start int) Dial {
	return Dial{v: start}
}

func (d *Dial) V() int {
	return d.v
}

func (d *Dial) StepZeroCounter() int {
	return d.stepZeroCounter
}

func (d *Dial) StopZeroCounter() int {
	return d.stopZeroCounter
}

func (d *Dial) op(n int, f func(int) int) {
	for range n {
		d.v = f(d.v) % max
		if d.v == 0 {
			d.stepZeroCounter++
		}
	}
	if d.v == 0 {
		d.stopZeroCounter++
	}
}

func (d *Dial) Up(n int) {
	f := func(c int) int {
		return c + 1
	}
	d.op(n, f)
}

func (d *Dial) Down(n int) {
	f := func(c int) int {
		if c == 0 {
			return max - 1
		}
		return c - 1
	}
	d.op(n, f)
}
