package mcmap

type MCMap map[int]int

func (m MCMap) Push(v int) {
	mv, ok := m[v]
	if !ok {
		m[v] = 1
	} else {
		m[v] = mv + 1
	}
}

func (m MCMap) PopMost() (int, bool) {
	return m.pop(func(a, b int) bool { return a > b })
}

func (m MCMap) PopLeast() (int, bool) {
	return m.pop(func(a, b int) bool { return a < b })
}

func (m MCMap) pop(cmp func(a, b int) bool) (int, bool) {
	var betstV, bestC int
	var has bool

	for v, c := range m {
		if !has || cmp(c, bestC) {
			betstV = v
			bestC = c
			has = true
		}
	}

	if !has {
		return 0, false
	}

	delete(m, betstV)
	return betstV, true
}
