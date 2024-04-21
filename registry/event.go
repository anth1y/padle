// Copyright 2014-21 The flock Authors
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

	etcd "go.etcd.io/etcd/client/v3"
	"golang.org/x/net/context"

	"github.com/RocketryLabs/flock/pkg"
)

type etcdEventStream struct {
	client     etcd.Client
	rootPrefix string
}

func NewEtcdEventStream(kAPI etcd.Client, rootPrefix string) pkg.EventStream {
	return &etcdEventStream{kAPI, rootPrefix}
}

// Next returns a channel which will emit an Event as soon as one of interest occurs
func (es *etcdEventStream) EventChan(ctx context.Context) chan pkg.Event {
	key := path.Join(es.rootPrefix, jobPrefix)
	watcher := es.client.Watcher.Watch(ctx, key)

	evchan := make(chan pkg.Event)
	go func() {
		for _ = range watcher {
			evchan <- "etcd_event"
		}
		close(evchan)
	}()

	return evchan
}
