# Running flockd under podman


The following guide will show you how to run flockd under podman.

## Building flock ACI

Just run the [build-aci][build-aci] script.

## Running flock ACI

You'll need a `/run/flock/units` directory in the host since this is where flock stores systemd units and it will be mounted as a volume inside the container.

Then you can run flock under podman:

```
# podman --insecure-options=image run --inherit-env \
  --volume etc-flock,kind=host,source=/etc/flock \
  --volume machine-id,kind=host,source=/etc/machine-id \
  --volume dbus-socket,kind=host,source=/run/dbus/system_bus_socket \
  --volume flock-units,kind=host,source=/run/flock/units \
  --mount volume=etc-flock,target=/etc/flock \
  --mount volume=machine-id,target=/etc/machine-id \
  --mount volume=dbus-socket,target=/run/dbus/system_bus_socket \
  --mount volume=flock-units,target=/run/flock/units \
  flockd-0.13.0.aci
```

You can configure it modifying the file `/etc/flock/flock.conf` in your host and with enviroment variables as described in [deployment-and-configuration.md][deployment-and-configuration].

## Example systemd unit file

```
[Unit]
Description=flock daemon (podman flavor)

Wants=etcd.service
After=etcd.service

Wants=flock.socket
After=flock.socket

[Service]
ExecStartPre=/usr/bin/mkdir -p /run/flock/units
ExecStart=/usr/bin/podman --insecure-options=image run --inherit-env --volume etc-flock,kind=host,source=/etc/flock --volume machine-id,kind=host,source=/etc/machine-id --volume dbus-socket,kind=host,source=/run/dbus/system_bus_socket --volume flock-units,kind=host,source=/run/flock/units --mount volume=etc-flock,target=/etc/flock --mount volume=machine-id,target=/etc/machine-id --mount volume=dbus-socket,target=/run/dbus/system_bus_socket --mount volume=flock-units,target=/run/flock/units /usr/images/flockd-0.13.0.aci
Restart=always
RestartSec=10s
```

[build-aci]: ../scripts/build-aci
[deployment-and-configuration]: deployment-and-configuration.md
