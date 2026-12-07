# Docker রোডম্যাপ

Bhule jaoa Docker abar hate anar recap. Protita lesson 15-25 minute. Browser e dekhte `roadmap.html` kholo, lesson er alada page `documentation/index.html` e.

Ekta i niyom: tara nei. Klanto din e shudhu `documentation/level-0/cheat-sheet.html` dekho. Druto recap chaile shudhu Level 1-2 (Lesson 1-12) koro.

## Level 0: Prostuti

### Niyom

1. Din e ekta lesson, 15-25 minute. Klanto din e shudhu cheat sheet e chokh bulao, shetao gona hobe. Niyom ekta i: porpor 2 din bad na.
2. Age command chalao, tarpor keno poro. Dockerfile ar `compose.yaml` nije type koro, copy na.
3. Protita lesson er nijer folder rakho `docker/` er bhitore: `docker/01-container`, `docker/02-dockerfile`.
4. Protita lesson e 3 ta kaj: banao, bhango, thik koro.
5. Pass er kaj ta na dekhe parle tobei tick dao.
6. Atke gele age nije 10 minute: `docker ps -a`, `docker logs`, `docker inspect`. Tarpor o na hole porer lesson dhoro, pore fire esho.
7. Windows PowerShell e `curl` er jaygay `curl.exe` lekho. Port byasto bolle onno port dao, jemon 8081. Git Bash `/sys`, `/proc` er moto path bodle dey, tai shei command gulo PowerShell e chalao.

### Age ja jana lagbe

