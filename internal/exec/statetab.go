package exec

// stateTab to zbiór stanów z licznikami odwiedzonych na bieżącej pozycji napisu, z jedną liczbą przy każdym:
// tablica z adresowaniem otwartym, opróżniana przez zmianę numeru pozycji, bez zwalniania pamięci. Zastępuje
// mapę języka, która przy kluczu tej wielkości i opróżnianiu co znak zabierała większość czasu toru.
type stateTab struct {
	slots []stateSlot
	gen   uint32
	n     int
}

type stateSlot struct {
	key stateKey
	gen uint32
	val int32
}

func (t *stateTab) reset() {
	if t.n == 0 {
		return
	}
	t.n = 0
	t.gen++
	if t.gen == 0 { // przepełnienie numeru: wpisy sprzed 2³² pozycji nie mogą wyglądać na bieżące
		clear(t.slots)
		t.gen = 1
	}
}

func hashState(k *stateKey) uint64 {
	const mul = 0x9E3779B97F4A7C15
	h := (uint64(uint32(k.pc)) | uint64(k.empty)<<32) * mul
	for _, c := range k.cnt {
		h = (h ^ uint64(uint32(c))) * mul
		h ^= h >> 32
	}
	return h
}

// insert podaje wpis stanu k i to, czy już był; gdy go nie było, dopisuje go z wartością zero. Wskaźnik jest
// ważny do następnego wywołania.
func (t *stateTab) insert(k *stateKey) (*stateSlot, bool) {
	if 2*(t.n+1) > len(t.slots) {
		t.grow()
	}
	mask := uint64(len(t.slots) - 1)
	for i := hashState(k) & mask; ; i = (i + 1) & mask {
		s := &t.slots[i]
		if s.gen != t.gen {
			s.key, s.gen, s.val = *k, t.gen, 0
			t.n++
			return s, false
		}
		if s.key == *k {
			return s, true
		}
	}
}

func (t *stateTab) grow() {
	old := t.slots
	t.slots = make([]stateSlot, max(64, 2*len(old)))
	if t.gen == 0 {
		t.gen = 1
	}
	mask := uint64(len(t.slots) - 1)
	for j := range old {
		if old[j].gen != t.gen {
			continue
		}
		i := hashState(&old[j].key) & mask
		for t.slots[i].gen == t.gen {
			i = (i + 1) & mask
		}
		t.slots[i] = old[j]
	}
}
