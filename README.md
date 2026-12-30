# raskur-core

[Русский](README.ru.md) [English](README.md)

[Xray-core](https://github.com/XTLS/Xray-core) v26.12.22 cut down for weak routers

| build | transport | size (mipsle) |
|---|---|---|
| `tcp` | TCP | 3.4 MB |
| `xhttp` | TCP, XHTTP | 3.6 MB |
| `grpc` | TCP, gRPC | 3.8 MB |

Targets: `mipsle` `mips` `armv5` `armv7` `arm64` `amd64`

## Install

```bash
wget -O raskur-core https://github.com/JorikSmith/raskur-core/releases/latest/download/raskur-core-grpc-mipsle
chmod +x raskur-core
./raskur-core run -c config.json
```

## What is left

```
inbounds     vless, dokodemo-door
outbounds    vless, freedom, blackhole
security     reality
routing      domain:, full:, keyword:, regexp:, IP, CIDR
config       JSON, old vnext format works
```

Memory limit is half of RAM, change it with `GOMEMLIMIT=40MiB`

## Build

Go 1.27, UPX

```bash
./build.sh                         # everything
./build.sh grpc                    # one build
TARGETS="mipsle arm64" ./build.sh  # some targets
UPX=0 ./build.sh                   # don't pack
```

Build tags: `raskur`, plus `raskur_grpc` or `raskur_xhttp`. Without tags it is the usual Xray-core
