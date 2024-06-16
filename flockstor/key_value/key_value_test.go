package keyvalue

import "testing"

func TestWriteGet(t *testing.T) {
	uf := UnitFile{s: "hello"}
	kv := KeyValue{theMap: make(map[string]Storable)}

	key := "unitfile1"
	ret := kv.Get(key)
	if ret != nil {
		t.Errorf("key should not exist yet. value: %s", ret)
	}

	kv.Write(key, uf)
	ret = kv.Get(key)

	if ret != uf {
		t.Errorf("ret and uf should be equal. ret: %s, uf: %s", ret, uf)
	}
}

func TestDelete(t *testing.T) {
	uf := UnitFile{s: "hello"}
	key := "unitfile1"
	m := make(map[string]Storable)
	m[key] = uf
	kv := KeyValue{theMap: m}

	ret := kv.Get(key)
	if ret != uf {
		t.Errorf("ret and uf should be equal. ret: %s, uf: %s", ret, uf)
	}

	kv.Drop(key)

	ret = kv.Get(key)
	if ret != nil {
		t.Errorf("key should be deleted. value: %s", ret)
	}

}
