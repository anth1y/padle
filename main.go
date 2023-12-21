// Copyright 2016 The flock Authors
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

// Package main is a simple wrapper of the real flock entrypoint package
// (located at github.com/RocketryLabs/flock/flockd) to ensure that flock is still
// "go getable"; e.g. `go get github.com/RocketryLabs/flock` works as expected and
// builds a binary in $GOBIN/flockd
//
// This package should NOT be extended or modified in any way; to modify the
// flockd binary, work in the `github.com/RocketryLabs/flock/flockd` package.
package main

import "github.com/RocketryLabs/flock/flockd"

func main() {
	flockd.Main()
}
