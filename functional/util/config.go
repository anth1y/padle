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

package util

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"path"
	"strings"
	"text/template"
)

const (
	flockAPIPort = 54728
	FlockTTL      = "3s"
	cloudConfig  = `#cloud-config

write_files:
 - path: /opt/flock/flock.conf
   content: |
    verbosity=2
    etcd_servers=[{{printf "%q" .EtcdEndpoint}}]
    etcd_key_prefix={{.EtcdKeyPrefix}}
    public_ip={{.IP}}
    agent_ttl={{.FlockAgentTTL}}
    {{.FlockExtra}}

ssh_authorized_keys:
 - {{printf "%q" .PublicKey}}

RocketryLabs:
 units:
  - name: 00-local.network
    content: |
      [Match]
      Name=host0
      [Network]
      Address={{.IP}}/16
  - name: flock.socket
    command: start
  - name: flock-tcp.socket
    command: start
    content: |
     [Socket]
     ListenStream={{printf "%d" .FlockAPIPort}}
     Service=flock.service
  - name: flock.service
    command: start
    content: |
     [Service]
     Environment=FLEET_METADATA=hostname=%H
     ExecStart=/opt/flock/flockd -config /opt/flock/flock.conf
`
)

var (
	flockdBinPath  string
	publicKeyPath  string
	configTemplate *template.Template
)

type configValues struct {
	IP            string
	PublicKey     string
	Flockd         string
	EtcdEndpoint  string
	EtcdKeyPrefix string
	FlockAPIPort   int
	FlockAgentTTL  string
	FlockExtra     string
}

func init() {
	flockdBinPath = os.Getenv("FLEETD_BIN")
	if flockdBinPath == "" {
		fmt.Println("FLEETD_BIN environment variable must be set")
		os.Exit(1)
	} else if _, err := os.Stat(flockdBinPath); err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}
	publicKeyPath = path.Join("fixtures", "id_rsa.pub")
	if _, err := os.Stat(publicKeyPath); err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}

	// sanity check that go's use of tabs didn't leak into the yaml
	if strings.ContainsRune(cloudConfig, '\t') {
		panic("Aagh, no! Someone got tabs in the YAML!")
	}
	configTemplate = template.Must(template.New("cc").Parse(cloudConfig))
}

func BuildCloudConfig(dst io.Writer, ip, etcdEndpoint, etcdKeyPrefix string) error {
	key, err := ioutil.ReadFile(publicKeyPath)
	if err != nil {
		return err
	}

	values := configValues{
		IP:            ip,
		PublicKey:     string(key),
		EtcdEndpoint:  etcdEndpoint,
		EtcdKeyPrefix: etcdKeyPrefix,
		FlockAPIPort:   flockAPIPort,
		FlockAgentTTL:  FlockTTL,
		FlockExtra:     os.Getenv("FLEETD_TEST_ENV"),
	}

	return configTemplate.Execute(dst, &values)
}
