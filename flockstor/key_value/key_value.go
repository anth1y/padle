package keyvalue

type KeyValue struct {
	theMap map[string]Storable
}

type Storable interface {
	Read() string
}

func (kv KeyValue) Write(key string, value Storable) error {
	kv.theMap[key] = value
	return nil
}

func (kv KeyValue) Get(key string) Storable {
	return kv.theMap[key]
}

func (kv KeyValue) Drop(key string) {
	delete(kv.theMap, key)
}

type UnitFile struct {
	s string
}

func (uf UnitFile) Read() string {
	return uf.s
}
