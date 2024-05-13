
Adding a new unit file

```mermaid
sequenceDiagram
    flockctl->>flockd: flockctl start hello.service
    flockd->>etcd: write /unit/<service id>=<unit metadata>
    flockd ->>etcd: write /job/hello.service/target-state=launched
    flockd ->>etcd: write /job/hello.service/object=<unit metadata>
    etcd -->>flockd: (Engine) read /job/hello.service/target-state
    etcd -->>flockd: (Engine) read /job/hello.service/target
    flockd ->>etcd: write /job/hello.service/target=<Machine ID>
    etcd -->>flockd: (Agent) read /job/hello.service/target
    etcd -->>flockd: (Agent) read /job/hello.service/job-state
    flockd ->>DBus: start hello.service
    flockd ->>etcd: (Heartbeat) write /job/hello.service/job-state=<Machine ID>
```

