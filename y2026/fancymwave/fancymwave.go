package fancymwave

type Operation func(int) int

const maxValue = 9999

func Append(n int) Operation {
	return func(v int) int {
		return boundMax(v*digitsTimes(n)+n, v)
	}
}

func Times(n int) Operation {
	return func(v int) int {
		return boundMax(v*n, v)
	}
}

func Divide(n int) Operation {
	return func(v int) int {
		return v / n
	}
}

func Replace(a, b int) Operation {
	return func(i int) int {
		if i == a {
			return b
		}

		r := 0
		times := 1
		for i > 0 {
			mod := i % 10
			if mod == a {
				mod = b
			}
			r += mod * times
			times *= 10
			i /= 10
		}

		return r
	}
}

func Oct(v int) int {
	n := 0
	times := 1
	for v > 0 {
		n += times * (v % 8)
		times *= 10
		v /= 8
	}
	return boundMax(n, v)
}

func Bksp(v int) int {
	return v / 10
}

func digitsTimes(v int) int {
	c := 1
	for v > 0 {
		v /= 10
		c *= 10
	}
	return c
}

func boundMax(r, v int) int {
	if r > maxValue {
		return v
	} else {
		return r
	}
}
