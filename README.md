## padle - a distributed init system
PLEASE NOTE That this is a fork of CoreOS/Fleet. We are in progress of updating padle with systemd's newer features. 

padle ties together [systemd][coreos-systemd] and [etcd][etcd] into a simple distributed init system. Think of it as an extension of systemd that operates at the cluster level instead of the machine level.

**This project is quite low-level, and is designed as a foundation for higher order orchestration.** padle is a cluster-wide elaboration on systemd units, and is not a container manager or orchestration system. padle supports basic scheduling of systemd units across nodes in a cluster. Those looking for more complex scheduling requirements or a first-class container orchestration system should check out [Kubernetes][kubernetes]. The [padle and kubernetes comparison table][padle-vs-k8s] has more information about the two systems.


## Using padle

Launching a unit with padle is as simple as running `padlectl start`:

```sh
$ padlectl start examples/hello.service
Unit hello.service launched on 113f16a7.../172.17.8.103
```

The `padlectl start` command waits for the unit to get scheduled and actually start somewhere in the cluster.
`padlectl list-unit-files` tells you the desired state of your units and where they are currently scheduled:

```sh
$ padlectl list-unit-files
UNIT            HASH     DSTATE    STATE     TMACHINE
hello.service   e55c0ae  launched  launched  113f16a7.../172.17.8.103
```

`padlectl list-units` exposes the systemd state for each unit in your padle cluster:

```sh
$ padlectl list-units
UNIT            MACHINE                    ACTIVE   SUB
hello.service   113f16a7.../172.17.8.103   active   running
```

## Supported Deployment Patterns

padle is not intended to be an all-purpose orchestration system, and as such supports only a few simple deployment patterns:

* Deploy a single unit anywhere on the cluster
* Deploy a unit globally everywhere in the cluster
* Automatic rescheduling of units on machine failure
* Ensure that units are deployed together on the same machine
* Forbid specific units from colocation on the same machine (anti-affinity)
* Deploy units to machines only with specific metadata

These patterns are all defined using [custom systemd unit options][unit-files].

## Getting Started

Before you can deploy units, padle must be [deployed and configured][deploy-and-configure] on each host in your cluster. 

After you have machines configured (check `padlectl list-machines`), get to work with the [client][using-the-client.md].

### Building

padle must be built with Go 1.10+ on a Linux machine. Simply run `.scripts/build` and then copy the binaries out of `bin/` directory onto each of your machines. The tests can similarly be run by simply invoking `./test`.


If you're on a machine without Go 1.10+ but you have Docker installed, run `./build-docker` to compile the binaries instead.

## Project Details

### API

The padle API uses JSON over HTTP to manage units in a padle cluster.
See the [API documentation][api-doc] for more information.

### Release Notes

See the [releases tab][releases] for more information on each release.

### License

padle is released under the Apache 2.0 license. See the [LICENSE][license] file for details.

Specific components of padle use code derivative from software distributed under other licenses; in those cases the appropriate licenses are stipulated alongside the code.

[api-doc]: Documentation/api-v1.md
[contributing]: CONTRIBUTING.md
[coreos-systemd]: https://github.com/coreos/docs/blob/master/os/getting-started-with-systemd.md
[deploy-and-configure]: Documentation/deployment-and-configuration.md
[etcd]: https://github.com/etcd-io/etcd
[padle-scaling]: Documentation/padle-scaling.md
[padle-vs-k8s]: Documentation/padle-k8s-compared.md
[kubernetes]: http://kubernetes.io
[license]: LICENSE
[maintainers]: MAINTAINERS
[unit-files]: Documentation/unit-files-and-scheduling.md#padle-specific-options
[using-the-client.md]: Documentation/using-the-client.md



