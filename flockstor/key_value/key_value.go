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
