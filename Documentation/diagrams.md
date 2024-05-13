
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
    box Purple Machine AAA
       participant API_AAA as API
       participant Engine_AAA as Engine 
       participant Agent_AAA as Agent
    end
    box Purple Machine BBB
       participant API_BBB as API
       participant Engine_BBB as Engine 
       participant Agent_BBB as Agent
    end
    flockctl->>API_BBB: flockctl start hello.service
    API_BBB->>etcd: write /unit/<service id>=<unit metadata>
    API_BBB ->>etcd: write /job/hello.service/target-state=launched
    API_BBB ->>etcd: write /job/hello.service/object=<unit metadata>
    etcd -->>Engine_AAA: read /job/hello.service/target-state
    etcd -->>Engine_AAA: read /job/hello.service/target
    Engine_AAA ->>etcd: write /job/hello.service/target=BBB
    etcd -->>Agent_BBB: read /job/hello.service/target
    etcd -->>Agent_BBB: read /job/hello.service/job-state
    Agent_BBB ->>DBus: start hello.service
    Agent_BBB ->>etcd: (Heartbeat) write /job/hello.service/job-state=<Machine ID>
```
