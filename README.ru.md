# raskur-core

[Русский](README.ru.md) [English](README.md)

[Xray-core](https://github.com/XTLS/Xray-core) v26.12.22, урезанный под слабые роутеры

| сборка | транспорт | размер (mipsle) |
|---|---|---|
| `tcp` | TCP | 3.4 MB |
| `xhttp` | TCP, XHTTP | 3.6 MB |
| `grpc` | TCP, gRPC | 3.8 MB |

Платформы: `mipsle` `mips` `armv5` `armv7` `arm64` `amd64`

## Установка

```bash
wget -O raskur-core https://github.com/JorikSmith/raskur-core/releases/latest/download/raskur-core-grpc-mipsle
chmod +x raskur-core
./raskur-core run -c config.json
```

## Что осталось

```
inbounds     vless, dokodemo-door
outbounds    vless, freedom, blackhole
security     reality
routing      domain:, full:, keyword:, regexp:, IP, CIDR
config       JSON, старый формат vnext работает
```

Лимит памяти: половина ОЗУ, меняется через `GOMEMLIMIT=40MiB`

## Сборка

Go 1.27, UPX

```bash
./build.sh                         # всё
./build.sh grpc                    # одна сборка
TARGETS="mipsle arm64" ./build.sh  # отдельные платформы
UPX=0 ./build.sh                   # без сжатия
```

Теги: `raskur`, плюс `raskur_grpc` или `raskur_xhttp`. Без тегов собирается обычный Xray-core
