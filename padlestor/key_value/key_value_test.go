// Copyright 2024 The Flock Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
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
