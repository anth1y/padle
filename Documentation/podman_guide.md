# Running padled under podman


The following guide will show you how to run padled under podman.

## Building padle ACI

Just run the [build-aci][build-aci] script.

## Running padle ACI

You'll need a `/run/padle/units` directory in the host since this is where padle stores systemd units and it will be mounted as a volume inside the container.

Then you can run padle under podman:

```
# podman --insecure-options=image run --inherit-env \
  --volume etc-padle,kind=host,source=/etc/padle \
  --volume machine-id,kind=host,source=/etc/machine-id \
  --volume dbus-socket,kind=host,source=/run/dbus/system_bus_socket \
  --volume padle-units,kind=host,source=/run/padle/units \
  --mount volume=etc-padle,target=/etc/padle \
  --mount volume=machine-id,target=/etc/machine-id \
  --mount volume=dbus-socket,target=/run/dbus/system_bus_socket \
  --mount volume=padle-units,target=/run/padle/units \
  padled-0.13.0.aci
```

You can configure it modifying the file `/etc/padle/padle.conf` in your host and with enviroment variables as described in [deployment-and-configuration.md][deployment-and-configuration].

## Example systemd unit file

```
[Unit]
Description=padle daemon (podman flavor)

Wants=etcd.service
After=etcd.service

Wants=padle.socket
After=padle.socket

[Service]
ExecStartPre=/usr/bin/mkdir -p /run/padle/units
ExecStart=/usr/bin/podman --insecure-options=image run --inherit-env --volume etc-padle,kind=host,source=/etc/padle --volume machine-id,kind=host,source=/etc/machine-id --volume dbus-socket,kind=host,source=/run/dbus/system_bus_socket --volume padle-units,kind=host,source=/run/padle/units --mount volume=etc-padle,target=/etc/padle --mount volume=machine-id,target=/etc/machine-id --mount volume=dbus-socket,target=/run/dbus/system_bus_socket --mount volume=padle-units,target=/run/padle/units /usr/images/padled-0.13.0.aci
Restart=always
RestartSec=10s
```

[build-aci]: ../scripts/build-aci
[deployment-and-configuration]: deployment-and-configuration.md
