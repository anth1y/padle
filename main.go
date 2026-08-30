// Copyright 2016 The padle Authors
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

// Package main is a simple wrapper of the real padle entrypoint package
// (located at github.com/RocketryLabs/padle/paddle) to ensure that padle is still
// "go getable"; e.g. `go get github.com/RocketryLabs/padle` works as expected and
// builds a binary in $GOBIN/padled
//
// This package should NOT be extended or modified in any way; to modify the
// paddled binary, work in the `github.com/RocketryLabs/padle/padle` package.
package main

import padle "github.com/RocketryLabs/padle/padle"

func main() {
	padle.Main()
}
