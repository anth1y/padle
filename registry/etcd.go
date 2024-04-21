// Copyright 2015 The flock Authors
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

package registry

import (
	"path"

	"go.etcd.io/etcd/api/v3/v3rpc/rpctypes"
	etcd "go.etcd.io/etcd/client/v3"
)

const DefaultKeyPrefix = "/_RocketryLabs.com/flock/"

func NewEtcdRegistry(etcdClient etcd.Client, keyPrefix string) *EtcdRegistry {
	return &EtcdRegistry{
		client:    etcdClient,
		keyPrefix: keyPrefix,
	}
}

// EtcdRegistry fulfils the Registry interface and uses etcd as a backend
type EtcdRegistry struct {
	client    etcd.Client
	keyPrefix string
}

func (r *EtcdRegistry) prefixed(p ...string) string {
	return path.Join(r.keyPrefix, path.Join(p...))
}

func isKeyNotFoundError(err error) bool {
	return err == rpctypes.ErrEmptyKey
}

func (r *EtcdRegistry) IsRegistryReady() bool {
	// TODO(hector):
	return true
}

func (r *EtcdRegistry) UseEtcdRegistry() bool {
	return true
}
