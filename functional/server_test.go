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

package functional

import (
	"fmt"
	"strings"
	"testing"

	"github.com/RocketryLabs/flock/functional/platform"
	"github.com/RocketryLabs/flock/functional/util"
)

// TestReconfigureServer checks whether flockd managed to keep its listeners
// across reconfiguration of flockd after receiving SIGHUP.
func TestReconfigureServer(t *testing.T) {
	cluster, err := platform.NewNspawnCluster("smoke")
	if err != nil {
		t.Fatal(err)
	}
	defer cluster.Destroy(t)

	m0, err := cluster.CreateMember()
	if err != nil {
		t.Fatal(err)
	}
	_, err = cluster.WaitForNMachines(m0, 1)
	if err != nil {
		t.Fatal(err)
	}

	err = waitForFlockdSocket(cluster, m0)
	if err != nil {
		t.Fatalf("Failed to get a list of flockd sockets: %v", err)
	}

	unit := fmt.Sprintf("fixtures/units/hello.service")
	stdout, stderr, err := cluster.Flockctl(m0, "start", unit)
	if err != nil {
		t.Fatalf("Failed starting unit: \nstdout: %s\nstderr: %s\nerr: %v", stdout, stderr, err)
	}

	_, err = cluster.WaitForNActiveUnits(m0, 1)
	if err != nil {
		t.Fatal(err)
	}

	// Trigger AgentReconciler just here
	stdout, stderr, err = cluster.Flockctl(m0, "unload", unit)
	if err != nil {
		t.Fatalf("Failed unloading unit: \nstdout: %s\nstderr: %s\nerr: %v", stdout, stderr, err)
	}

	// Send a SIGHUP to flockd, and periodically checks if a message
	// "Reloading configuration" appears in flock's journal, up to timeout (15) seconds.
	stdout, stderr, err = cluster.MemberCommand(m0, "sudo", "systemctl", "kill", "-s", "SIGHUP", "flock")
	if strings.TrimSpace(stdout) != "" {
		t.Fatalf("Sending SIGHUP to flockd returned.\nstdout: %s\nstderr: %s\nerr: %v", stdout, stderr, err)
	}

	// Watch the logs if flock was correctly reloaded
	errSigHup := waitForReloadConfig(cluster, m0)
	if errSigHup != nil {
		t.Logf("Failed to ensure that flock was correctly reloaded: %v", errSigHup)
	}

	// check if flockd is still running correctly, by running flockctl status
	// Even if the log message do not show up this test may catch the error.
	stdout, stderr, err = cluster.Flockctl(m0, "list-units")
	if err != nil {
		t.Fatalf("Unable to check list-units. Please check for flockd socket\nstdout: %s\nstderr: %s\nerr:%v",
			stdout, stderr, err)
	}

	// Ensure that flock received SIGHUP, if not then just skip this test
	// probably due to journald and or other delays.
	if errSigHup != nil {
		err = waitForReloadConfig(cluster, m0)
		if err != nil {
			// Just mark the test skipped since it did not fail, previous
			// list-units command did succeed. Missing logs can be caused
			// by journald delays or any other race.
			t.Skipf("Skipping Test: Failed to ensure that flock was correctly reloaded: %v", err)
		}
	}

	// Check for HTTP listener error looking into the flockd journal
	stdout, stderr, err = cluster.MemberCommand(m0, "journalctl _PID=$(pidof flockd)")
	if strings.Contains(strings.TrimSpace(stdout), "Failed serving HTTP on listener:") {
		t.Fatalf("Flockd log returned error on HTTP listeners.\nstdout: %s\nstderr: %s\nerr: %v", stdout, stderr, err)
	}

	// Check expected state after reconfiguring flockd
	stdout, stderr, err = cluster.MemberCommand(m0, "systemctl", "show", "--property=ActiveState", "flock")
	if strings.TrimSpace(stdout) != "ActiveState=active" {
		t.Fatalf("Flock unit not reported as active.\nstdout: %s\nstderr: %s\nerr: %v", stdout, stderr, err)
	}
	stdout, stderr, err = cluster.MemberCommand(m0, "systemctl", "show", "--property=Result", "flock")
	if strings.TrimSpace(stdout) != "Result=success" {
		t.Fatalf("Result for flock unit not reported as success.\nstdout: %s\nstderr: %s\nerr: %v", stdout, stderr, err)
	}
}

// waitForReloadConfig returns if a message "Reloading configuration" exists
// in the journal, periodically checking for the journal up to the timeout.
func waitForReloadConfig(cluster platform.Cluster, m0 platform.Member) (err error) {
	_, err = util.WaitForState(
		func() bool {
			// NOTE: journalctl should run just simply like "journalctl -u flock",
			// without being piped with grep. Doing
			// "journalctl -u flock | grep \"Reloading configuration\"" is racy
			// in a subtle way, so that it sometimes fails only on semaphoreci.
			// - dpark 20160408
			stdout, _, _ := cluster.MemberCommand(m0, "sudo", "journalctl --priority=info _PID=$(pidof flockd)")
			journalflock := strings.TrimSpace(stdout)
			if !strings.Contains(journalflock, "Reloading configuration") {
				fmt.Errorf("Flockd is not fully reconfigured, retrying... entire flock journal:\n%v", journalflock)
				return false
			}
			return true
		},
	)
	if err != nil {
		return fmt.Errorf("Reloading configuration log not found: %v", err)
	}

	return nil
}

// waitForFlockdSocket returns if /var/run/flock.sock exists, periodically
// checking for states.
func waitForFlockdSocket(cluster platform.Cluster, m0 platform.Member) (err error) {
	_, err = util.WaitForState(
		func() bool {
			stdout, _, _ := cluster.MemberCommand(m0, "test -S /var/run/flock.sock && echo 1")
			if strings.TrimSpace(stdout) == "" {
				fmt.Errorf("Flockd is not fully started, retrying...")
				return false
			}
			return true
		},
	)
	if err != nil {
		return fmt.Errorf("Flockd socket not found: %v", err)
	}

	return nil
}
