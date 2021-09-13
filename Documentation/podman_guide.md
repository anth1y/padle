# Running cultd under podman


The following guide will show you how to run cultd under podman.

## Building cult ACI

Just run the [build-aci][build-aci] script.

## Running cult ACI

You'll need a `/run/cult/units` directory in the host since this is where cult stores systemd units and it will be mounted as a volume inside the container.

Then you can run cult under podman:

```
# podman --insecure-options=image run --inherit-env \
  --volume etc-cult,kind=host,source=/etc/cult \
  --volume machine-id,kind=host,source=/etc/machine-id \
  --volume dbus-socket,kind=host,source=/run/dbus/system_bus_socket \
  --volume cult-units,kind=host,source=/run/cult/units \
  --mount volume=etc-cult,target=/etc/cult \
  --mount volume=machine-id,target=/etc/machine-id \
  --mount volume=dbus-socket,target=/run/dbus/system_bus_socket \
  --mount volume=cult-units,target=/run/cult/units \
  cultd-0.13.0.aci
```

You can configure it modifying the file `/etc/cult/cult.conf` in your host and with enviroment variables as described in [deployment-and-configuration.md][deployment-and-configuration].

## Example systemd unit file

```
[Unit]
Description=cult daemon (podman flavor)

Wants=etcd.service
After=etcd.service

Wants=cult.socket
After=cult.socket

[Service]
ExecStartPre=/usr/bin/mkdir -p /run/cult/units
ExecStart=/usr/bin/podman --insecure-options=image run --inherit-env --volume etc-cult,kind=host,source=/etc/cult --volume machine-id,kind=host,source=/etc/machine-id --volume dbus-socket,kind=host,source=/run/dbus/system_bus_socket --volume cult-units,kind=host,source=/run/cult/units --mount volume=etc-cult,target=/etc/cult --mount volume=machine-id,target=/etc/machine-id --mount volume=dbus-socket,target=/run/dbus/system_bus_socket --mount volume=cult-units,target=/run/cult/units /usr/images/cultd-0.13.0.aci
Restart=always
RestartSec=10s
```

[build-aci]: ../scripts/build-aci
[deployment-and-configuration]: deployment-and-configuration.md