- [ ] Terminal: PowerShell ba bash e command chalano, folder bodlano (`cd`, `ls`)
- [ ] Linux: file, folder, process, `cat`, `ps`, `curl` ([shekho](https://ubuntu.com/tutorials/command-line-for-beginners))
- [ ] Network: IP, port, localhost, HTTP ([shekho](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Overview))
- [ ] YAML: list, map, indentation (Lesson 7 er jonno) ([shekho](https://learnxinyminutes.com/yaml/))

### Setup

- [ ] Docker Desktop (Windows, Mac) ba Docker Engine (Linux) install ([shekho](https://docs.docker.com/get-started/get-docker/))
- [ ] `docker version` e Client ar Server duitai dekhay
- [ ] `docker run --rm hello-world` chole
- [ ] `docker compose version` chole
- [ ] Windows e Docker Desktop er WSL 2 backend chalu ([shekho](https://docs.docker.com/desktop/features/wsl/))

### Age kichu shikhecho?

Docs na dekhe 5 tai parle Lesson 7 theke shuru koro.

- [ ] Docs na dekhe ekta Dockerfile likhte paro
- [ ] Image ar container er farak bolte paro
- [ ] `-p 8080:80` er kon shongkha kar bolte paro
- [ ] Container muche o data rakhte paro
- [ ] Duita container ke naam diye kotha bolate paro

### Porishkar rakho

Ki cholche ar ki pore ache:

```
docker ps -a
docker images
docker volume ls
```

Kototuku disk khacche:

```
docker system df
```

Lesson sheshe shei lesson er container mucho:

```
docker rm -f web app db
```

Bondho container, obyobohrito network, namhin (dangling) image ar build cache muche. Volume thake.:

```
docker system prune
```

Shabdhan: kono container byabohar korche na emon namhin volume muche. Naam deoa volume o muchte `-a` lage, tokhon data chole jay.:

```
docker volume prune
```

### Cheat sheet

Sob dorkari command, Dockerfile er instruction ar exit code er mane ek page e: `documentation/level-0/cheat-sheet.html`.

## Level 1: Core recap (Shoptaho 1)

### [ ] Lesson 1: Image + Container

Folder: `01-container`

- **Keno:** Image holo recipe, container holo shei recipe theke chola process. Ei farak porishkar thakle Docker er bakita shohoj.
- **Topic:** image, container, registry, `docker run` er `-d`, `--name`, `--rm`, `-it`, container er jibon: created, running, exited
- **Lab:** Browser e `http://localhost:8080` kholo. `docker exec web sh -c "echo hello > /usr/share/nginx/html/index.html"` diye page bodlao, refresh koro. Ebar `stop` ar `start` koro: bodol ta ache. Tarpor `docker rm -f web` kore abar `run` koro: bodol ta nei.
- **Bhango:** `docker run nginx:bhul` dao, error poro (exit code 125). Cholonto container e `-f` chara `docker rm web` dao, ki bole dekho.
- **Note:** Port 8080 age theke byasto thakle `port is already allocated` ashbe. Tokhon onno port dao, jemon `-p 8081:80`.
- **Pass:** Image ar container er farak bolte paro, ar container `stop` korle bodol thake kintu `rm` korle keno haray, bojhate paro
- **Docs:** [Container ki](https://docs.docker.com/get-started/docker-concepts/the-basics/what-is-a-container/), [docker run](https://docs.docker.com/reference/cli/docker/container/run/)
- **Notes:** [Docker er bhitorer ongsho](notes/01-docker-architecture.html#parts), [Container er jibon](notes/01-docker-architecture.html#lifecycle)

```
docker pull nginx:1.29-alpine
docker images
docker run -d --name web -p 8080:80 nginx:1.29-alpine
docker ps
docker logs web
docker exec -it web sh
# bhitor theke ber hote: exit
docker stop web
docker ps -a
docker start web
docker rm -f web
docker run --rm -it alpine:3.24 sh
```

### [ ] Lesson 2: Dockerfile + build

Folder: `02-dockerfile`

- **Keno:** Nijer app ke image banate Dockerfile lage. Protita line ekta dhap, ar line er krom thik thakle ditiyo bar build koyek second e shesh hoy.
- **Topic:** FROM, WORKDIR, COPY, RUN, ENV, EXPOSE, CMD bonam ENTRYPOINT, build context, layer cache, `.dockerignore`, `docker history`
- **Lab:** Charta file ekta folder e rakho. Ditiyo build er output e pip er dhape `CACHED` khojo. Tarpor `docker run --rm counter:v1 python -c "print(1+1)"` chalao: sheshe command dile CMD bodle jay.
- **Bhango:** Dockerfile e `COPY . .` line ta `pip install` er age niye jao. app.py bodle abar build koro: ebar protibar pip notun kore cholbe. Thik krome firiye ano.
- **Note:** CMD holo default command, `docker run` er sheshe onno command dile bodle jay. ENTRYPOINT shohoje bodlay na: tokhon sheshe deoa jinish ENTRYPOINT er argument hoye jay.
- **Pass:** Kon line bodlale kon dhap abar chole bolte paro, ar CMD bonam ENTRYPOINT bojhate paro
- **Docs:** [Dockerfile reference](https://docs.docker.com/reference/dockerfile/), [Build cache](https://docs.docker.com/build/cache/)
- **Notes:** [Dockerfile theke layer](notes/02-docker-image.html#dockerfile), [Layer cache](notes/02-docker-image.html#cache)

File `app.py`:

```
import os

from flask import Flask
from redis import Redis
from redis.backoff import NoBackoff
from redis.retry import Retry

app = Flask(__name__)
NAME = os.getenv("APP_NAME", "counter")
REDIS_HOST = os.getenv("REDIS_HOST")
hits = 0

# Without REDIS_HOST the count lives in memory. With it, the count lives in Redis.
if REDIS_HOST:
    db = Redis(host=REDIS_HOST, socket_connect_timeout=2, retry=Retry(NoBackoff(), 0))

@app.get("/")
def home():
    global hits
    if REDIS_HOST:
        n = db.incr("hits")
    else:
        hits += 1
        n = hits
    return f"{NAME}: {n} hits\n"

@app.get("/health")
def health():
    return "ok\n"

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8000)
```

File `requirements.txt`:

```
flask==3.1.*
redis==8.*
```

File `Dockerfile`:

```
FROM python:3.13-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
ENV APP_NAME=counter
EXPOSE 8000
CMD ["python", "app.py"]
```

File `.dockerignore`:

```
.git
__pycache__
*.pyc
.env
```

```
docker build -t counter:v1 .
docker images counter
docker history counter:v1
docker run -d --name app -p 8000:8000 counter:v1
curl http://localhost:8000
docker rm -f app
# app.py te ekta shobdo bodlao, tarpor:
docker build -t counter:v2 .
```

### [ ] Lesson 3: Port + Network

Folder: `03-network`

- **Keno:** Protita container er nijer network ache. Baire theke dhukte `-p` lage, ar container ra ek onno ke naam diye khuje pay shudhu nijer banano network e.
- **Topic:** `-p host:container`, EXPOSE (shudhu lekha, port khole na), default bridge, nijer banano bridge network, naam diye DNS, `docker network`
- **Lab:** `counter:v1` chalao `appnet` e, naam `app`, `-p 8000:8000` diye. Browser e `localhost:8000` kholo, ar onno container theke dako: `docker run --rm --network appnet alpine:3.24 wget -qO- http://app:8000`.
- **Bhango:** Nijer network chara chalao: `docker run -d --name web2 nginx:1.29-alpine`, tarpor `docker run --rm alpine:3.24 wget -qO- -T 3 http://web2`: `bad address` ashbe. Abar `-p 8081:8080` diye nginx chalao (nginx shone 80 te), tarpor `curl http://localhost:8081`: `Empty reply` ashbe.
- **Pass:** `-p 8080:80` er kon shongkha kar bolte paro, ar naam diye dakte keno nijer network lage, bojhate paro
- **Docs:** [Networking](https://docs.docker.com/engine/network/), [Port publishing](https://docs.docker.com/engine/network/port-publishing/)
- **Notes:** [-p kivabe kaj kore](notes/03-docker-network.html#publish), [Naam diye khoja: DNS](notes/03-docker-network.html#dns)

```
docker network ls
docker network create appnet
docker run -d --name web --network appnet nginx:1.29-alpine
docker run --rm --network appnet alpine:3.24 wget -qO- http://web
docker network inspect appnet
docker run -d --name pub -p 8080:80 nginx:1.29-alpine
docker port pub
```

### [ ] Lesson 4: Volume + bind mount

Folder: `04-volume`

- **Keno:** Container muchle tar bhitore lekha sob haray. Database er data bachate volume, ar nijer folder container ke dekhate bind mount.
- **Topic:** named volume, bind mount, tmpfs, `-v` bonam `--mount`, read-only mount (`:ro`)
- **Lab:** Redis er data volume e rakho: `docker run -d --name db -v redisdata:/data redis:8-alpine`, tarpor `docker exec db redis-cli set name docker`. `docker stop db` ar `docker rm db` kore eki volume diye abar chalao, `docker exec db redis-cli get name` dao: data ache. Bind mount er `site/index.html` bodle browser refresh koro.
- **Bhango:** Volume chara Redis chaliye eki kaj koro: data nei. Tarpor `-v ${PWD}/nai:/usr/share/nginx/html` diye nginx chalao: na-thaka folder Docker khali baniye dey, ar nginx `403 Forbidden` dey.
- **Note:** `docker rm -f` container ke shathe shathe mere fele, Redis tokhon data save korar shomoy pay na. Tai data r container age `docker stop` koro, othoba Redis ke `redis-server --appendonly yes` diye chalao. `${PWD}` PowerShell ar bash duitatei chole.
- **Pass:** Volume ar bind mount kokhon konta bolte paro, ar container muche o data rakhte paro
- **Docs:** [Volumes](https://docs.docker.com/engine/storage/volumes/), [Bind mounts](https://docs.docker.com/engine/storage/bind-mounts/)
- **Notes:** [Volume, bind mount, tmpfs](notes/04-docker-isolation-storage.html#volumes)

```
docker volume create mydata
docker run --rm -v mydata:/data alpine:3.24 sh -c "echo hello > /data/note.txt"
docker run --rm -v mydata:/data alpine:3.24 cat /data/note.txt
docker volume ls
docker volume inspect mydata
# age site name e folder baniye tate index.html rakho
docker run -d --name site -p 8080:80 -v ${PWD}/site:/usr/share/nginx/html:ro nginx:1.29-alpine
```

### [ ] Lesson 5: Env + config

Folder: `05-env`

- **Keno:** Eki image dev, test ar production e chole, farak shudhu config e. Tai config image er bhitore na rekhe baire theke env var diye dao.
- **Topic:** `-e`, `--env-file`, Dockerfile er ENV ar ARG, `--build-arg`, `docker inspect` e env dekha, secret keno image e na
- **Lab:** `app.env` e `APP_NAME` bodlao, tarpor container muche abar chalao: env bodlate notun container lage, `restart` e puronota i thake.
- **Bhango:** Alada folder e tin line er Dockerfile lekho: `FROM alpine:3.24`, `ARG TOKEN`, `RUN echo $TOKEN > /tmp/t`. `docker build --build-arg TOKEN=gopon123 -t leak .` dao, build er warning poro, tarpor `docker history --no-trunc leak`: secret shobar shamne.
- **Note:** Build er shomoy shotti secret lagle `RUN --mount=type=secret` byabohar koro. `.env` file `.dockerignore` e rakho, jate image e na dhoke.
- **Pass:** ARG ar ENV er farak bolte paro, ar password keno ARG, ENV ba image e rakhbe na, bojhate paro
- **Docs:** [Build variables](https://docs.docker.com/build/building/variables/), [Build secrets](https://docs.docker.com/build/building/secrets/)
- **Notes:** [ARG, ENV ar secret](notes/02-docker-image.html#dockerfile)

File `app.env`:

```
APP_NAME=shop
```

File `Dockerfile er shuru (FROM er line er jaygay)`:

```
ARG PY=3.13
FROM python:${PY}-slim
```

```
docker run -d --name app -p 8000:8000 -e APP_NAME=shop counter:v1
curl http://localhost:8000
docker exec app env
docker inspect app --format '{{.Config.Env}}'
docker rm -f app
docker run -d --name app -p 8000:8000 --env-file app.env counter:v1
docker build --build-arg PY=3.12 -t counter:py312 .
docker run --rm counter:py312 python --version
```

### [ ] Lesson 6: Project 1: Nijer app

Folder: `06-project-1`

- **Keno:** Level 1 er sob kichu nijer app e. Ei image ta i pore Kubernetes e jabe.
- **Lab:** Nijer ekta app nao (na thakle counter), ar nicher sob kichu koro. Sob file app er repo te rakho.
  - [ ] Dockerfile lekha, `docker build` chole
  - [ ] `.dockerignore` e `.git`, `node_modules` ba `__pycache__`, ar `.env`
  - [ ] Config env var diye, image e kono password nei
  - [ ] Data thakle volume e
  - [ ] README te build ar run er command
- **Bhango:** `.dockerignore` shoriye build koro. Output er `transferring context` line e koto boro dekho, tarpor ferao.
- **Pass:** Onno keu shudhu README dekhe tomar app chalate pare
- **Docs:** [Best practices](https://docs.docker.com/build/building/best-practices/)

## Level 2: Ashol app (Shoptaho 2)

### [ ] Lesson 7: Docker Compose

Folder: `07-compose`

- **Keno:** Onekgulo `docker run` mone rakha kothin. Compose ek file e sob container, network ar volume likhe rakhe, ar ek command e chalay.
- **Topic:** `compose.yaml`, services, build, image, ports, environment, volumes, `depends_on` + `condition: service_healthy`, healthcheck, default network
- **Lab:** Koyekbar `curl` koro, tarpor `down` ar `up`: gona ager jayga theke chole. `down -v` er por abar 1 theke shuru.
- **Bhango:** Redis er healthcheck e bhul port dao: `["CMD", "redis-cli", "-p", "6380", "ping"]`. `up -d` dile `dependency failed to start` ashbe, `docker compose ps -a` e redis `unhealthy`, web `Created`. Thik koro.
- **Note:** Compose nije ekta network banay (`folder er naam_default`), tai service er naam diyei daka jay. app.py tai `REDIS_HOST=redis` peye Redis khuje pay. `compose.yaml` er pasher `.env` file Compose nijei pore: `${APP_NAME}` likhle man shekhan theke boshe (`docker compose config` diye dekho). Migration er moto ek-bar er kaj chalate `docker compose run --rm web ...`.
- **Pass:** `down` ar `down -v` er farak bolte paro, ar healthcheck chara `depends_on` keno jotheshto na, bojhate paro
- **Docs:** [Compose file reference](https://docs.docker.com/reference/compose-file/), [Startup order](https://docs.docker.com/compose/how-tos/startup-order/), [`.env` ar `${VAR}`](https://docs.docker.com/compose/how-tos/environment-variables/variable-interpolation/)
- **Notes:** [Compose er network](notes/03-docker-network.html#compose-net)

File `compose.yaml`:

```
services:
  web:
    build: .
    ports:
      - "8000:8000"
    environment:
      APP_NAME: counter
      REDIS_HOST: redis
    depends_on:
      redis:
        condition: service_healthy
  redis:
    image: redis:8-alpine
    volumes:
      - redisdata:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 5

volumes:
  redisdata:
```

```
docker compose up -d --build
docker compose ps
curl http://localhost:8000
docker compose logs web
docker compose exec redis redis-cli get hits
docker compose down
docker compose up -d
docker compose down -v
```

### [ ] Lesson 8: Registry + tag

Folder: `08-registry`

- **Keno:** Image onno machine e (server, CI, Kubernetes) nite registry lage. Tag thik na rakhle kon version cholche bojha jay na.
- **Topic:** image er puro naam (`registry/user/repo:tag`), Docker Hub, `ghcr.io`, `docker login`, tag, push, pull, digest, `latest` er bipod
- **Lab:** Ebar ashol registry te: `docker login` (Docker Hub), tarpor `docker tag counter:v1 YOURNAME/counter:1.0.0` ar `docker push YOURNAME/counter:1.0.0`. YOURNAME er jaygay nijer username. ghcr.io te hole `docker login ghcr.io`, password er jaygay GitHub token.
- **Bhango:** app.py bodle abar build koro, eki tag `1.0.0` diye abar push koro. `docker images --digests` dekho: naam eki, digest alada. Ejonnoi `latest` ba eki tag abar byabohar kora bipod: kon jinish cholche bojha jay na.
- **Pass:** Tag ar digest er farak bolte paro, ar production e `latest` keno na, bojhate paro
- **Docs:** [docker push](https://docs.docker.com/reference/cli/docker/image/push/), [GitHub Container registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)
- **Notes:** [Naam, tag ar digest](notes/02-docker-image.html#registry)

```
docker run -d --name registry -p 5000:5000 registry:3
docker tag counter:v1 localhost:5000/counter:1.0.0
docker push localhost:5000/counter:1.0.0
docker images --digests localhost:5000/counter
docker rmi localhost:5000/counter:1.0.0
docker pull localhost:5000/counter:1.0.0
curl http://localhost:5000/v2/_catalog
```

### [ ] Lesson 9: Choto + nirapod image

Folder: `09-small-image`

- **Keno:** Boro image mane dhir pull, ar bhitore beshi jinish ja kaje lage na. Multi-stage build shudhu chalanor jinish tuku rakhe, ar non-root user thakle container bhangleo khoti kom.
- **Topic:** multi-stage build, `--target`, `slim`, `alpine`, `distroless`, `USER`, image er size tulona
- **Lab:** counter er Dockerfile e `COPY . .` er pore dui line jog koro: `RUN useradd --create-home app` ar `USER app`. `counter:v3` name e build koro: `docker run --rm counter:v3 whoami` dile `app` ashbe.
- **Bhango:** `docker exec hello sh` dao: distroless e shell i nei (exit code 127). Eta nirapod, kintu tahole debug kivabe? Lesson 11 e.
- **Pass:** Multi-stage build keno choto hoy bolte paro, ar container root hishebe chalano keno kharap, bojhate paro
- **Docs:** [Multi-stage builds](https://docs.docker.com/build/building/multi-stage/), [Distroless](https://github.com/GoogleContainerTools/distroless)
- **Notes:** [Multi-stage](notes/02-docker-image.html#multistage), [Root ar non-root](notes/04-docker-isolation-storage.html#security)

File `main.go`:

```
package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello from a tiny image")
	})
	http.ListenAndServe(":8080", nil)
}
```

File `Dockerfile`:

```
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY main.go .
RUN CGO_ENABLED=0 go build -o /hello main.go

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /hello /hello
EXPOSE 8080
ENTRYPOINT ["/hello"]
```

```
docker build -t hello:fat --target build .
docker build -t hello:slim .
docker images hello
docker run -d --name hello -p 8080:8080 hello:slim
curl http://localhost:8080
docker run --rm counter:v1 whoami
```

### [ ] Lesson 10: Healthcheck + limit + restart

Folder: `10-limits`

- **Keno:** Chalu container manei thik container na. Healthcheck bole app shotti shara dicche kina, limit ekta container ke puro machine khete dey na, ar restart policy pore gele abar tole.
- **Topic:** HEALTHCHECK, `--memory`, `--cpus`, OOM kill (exit code 137), `--restart` (`no`, `on-failure`, `unless-stopped`, `always`), `docker stats`
- **Lab:** `docker ps` e status `health: starting` theke `healthy` hote dekho (10 second er moto). `docker exec app cat /sys/fs/cgroup/memory.max` diye limit ta container er bhitor theke dekho. 20 second por `crash` er RestartCount 3.
- **Bhango:** `docker run -d --name sick --restart always --health-cmd "exit 1" --health-interval 5s counter:v3` dao. 20 second por `docker ps`: `unhealthy`, kintu Docker restart koreni.
- **Note:** Docker nije unhealthy container restart kore na, shudhu khobor dey. Kubernetes er liveness probe ei kaj ta kore (Kubernetes roadmap er Lesson 8).
- **Pass:** Exit code 137 dekhle ki bujhbe bolte paro, ar unhealthy container Docker nije keno restart kore na jano
- **Docs:** [Resource constraints](https://docs.docker.com/engine/containers/resource_constraints/), [Restart policies](https://docs.docker.com/engine/containers/start-containers-automatically/)
- **Notes:** [cgroup ar limit](notes/04-docker-isolation-storage.html#cgroups)

File `Dockerfile`:

```
FROM python:3.13-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
RUN useradd --create-home app
USER app
ENV APP_NAME=counter
EXPOSE 8000
HEALTHCHECK --interval=10s --timeout=3s --retries=3 \
  CMD python -c "import urllib.request; urllib.request.urlopen('http://localhost:8000/health')"
CMD ["python", "app.py"]
```

```
docker build -t counter:v3 .
docker run -d --name app -p 8000:8000 --memory 128m --cpus 0.5 --restart unless-stopped counter:v3
docker ps
docker inspect app --format '{{.State.Health.Status}}'
docker stats --no-stream
docker run --name hog --memory 64m python:3.13-slim python -c "x = bytearray(200 * 1024 * 1024)"
docker inspect hog --format '{{.State.OOMKilled}} {{.State.ExitCode}}'
docker run -d --name crash --restart on-failure:3 alpine:3.24 sh -c "sleep 2; exit 1"
docker inspect crash --format '{{.RestartCount}}'
```

### [ ] Lesson 11: Debug

Folder: `11-debug`

- **Keno:** Container chalu hoy na, ba chalu hoyei bondho hoye jay: etai shobcheye beshi hoy. Ekta nirdishto krome dekhle beshirbhag shomossha 5 minute e dhora pore.
- **Topic:** `docker ps -a` ar exit code (0, 1, 125, 126, 127, 137, 255), `logs`, `inspect`, `exec`, `events`, shell chara image debug, `system df`, `prune`
- **Lab:** Nicher protita bhanga container nije banao, tarpor shudhu `ps -a`, `logs` ar `inspect` diye karon khojo.
  - [ ] `docker run --name e1 alpine:3.24 nai-command`: exit 127, emon command nei
  - [ ] `docker run --name e2 alpine:3.24 sh -c "exit 3"`: app nije 3 diye beriyeche
  - [ ] `docker run --name e3 alpine:3.24 /etc/hosts`: exit 126, chalanor onumoti nei
  - [ ] Eki `-p 8000:8000` diye duita container: `port is already allocated`
  - [ ] `docker run -d --name e5 -p 8001:8000 -e REDIS_HOST=nai counter:v3`: `curl` dile 500, `logs` e `ConnectionError`
  - [ ] 64m limit e boro memory: exit 137, `OOMKilled` true
  - [ ] Windows e lekha `start.sh` (CRLF) ENTRYPOINT hole: exit 255, `logs` e `exec /start.sh: no such file or directory`, othocho file ache. Thik koro: editor e line ending LF kore save koro, ba Dockerfile e `RUN sed -i 's/\r$//' /start.sh`
- **Note:** Shell nei emon image (distroless) debug korte tar network e onno container dhokao: `--network container:naam`. `docker system prune` bondho container ar obyobohrito jinish muche, tai age pore nao ki muchbe.
- **Pass:** Container bondho hoye gele prothom 3 ta command na dekhe bolte paro, ar exit code 125, 126, 127, 137 er mane jano
- **Docs:** [docker logs](https://docs.docker.com/reference/cli/docker/container/logs/), [docker inspect](https://docs.docker.com/reference/cli/docker/inspect/), [Pruning](https://docs.docker.com/engine/manage-resources/pruning/)
- **Notes:** [Exit code er mane](notes/01-docker-architecture.html#lifecycle)

```
docker ps -a
docker logs --tail 50 app
docker inspect app --format '{{.State.ExitCode}} {{.State.Error}}'
docker events --since 10m --until 0s
docker exec -it app sh
# Lesson 9 er hello chalu thakle, shell chara image e dhokar upay:
docker run --rm --network container:hello busybox:1.37 wget -qO- localhost:8080
docker system df
```

### [ ] Lesson 12: Project 2: web + Redis

Folder: `12-project-2`

- **Keno:** Level 2 er sob ek jaygay. Ei app ta i pore Kubernetes e jabe (Kubernetes roadmap er Lesson 6: web + Redis).
- **Lab:** counter (ba nijer app) ar Redis ekta `compose.yaml` e. Nicher shobgulo hole tick dao.
  - [ ] `docker compose up -d` ek command e sob chalu
  - [ ] Redis er data volume e, `down` er por o thake
  - [ ] Duita service er i healthcheck, `ps` e `healthy`
  - [ ] Web image non-root, tag e version (`1.1.0`), `latest` na
  - [ ] Memory limit ar `restart: unless-stopped`
  - [ ] Image registry te push kora
- **Bhango:** `docker compose stop redis` dao, tarpor `curl`: 500. `docker compose logs web` poro, tarpor `docker compose start redis` diye thik koro.
- **Note:** Compose e limit lekhar jayga: service er niche `deploy.resources.limits.memory: 128m`.
- **Pass:** Notun machine e shudhu `compose.yaml` ar registry theke puro app chalate paro
- **Docs:** [Compose quickstart](https://docs.docker.com/compose/gettingstarted/)

## Level 3: Bhitorer kotha (Ichcha hole)

### [ ] Lesson 13: Container = Linux process

Folder: `13-namespaces`

- **Keno:** Container choto VM na, host er ekta shadharon process. Namespace take alada chokhe dekhay, ar cgroup tar khoroch er shima tane. Eta bujhle Kubernetes er Pod bojha shohoj.
- **Topic:** PID, network, mount, UTS namespace, cgroup v2, `docker top`, `State.Pid`, `/proc/PID/ns`, `nsenter`
- **Lab:** `docker top` e nginx er PID boro ekta shongkha, `docker exec web ps` e shei eki process PID 1: eki process, dui chokhe. Tarpor `docker run -d --name lim --memory 100m nginx:1.29-alpine` chaliye `docker exec lim cat /sys/fs/cgroup/memory.max` dekho.
- **Bhango:** `docker run --rm --pid=host alpine:3.24 ps` dao: host er sob process dekha jay. Ejonnoi `--pid=host` ar `--privileged` shudhu shekhar jonno, ashol app e na.
- **Note:** Docker Desktop (Windows, Mac) e container chole ekta choto Linux VM e, tai `--pid=host` dekhay shei VM er process, Windows er na. `docker top` e user er naam odbhut (jemon `statd`) dekhale bhoy nei: container er UID 101 host er talikay onno name e ache.
- **Pass:** Container ar VM er farak bolte paro, ar namespace ar cgroup konta ki kore, bojhate paro
- **Docs:** [namespaces(7)](https://man7.org/linux/man-pages/man7/namespaces.7.html), [cgroups(7)](https://man7.org/linux/man-pages/man7/cgroups.7.html), [Docker overview](https://docs.docker.com/get-started/docker-overview/)
- **Notes:** [Namespace](notes/04-docker-isolation-storage.html#namespaces), [cgroup](notes/04-docker-isolation-storage.html#cgroups), [Docker Desktop er VM](notes/01-docker-architecture.html#desktop)

```
docker run -d --name web nginx:1.29-alpine
docker top web
docker exec web ps
docker inspect web --format '{{.State.Pid}}'
docker run --rm -it --privileged --pid=host alpine:3.24 sh
# bhitore, PID er jaygay uporer shongkha dao:
ls -l /proc/PID/ns
cat /proc/PID/cgroup
nsenter -t PID -n ip addr
nsenter -t PID -u hostname
```

### [ ] Lesson 14: Network er bhitor

Folder: `14-network-inside`

- **Keno:** `-p 8080:80` ashole ekta iptables niyom, ar container ra kotha bole veth ar bridge diye. Kubernetes er Pod network ar kube-proxy ei jinish er i boro rup.
- **Topic:** bridge (`docker0`), veth pair, container er `eth0`, default route, NAT (MASQUERADE), port publish er DNAT, embedded DNS `127.0.0.11`
- **Lab:** `iflink` er shongkha ta mone rakho, tarpor host er shell e `ip link | grep '^NUM:'` dao (NUM er jaygay shei shongkha): otai container er veth er onno matha. `iptables -t nat -S DOCKER` e `--dport 8080 -j DNAT --to-destination 172.17.0.x:80` khojo.
- **Bhango:** Lesson 3 er `app` ke `appnet` theke khule dao: `docker network disconnect appnet app`. Onno container theke `app` ke dako: pabe na. `docker network connect appnet app` diye ferao.
- **Note:** Docker Desktop e `--net=host` mane VM er network, Windows er na. Windows er `localhost:8080` theke VM porjonto Docker Desktop nije pouche dey.
- **Pass:** `-p 8080:80` dile packet kon pothe container e pouchay, dhape dhape bolte paro
- **Docs:** [Bridge network driver](https://docs.docker.com/engine/network/drivers/bridge/), [Packet filtering](https://docs.docker.com/engine/network/packet-filtering-firewalls/)
- **Notes:** [bridge ar veth](notes/03-docker-network.html#bridge), [-p er DNAT](notes/03-docker-network.html#publish), [Embedded DNS](notes/03-docker-network.html#dns)

```
docker run -d --name web -p 8080:80 nginx:1.29-alpine
docker exec web ip addr
docker exec web ip route
docker exec web cat /sys/class/net/eth0/iflink
docker network inspect bridge
docker run --rm -it --privileged --net=host alpine:3.24 sh
# bhitore (ekhon host er network):
ip link | grep -E 'docker0|veth'
ip addr show docker0
apk add iptables
iptables -t nat -S DOCKER
```

### [ ] Lesson 15: Image layer + storage

Folder: `15-layers`

- **Keno:** Image ashole koyekta read-only layer er stup, ar container tar upor ekta patla lekhar layer. Ejonnoi eki image er 10 ta container chalaleo disk 10 gun lage na.
- **Topic:** layer, overlay filesystem (lowerdir, upperdir), copy-on-write, `docker diff`, `docker ps -s`, image index, manifest ar digest, containerd image store
- **Lab:** `/proc/mounts` er prothom line e `lowerdir=` (image er layer gulo, `:` diye alada) ar `upperdir=` (container er lekha) khojo. `docker diff` e A mane notun, C mane bodlano, D mane mocha.
- **Bhango:** `docker exec web dd if=/dev/zero of=/big bs=1M count=50` dao, tarpor `docker ps -s`: container er size 50MB bereche. Container muchle seta chole jay, tai data container e na, volume e.
- **Note:** Notun Docker install containerd image store byabohar kore, tokhon `docker info` te driver `overlayfs` dekhay. Purono install e `overlay2`. Dharona eki.
- **Pass:** Copy-on-write ki bolte paro, ar eki image er 10 ta container keno 10 gun disk khay na, bojhate paro
- **Docs:** [Storage drivers](https://docs.docker.com/engine/storage/drivers/), [containerd image store](https://docs.docker.com/engine/storage/containerd/)
- **Notes:** [Layer er stup](notes/02-docker-image.html#layers), [overlay ar copy-on-write](notes/02-docker-image.html#overlay)

```
docker image inspect nginx:1.29-alpine --format '{{len .RootFS.Layers}}'
docker history nginx:1.29-alpine
docker run -d --name web nginx:1.29-alpine
docker exec web head -1 /proc/mounts
docker exec web sh -c "echo hi > /tmp/new.txt; rm /etc/nginx/conf.d/default.conf"
docker diff web
docker ps -s
docker buildx imagetools inspect nginx:1.29-alpine
docker info --format '{{.Driver}}'
```

## Level 4: Docker theke Kubernetes (Kubernetes er age)

### [ ] Lesson 16: CI te image build

Folder: `16-ci`

- **Keno:** Hate build ar push korle bhul hoy, ar kon commit theke kon image holo mone thake na. Push korlei CI nije build kore, commit SHA diye tag dey.
- **Topic:** GitHub Actions workflow, `docker/login-action`, `docker/build-push-action`, `ghcr.io`, `GITHUB_TOKEN`, `permissions`, commit SHA tag
- **Lab:** Nijer app er repo te workflow rakho, `main` e push koro. GitHub er Packages e image dekho, tarpor nijer machine e pull kore chalao. `git log -1 --format=%H` diye SHA miliye dekho.
- **Bhango:** `permissions` er `packages: write` line muche push koro: push er dhape `denied` ashbe. Actions er log poro, tarpor line ta ferao.
- **Note:** Repo ba username e boro hater okkhor thakle `ghcr.io` r tag bhange, tokhon tag e choto hater naam nije lekho. Ei workflow GitHub e chaliye dekha hoyni; action gulor version December 2026 er. Puro CI/CD (PR e test, minikube e deploy, Argo CD) dhape dhape: [CI/CD roadmap](../cicd/roadmap.html).
- **Pass:** Kon image kon commit theke esheche, tag dekhe bolte paro
- **Docs:** [GitHub Actions + Docker](https://docs.docker.com/build/ci/github-actions/), [Publish Docker images](https://docs.github.com/en/actions/tutorials/publish-packages/publish-docker-images)
- **Notes:** [Naam, tag ar digest](notes/02-docker-image.html#registry)

File `.github/workflows/image.yml`:

```
name: image

on:
  push:
    branches: [main]

permissions:
  contents: read
  packages: write

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: docker/login-action@v4
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: docker/setup-buildx-action@v4
      - uses: docker/build-push-action@v7
        with:
          push: true
          tags: ghcr.io/${{ github.repository }}:${{ github.sha }}
```

```
git add .github/workflows/image.yml
git commit -m "Build image in CI"
git push
# GitHub er Actions tab e run sesh hole:
docker pull ghcr.io/YOURNAME/REPO:COMMIT_SHA
```

### [ ] Lesson 17: Docker theke Kubernetes

Folder: `17-to-k8s`

- **Keno:** Kubernetes container chalay containerd diye, Docker diye na. Tobu tomar banano image hubohu chole, karon duitai eki OCI format bojhe. Compose er protita jinish er Kubernetes e ekta jora ache.
- **Topic:** OCI image, containerd, CRI, Compose theke Kubernetes, `minikube image load`, `imagePullPolicy`, `imagePullSecrets`, stdout e log, SIGTERM e thama
- **Lab:** Browser e `localhost:8000` kholo. Tarpor nicher mil gulo nijer chokhe khojo: Compose er service -> Deployment + Service, `ports` -> Service, `environment` -> ConfigMap ba Secret, `volumes` -> PVC, `healthcheck` -> probe, `deploy.resources` -> requests ar limits, `restart` -> controller nijei.
- **Bhango:** `kubectl create deployment bad --image=counter:v9` dao (emon image nei): Pod `ErrImagePull`, tarpor `ImagePullBackOff`. `kubectl describe pod` er Events poro. Ar Docker ei dekho: `docker run -d --name web counter:v3`, tarpor `docker stop web`: timeout shesh howa porjonto opekkha kore exit 137, karon Python PID 1 hoye SIGTERM shone na. `--init` diye abar chalao: shathe shathe exit 143.
- **Note:** Kubernetes e jawar age tinta jinish thik rakho. Private image (jemon ghcr) hole `kubectl create secret docker-registry` diye secret baniye Pod e `imagePullSecrets` dao. Log file e na, stdout ba stderr e lekho: `kubectl logs` shekhan thekei pore. Ar app jeno SIGTERM e thame: Pod muchle Kubernetes SIGTERM diye 30 second opekkha kore, tarpor mere fele, ar shekhane `--init` er moto shohoj flag nei, tai code e SIGTERM dhoro ba image e `tini` rakho. Erpor Kubernetes roadmap er Lesson 1. Ei lesson er minikube ongsho ar `imagePullSecrets` ei lekhar shomoy chaliye dekha hoyni.
- **Pass:** Compose file er protita ongsho Kubernetes er kon object e jay bolte paro
- **Docs:** [Container runtimes](https://kubernetes.io/docs/setup/production-environment/container-runtimes/), [Dockershim FAQ](https://kubernetes.io/blog/2022/02/17/dockershim-faq/), [minikube: image load](https://minikube.sigs.k8s.io/docs/handbook/pushing/), [Private registry theke pull](https://kubernetes.io/docs/tasks/configure-pod-container/pull-image-private-registry/)
- **Notes:** [Kubernetes e Docker kothay](notes/01-docker-architecture.html#k8s), [Docker network bonam Pod network](notes/03-docker-network.html#k8s)

```
minikube start
minikube image load counter:v3
minikube image ls
kubectl create deployment counter --image=counter:v3
kubectl expose deployment counter --port=8000
kubectl port-forward service/counter 8000:8000
minikube ssh -- sudo crictl ps
```

## Er por (dorkar hole)

- [ ] Kubernetes roadmap, Lesson 1 theke ([shekho](../k8s/roadmap.html))
- [ ] BuildKit er bakita: cache mount, secret mount, multi-platform build ([shekho](https://docs.docker.com/build/))
- [ ] Rootless Docker ([shekho](https://docs.docker.com/engine/security/rootless/))
- [ ] Image scan ar SBOM: Docker Scout ba Trivy ([shekho](https://docs.docker.com/scout/))
- [ ] Nije choto container runtime lekho: namespace ar cgroup diye ([shekho](https://github.com/lizrice/containers-from-scratch))
- [ ] Compose Watch: code bodlalei container e pouchay ([shekho](https://docs.docker.com/compose/how-tos/file-watch/))
- [ ] CI/CD roadmap: GitHub Actions diye test, image, minikube e deploy ar Argo CD ([shekho](../cicd/roadmap.html))

## Shob shomoy kaje lagbe

- [Docker docs](https://docs.docker.com/)
- [CLI reference](https://docs.docker.com/reference/cli/docker/)
- [Dockerfile reference](https://docs.docker.com/reference/dockerfile/)
- [Compose file reference](https://docs.docker.com/reference/compose-file/)
- [Play with Docker: browser e free lab](https://labs.play-with-docker.com/)
