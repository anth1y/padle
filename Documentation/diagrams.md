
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

```mermaid
sequenceDiagram
    participant flockctl
    box rgb(248,248,258) Machine AAA
       participant API_AAA as API
       participant Engine_AAA as Engine 
       participant Agent_AAA as Agent
    end
    box rgb(248,248,258) Machine BBB
       participant API_BBB as API
       participant Engine_BBB as Engine 
       participant Agent_BBB as Agent
    end
    flockctl->>API_AAA: flockctl start hello.service
    API_AAA->>etcd: write /unit/<service id>=<unit metadata>
    API_AAA ->>etcd: write /job/hello.service/target-state=launched
    API_AAA ->>etcd: write /job/hello.service/object=<unit metadata>
    etcd -->>Engine_BBB: read /job/hello.service/target-state
    etcd -->>Engine_BBB: read /job/hello.service/target
    Engine_BBB ->>etcd: write /job/hello.service/target=BBB
    etcd -->>Agent_AAA: read /job/hello.service/target
    etcd -->>Agent_AAA: read /job/hello.service/job-state
    Agent_AAA ->>DBus: start hello.service
    Loop Heartbeat
        Agent_AAA ->>etcd: write /job/hello.service/job-state=<Machine ID> (ttl=<N>)
    end

```
