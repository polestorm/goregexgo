package exec

// stateTab to zbiór stanów z licznikami odwiedzonych na bieżącej pozycji napisu, z jedną liczbą przy każdym:
// tablica z adresowaniem otwartym, opróżniana przez zmianę numeru pozycji, bez zwalniania pamięci. Zastępuje
// mapę języka, która przy kluczu tej wielkości i opróżnianiu co znak zabierała większość czasu toru.
//
// Szukanie miejsca czyta tylko małe wpisy (numer pozycji i skrót klucza); klucz jest porównywany dopiero, gdy
// oba się zgadzają, więc prawie zawsze raz.
type stateTab struct {
	meta []stateMeta
	keys []stateKey
	vals []int32
	gen  uint32
	n    int
}

type stateMeta struct {
	gen  uint32
	hash uint32
}

func (t *stateTab) reset() {
	if t.n == 0 {
		return
	}
	t.n = 0
	t.gen++
	if t.gen == 0 { // przepełnienie numeru: wpisy sprzed 2³² pozycji nie mogą wyglądać na bieżące
		clear(t.meta)
		t.gen = 1
	}
}

// hashState liczy skrót klucza, w którym czynnych jest depth liczników (pozostałe są zerami).
func hashState(k *stateKey, depth int) uint32 {
	const mul = 0x9E3779B97F4A7C15
	h := (uint64(uint32(k.pc)) | uint64(k.empty)<<32) * mul
	for _, c := range k.cnt[:depth] {
		h = (h ^ uint64(uint32(c))) * mul
		h ^= h >> 29
	}
	return uint32(h >> 32)
}

// insert podaje numer wpisu stanu k i to, czy już był; gdy go nie było, dopisuje go z wartością zero. Numer
// jest ważny do następnego wywołania.
func (t *stateTab) insert(k *stateKey, depth int) (int, bool) {
	if 2*(t.n+1) > len(t.meta) {
		t.grow()
	}
	tag := hashState(k, depth)
	mask := uint32(len(t.meta) - 1)
	for i := tag & mask; ; i = (i + 1) & mask {
		m := &t.meta[i]
		if m.gen != t.gen {
			m.gen, m.hash = t.gen, tag
			t.keys[i], t.vals[i] = *k, 0
			t.n++
			return int(i), false
		}
		if m.hash == tag && t.keys[i] == *k {
			return int(i), true
		}
	}
}

func (t *stateTab) grow() {
	meta, keys, vals := t.meta, t.keys, t.vals
	size := max(64, 2*len(meta))
	t.meta, t.keys, t.vals = make([]stateMeta, size), make([]stateKey, size), make([]int32, size)
	if t.gen == 0 {
		t.gen = 1
	}
	mask := uint32(size - 1)
	for j := range meta {
		if meta[j].gen != t.gen {
			continue
		}
		i := meta[j].hash & mask
		for t.meta[i].gen == t.gen {
			i = (i + 1) & mask
		}
		t.meta[i], t.keys[i], t.vals[i] = meta[j], keys[j], vals[j]
	}
}
