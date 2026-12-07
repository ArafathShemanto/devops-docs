# CI/CD রোডম্যাপ

GitHub Actions diye nijer app er CI/CD: push korle test, image build, `ghcr.io` te push, tarpor minikube e deploy. Protita lesson 15-25 minute. Browser e dekhte `roadmap.html` kholo, lesson er alada page `documentation/index.html` e.

Ekta i niyom: tara nei. Klanto din e shudhu `documentation/level-0/cheat-sheet.html` dekho. Shudhu CI chaile Level 1 (Lesson 1-5) koro.

Sob lab ek practice repo te: GitHub er private `counter-ci`, protita lesson ekta branch. Prothome nijer PC r runner diye deploy (Level 2), sheshe Argo CD diye GitOps (Level 3).

## Level 0: Prostuti

### Niyom

1. Din e ekta lesson, 15-25 minute. Klanto din e shudhu cheat sheet e chokh bulao, shetao gona hobe. Niyom ekta i: porpor 2 din bad na.
2. Age push kore chalao, tarpor keno poro. Workflow nije type koro, copy na: indentation er bhul hatei shekha hoy.
3. Sob lesson ek repo te: GitHub er private `counter-ci`. Protita lesson er nijer branch (`01-recap`, `02-test`), sheshe PR khule main e merge.
4. Protita lesson e 3 ta kaj: banao, bhango, thik koro.
5. Pass er kaj ta na dekhe parle tobei tick dao.
6. Lal X dekhle age nije 10 minute: Actions tab, tarpor lal job, tarpor lal step er log er shesh 20 line. Tarpor o na hole porer lesson dhoro, pore fire esho.
7. Push er age YAML porikkha koro: `docker run --rm -v ${PWD}:/repo -w /repo rhysd/actionlint:latest`. YAML e Tab na, shudhu space. Private repo te Free plan e mashe 2,000 minute; ei set er sob lesson mile tar onek kom lage.

### Age ja jana lagbe

- [ ] Git: branch, commit, push, pull request ([shekho](https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/proposing-changes-to-your-work-with-pull-requests/about-pull-requests))
- [ ] Docker: Dockerfile, build, registry, tag (Docker roadmap er Lesson 2, 8, 16) ([shekho](../docker/roadmap.html))
- [ ] Kubernetes: Deployment, Service, rollout (Kubernetes roadmap er Lesson 1-3) ([shekho](../k8s/roadmap.html))
- [ ] YAML: list, map, indentation, ar `: ` er fad ([shekho](https://learnxinyminutes.com/yaml/))

### Setup

- [ ] GitHub account, ar nijer machine theke `git push` chole ([shekho](https://docs.github.com/en/get-started/start-your-journey/creating-an-account-on-github))
- [ ] GitHub e ekta private repo: `counter-ci` (keno private: Lesson 7) ([shekho](https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-new-repository))
- [ ] Docker chole: `docker version` e Client ar Server duitai
- [ ] minikube ar kubectl: `minikube start`, tarpor `kubectl get nodes` e `Ready` ([shekho](https://minikube.sigs.k8s.io/docs/start/))
- [ ] Ichcha hole VS Code e GitHub Actions extension: YAML er bhul agei dekhay ([shekho](https://marketplace.visualstudio.com/items?itemName=GitHub.vscode-github-actions))

### Age kichu shikhecho?

Docs na dekhe 5 tai parle Lesson 6 theke shuru koro, Lesson 5 er `ci.yml` repo te rekhe.

- [ ] PR e test chalano workflow nije likhte paro
- [ ] `ghcr.io` te commit SHA tag diye image push korte paro
- [ ] Secret ar variable er farak, ar `permissions` keno kom diye shuru, bolte paro
- [ ] `needs` diye job er krom ar `if:` diye shorto dite paro
- [ ] Lal X er log theke karon khuje pao

### Porishkar rakho

Ki cholche:

```
kubectl --context minikube get all -n counter
minikube profile list
```

counter app mucho (Argo CD thakle age Application mucho, noile she abar banabe):

```
kubectl --context minikube -n argocd delete application counter
kubectl --context minikube delete namespace counter
```

Argo CD mucho:

```
kubectl --context minikube delete namespace argocd
```

Runner shorao, runner er folder e chalao (token pabe Settings, Actions, Runners, runner, Remove e):

```
./config.cmd remove --token TOKEN
```

minikube bondho rakho, bhitorer jinish thake:

```
minikube stop
```

### Cheat sheet

Workflow er kathamo, context, kajer action, deploy ar Argo CD r command, ar shadharon error er mane ek page e: `documentation/level-0/cheat-sheet.html`.

## Level 1: CI (Shoptaho 1)

### [ ] Lesson 1: Workflow recap + log pora

Branch: `01-recap`

- **Keno:** CI r sob kaj sheshe ekta proshne ashe: lal X keno? Workflow er gothon ar log pora hate thakle baki lesson gulo shohoj.
- **Topic:** `on` (push, pull_request, workflow_dispatch), job, step, `runs-on`, `uses` bonam `run`, `actions/checkout`, default env var (`$GITHUB_SHA`), Actions tab er log, actionlint
- **Lab:** Age repo te counter app rakho: Docker roadmap er Lesson 2 er `app.py`, `requirements.txt`, `.dockerignore` ar Lesson 10 er `Dockerfile`. Tarpor workflow push koro. Actions tab e run kholo, protita step khule dekho: checkout er por `ls -la` te tomar file ache. PR khule main e merge koro, tarpor Actions, hello, "Run workflow" chapo: `workflow_dispatch` hate chalay.
- **Bhango:** `run: echo "commit $GITHUB_SHA ..."` e `commit` er pore ekta colon dao: `echo "commit: $GITHUB_SHA ..."`. Push korle run shuru i hoy na, Actions e "Invalid workflow file" ashe: YAML `: ` ke key bhabe. actionlint o ekoi line dekhay. Thik koro: puro command `run: |` er porer line e lekho.
- **Note:** `${{ github.sha }}` ar shell er `$GITHUB_SHA` ekoi man. `run` er bhitore env var lekhai bhalo obhyash, Lesson 4 e dekhbe keno. "Run workflow" button shudhu default branch e (main) thaka workflow e ashe.
- **Pass:** Lal X ola run khule 1 minute e kon step ar kon line e bhengeche bolte paro
- **Docs:** [Workflow syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax), [Events that trigger workflows](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows), [actionlint](https://github.com/rhysd/actionlint)

File `.github/workflows/hello.yml`:

```
name: hello

on:
  push:
  workflow_dispatch:

jobs:
  hello:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Who and what
        run: echo "commit $GITHUB_SHA on $GITHUB_REF_NAME by $GITHUB_ACTOR"
      - name: Files from the repo
        run: ls -la
      - run: python3 --version
```

```
git switch -c 01-recap
git add .github/workflows/hello.yml
git commit -m "Add hello workflow"
git push -u origin 01-recap
# push er age nijer machine e YAML porikkha (repo r folder e):
docker run --rm -v ${PWD}:/repo -w /repo rhysd/actionlint:latest
```

### [ ] Lesson 2: Test + PR check

Branch: `02-test`

- **Keno:** Test hate chalale kono din bhule jabe. Protita PR e CI nije test chalale bhanga code main e dhokar agei lal X dekhay.
- **Topic:** `pull_request` event, `actions/setup-python`, pip cache, pytest, PR er check, ruleset (public repo ba Pro te)
- **Lab:** GitHub e `02-test` theke PR kholo. PR er niche check cholte dekho, shobuj hole merge koro. Porer run e setup-python er log e cache er line khojo: pip abar sob namay na.
- **Bhango:** Notun branch e `app.py` te `hits += 1` ke `hits += 2` koro, push kore PR kholo. Lal X ashbe. Log e `test_home_counts_up` er `assert` line khojo: koto asha korechilo ar koto peyeche poro. Thik kore abar push koro: ekoi PR shobuj hoy.
- **Note:** Private repo te Free plan e ruleset ba branch protection nei, tai lal PR o merge button e merge hoye jay: niyom ta tomar. Public repo te (ba GitHub Pro te) ruleset diye `test` check required korle GitHub nijei atkay.
- **Pass:** Lal PR er log theke 2 minute e karon bolte paro, ar lal PR merge koro na
- **Docs:** [Building and testing Python](https://docs.github.com/en/actions/tutorials/build-and-test-code/python), [About rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets)

File `test_app.py`:

```
from app import app

def test_home_counts_up():
    client = app.test_client()
    first = client.get("/").get_data(as_text=True)
    second = client.get("/").get_data(as_text=True)
    assert first.startswith("counter: ")
    assert int(second.split()[1]) == int(first.split()[1]) + 1

def test_health():
    response = app.test_client().get("/health")
    assert response.status_code == 200
    assert response.get_data(as_text=True) == "ok\n"
```

File `.github/workflows/test.yml`:

```
name: test

on:
  pull_request:
  push:
    branches: [main]

permissions:
  contents: read

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-python@v7
        with:
          python-version: "3.13"
          cache: pip
      - run: pip install -r requirements.txt pytest
      - run: pytest -v
```

```
git switch main
git pull
git switch -c 02-test
# nijer machine e age chaliye dekho:
pip install -r requirements.txt pytest
pytest -v
git add test_app.py .github/workflows/test.yml
git commit -m "Run tests in CI"
git push -u origin 02-test
```

### [ ] Lesson 3: Image build + ghcr push

Branch: `03-image`

- **Keno:** Docker roadmap er Lesson 16 e CI image baniyechilo. Ebar aro paka: PR e shudhu build hoy, tai bhanga Dockerfile agei dhora pore. Push hoy shudhu main e, ar tag e puro commit SHA.
- **Topic:** `docker/metadata-action` (tag ar label), `docker/login-action`, `docker/build-push-action`, `push: ${{ github.event_name == 'push' }}`, `permissions: packages: write`, gha cache, `ghcr.io`, Git context
- **Lab:** PR er run e image build hoy, kintu login er dhap skip (dhusor) ar push hoy na. Merge er por main er run e push hoy. Repo r page e dan dike Packages e `counter-ci` dekho: tag puro commit SHA. Nijer machine e pull kore `docker run --rm -p 8000:8000 ghcr.io/YOURNAME/counter-ci:COMMIT_SHA` chalao.
- **Bhango:** Notun branch e `Dockerfile` er dui jaygay `requirements.txt` ke `requirement.txt` koro, push kore PR kholo. `image` job lal, log er sheshe `"/requirement.txt": not found`. main e kichui jayni, registry o ager moto. Naam thik kore push koro: ekoi PR shobuj.
- **Note:** `packages: write` na thakle push er dhape `denied` ashe (Docker roadmap er Lesson 16 e dekhecho). Private repo theke push kora image o private. Nijer machine e pull korte `docker login ghcr.io` e password er jaygay ekta classic personal access token dao, shudhu `read:packages` diye (GitHub, Settings, Developer settings). build-push-action nijei repo tene ney (Git context), tai checkout lage na. Ei workflow GitHub e chaliye dekha hoyni; YAML actionlint diye porikkha kora.
- **Pass:** Registry r jekono image dekhe kon commit theke esheche bolte paro, ar PR e keno push hoy na bojhate paro
- **Docs:** [Publishing Docker images](https://docs.github.com/en/actions/tutorials/publish-packages/publish-docker-images), [Container registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry), [metadata-action](https://github.com/docker/metadata-action)

File `.github/workflows/image.yml`:

```
name: image

on:
  pull_request:
  push:
    branches: [main]

permissions:
  contents: read
  packages: write

env:
  # Lowercase only. Put your own GitHub username here.
  IMAGE: ghcr.io/yourname/counter-ci

jobs:
  image:
    runs-on: ubuntu-latest
    steps:
      - id: meta
        uses: docker/metadata-action@v6
        with:
          images: ${{ env.IMAGE }}
          tags: type=sha,format=long,prefix=
      - if: github.event_name == 'push'
        uses: docker/login-action@v4
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: docker/setup-buildx-action@v4
      - uses: docker/build-push-action@v7
        with:
          push: ${{ github.event_name == 'push' }}
          tags: ${{ steps.meta.outputs.tags }}
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: type=gha
          cache-to: type=gha,mode=max
```

```
git switch main
git pull
git switch -c 03-image
# image.yml e yourname er jaygay nijer GitHub username (choto hater)
git add .github/workflows/image.yml
git commit -m "Build and push the image"
git push -u origin 03-image
# PR merge er por, main er run shesh hole:
git switch main
git pull
git log -1 --format=%H
docker login ghcr.io -u YOURNAME
docker pull ghcr.io/YOURNAME/counter-ci:COMMIT_SHA
```

### [ ] Lesson 4: Secret, variable, permissions

Branch: `04-secrets`

- **Keno:** CI r hate registry r, pore cluster er chabi thake. Kon chabi kothay rakhbe, ke kotota pabe, ar bairer lekha kivabe tomar command e dhuke porte pare: etuku janle boro bhul gulo erano jay.
- **Topic:** secret bonam variable (`secrets.X`, `vars.X`), log e `***`, `permissions` (kom diye shuru), `GITHUB_TOKEN`, fork PR e secret nei, `pull_request` bonam `pull_request_target`, script injection, action ke SHA te pin, Dependabot
- **Lab:** Settings, Secrets and variables, Actions e ekta secret `DEMO_TOKEN` (jekono lekha) ar ekta variable `GREETING` banao. PR kholo: log e variable puro dekhay, secret dekhay `***`, kintu length thiki ashe. Tarpor test.yml er `actions/checkout` ke SHA te pin koro: release page theke v7 er puro commit SHA niye lekho `uses: actions/checkout@SHA # v7`. Notun version ele Dependabot nijei PR khulbe.
- **Bhango:** Notun branch e secrets.yml er shesh line bodlao: `run: echo "title is ${{ github.event.pull_request.title }}"`. PR er title dao `x"; ls -la; echo "`. Log e title er bodole file er talika: bairer lekha tomar command hoye cholche. actionlint chalao, she thik ei line tai dekhay. Ager moto env var diye thik koro.
- **Note:** Secret bodle (jemon ulte) likhle GitHub ar chine `***` kore na, tai secret kokhono log e likho na. Fork theke asha PR e secret jay na, ar `GITHUB_TOKEN` shudhu porte pare. `pull_request_target` shei shurokkha tule dey, tai eta erao. Ei lesson GitHub e chaliye dekha hoyni; actionlint er ongsho chaliye dekha.
- **Pass:** Fork er PR e secret keno nei, `permissions` keno kom diye shuru, ar action keno SHA te pin, bojhate paro
- **Docs:** [Secure use reference](https://docs.github.com/en/actions/reference/security/secure-use), [Using secrets](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets), [Dependabot for actions](https://docs.github.com/en/code-security/dependabot/working-with-dependabot/keeping-your-actions-up-to-date-with-dependabot)

File `.github/workflows/secrets.yml`:

```
name: secrets

on:
  workflow_dispatch:
  pull_request:

permissions: {}

jobs:
  show:
    runs-on: ubuntu-latest
    env:
      GREETING: ${{ vars.GREETING }}
      TOKEN: ${{ secrets.DEMO_TOKEN }}
      TITLE: ${{ github.event.pull_request.title }}
    steps:
      - run: echo "variable is $GREETING"
      - run: echo "secret is $TOKEN"
      - run: echo "secret length is ${#TOKEN}"
      - name: PR title, safely
        if: github.event_name == 'pull_request'
        run: echo "title is $TITLE"
```

File `.github/dependabot.yml`:

```
version: 2
updates:
  - package-ecosystem: github-actions
    directory: /
    schedule:
      interval: weekly
```

```
git switch main
git pull
git switch -c 04-secrets
git add .github/workflows/secrets.yml .github/dependabot.yml
git commit -m "Secrets demo and Dependabot"
git push -u origin 04-secrets
# injection dhorte:
docker run --rm -v ${PWD}:/repo -w /repo rhysd/actionlint:latest
```

### [ ] Lesson 5: Project 1: PR e test, main e image

Branch: `05-project-1`

- **Keno:** Level 1 er sob ek workflow e: PR e test ar build, main e test pass korle tobei image push. Baki dui level er opor ei darabe.
- **Lab:** test.yml ar image.yml muche ei `ci.yml` rakho, tahole ekoi kaj dubar cholbe na. Nicher sob gulo hole tick dao.
  - [ ] PR e `test` ar `image` duto job chole, image push hoy na
  - [ ] main e `image` chole shudhu `test` shobuj hole (`needs: test`)
  - [ ] Image er tag puro commit SHA, `latest` nei
  - [ ] Workflow e shudhu `contents: read`, `packages: write` shudhu image job e
  - [ ] README te CI badge
  - [ ] Action gulo SHA te pin, ba Dependabot chalu
- **Bhango:** `test_app.py` te ekta test bhango ar main e merge koro (private repo te GitHub atkabe na). main er run e `test` lal, `image` cholei ni. Registry te notun tag asheni: bhanga code er image toiri i hoyni. Test thik koro.
- **Note:** Badge er link: `https://github.com/YOURNAME/counter-ci/actions/workflows/ci.yml/badge.svg`. Private repo te badge shudhu tumi dekho. Job er `permissions` workflow er `permissions` er sathe jog hoy na, puro ta bodle dey, tai image job e `contents: read` abar lekha.
- **Pass:** Notun keu PR khulle ki ki cholbe, ar main e kokhon image push hobe, workflow na dekhe bolte paro
- **Docs:** [Workflow syntax: needs](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#jobsjob_idneeds), [Status badge](https://docs.github.com/en/actions/how-tos/monitor-workflows/add-a-status-badge)

File `.github/workflows/ci.yml`:

```
name: ci

on:
  pull_request:
  push:
    branches: [main]

permissions:
  contents: read

env:
  # Lowercase only. Put your own GitHub username here.
  IMAGE: ghcr.io/yourname/counter-ci

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-python@v7
        with:
          python-version: "3.13"
          cache: pip
      - run: pip install -r requirements.txt pytest
      - run: pytest -v

  image:
    needs: test
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write
    steps:
      - id: meta
        uses: docker/metadata-action@v6
        with:
          images: ${{ env.IMAGE }}
          tags: type=sha,format=long,prefix=
      - if: github.event_name == 'push'
        uses: docker/login-action@v4
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: docker/setup-buildx-action@v4
      - uses: docker/build-push-action@v7
        with:
          push: ${{ github.event_name == 'push' }}
          tags: ${{ steps.meta.outputs.tags }}
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: type=gha
          cache-to: type=gha,mode=max
```

```
git switch main
git pull
git switch -c 05-project-1
git rm .github/workflows/test.yml .github/workflows/image.yml
git add .github/workflows/ci.yml
git commit -m "One CI workflow: test, then image"
git push -u origin 05-project-1
```

## Level 2: Deploy: self-hosted runner (Shoptaho 2)

### [ ] Lesson 6: Manifest + kind e CI test

Branch: `06-kind-test`

- **Keno:** Bhanga manifest nijer cluster e pouchanor agei dhora bhalo. CI r bhitorei ekta choto cluster (kind) baniye app chaliye dekha jay, kaj sheshe sheta muche jay.
- **Topic:** `k8s/` folder, kustomize (`kubectl apply -k`), `images` diye image er naam ar tag, `helm/kind-action`, `kind load docker-image`, `rollout status --timeout`, smoke test, `if: failure()`
- **Lab:** `kustomization.yaml` e `yourname` bodlao. PR er run e `kind` job kholo: cluster toiri, image load, apply, duto rollout, tarpor smoke test e `counter: 1 hits`. Ei job image registry theke ane na, nije build kore kind e dhokay, tai PR eo chole.
- **Bhango:** `counter.yaml` e duto `path: /health` ke `/helth` koro. `rollout status` 120 second opekkha kore `error: timed out waiting for the condition` diye lal hoy. Shesher "What went wrong" step e Pod ar event poro: probe failed. Thik koro.
- **Note:** `counter.yaml` e `imagePullSecrets: ghcr` ache Lesson 7 er jonno. kind e ei secret nei, tobu chole, karon image age thekei bhitore ache. `sed` er line shudhu CI r copy te image er naam bodlay, repo te na. Ei lesson er manifest ar command minikube e chaliye dekha; kind job GitHub e chaliye dekha hoyni.
- **Pass:** Bhanga manifest tomar cluster e pouchanor agei CI te dhora pore, ar log theke karon bolte paro
- **Docs:** [kind-action](https://github.com/helm/kind-action), [kind: quick start](https://kind.sigs.k8s.io/docs/user/quick-start/), [Kustomize](https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/)

File `k8s/namespace.yaml`:

```
apiVersion: v1
kind: Namespace
metadata:
  name: counter
```

File `k8s/redis.yaml`:

```
apiVersion: apps/v1
kind: Deployment
metadata:
  name: redis
spec:
  replicas: 1
  selector:
    matchLabels:
      app: redis
  template:
    metadata:
      labels:
        app: redis
    spec:
      containers:
        - name: redis
          image: redis:8-alpine
          ports:
            - containerPort: 6379
          readinessProbe:
            exec:
              command: ["redis-cli", "ping"]
            periodSeconds: 5
          resources:
            requests:
              cpu: 50m
              memory: 32Mi
            limits:
              memory: 128Mi
---
apiVersion: v1
kind: Service
metadata:
  name: redis
spec:
  selector:
    app: redis
  ports:
    - port: 6379
```

File `k8s/counter.yaml`:

```
apiVersion: apps/v1
kind: Deployment
metadata:
  name: counter
spec:
  replicas: 2
  selector:
    matchLabels:
      app: counter
  template:
    metadata:
      labels:
        app: counter
    spec:
      imagePullSecrets:
        - name: ghcr
      containers:
        - name: counter
          image: counter
          ports:
            - containerPort: 8000
          env:
            - name: APP_NAME
              value: counter
            - name: REDIS_HOST
              value: redis
          readinessProbe:
            httpGet:
              path: /health
              port: 8000
            periodSeconds: 5
          livenessProbe:
            httpGet:
              path: /health
              port: 8000
            periodSeconds: 10
          resources:
            requests:
              cpu: 50m
              memory: 64Mi
            limits:
              memory: 256Mi
---
apiVersion: v1
kind: Service
metadata:
  name: counter
spec:
  selector:
    app: counter
  ports:
    - port: 8000
```

File `k8s/kustomization.yaml`:

```
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: counter
resources:
  - namespace.yaml
  - redis.yaml
  - counter.yaml
images:
  - name: counter
    newName: ghcr.io/yourname/counter-ci
    newTag: "0"
```

File `ci.yml e notun job (image er pore)`:

```
  kind:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - run: docker build -t counter:ci .
      - uses: helm/kind-action@v1
        with:
          cluster_name: ci
      - run: kind load docker-image counter:ci --name ci
      - name: Use the image built above (only in this CI copy)
        run: |
          sed -i -e 's|newName: .*|newName: counter|' -e 's|newTag: .*|newTag: ci|' k8s/kustomization.yaml
      - run: kubectl apply -k k8s/
      - run: kubectl -n counter rollout status deployment/redis --timeout=120s
      - run: kubectl -n counter rollout status deployment/counter --timeout=120s
      - name: Smoke test through the Service
        run: kubectl -n counter exec deploy/counter -- python -c "import urllib.request; print(urllib.request.urlopen('http://counter:8000').read().decode())"
      - name: What went wrong
        if: failure()
        run: kubectl -n counter get pods,events
```

```
git switch main
git pull
git switch -c 06-kind-test
# nijer machine e ashol YAML age dekho:
kubectl kustomize k8s/
git add k8s .github/workflows/ci.yml
git commit -m "Test the manifests on kind"
git push -u origin 06-kind-test
```

### [ ] Lesson 7: Self-hosted runner theke minikube

Branch: `07-self-hosted`

- **Keno:** GitHub er runner cloud e chole, tomar PC r minikube dekhte pay na. Tomar PC tei ekta runner chalale she nijer machine er kubectl diye deploy korte pare: push korlei app minikube e bodlay.
- **Topic:** self-hosted runner (Windows), label, `runs-on: [self-hosted, minikube]`, `needs: [image, kind]`, `if: github.event_name == 'push'`, `kubectl set image`, `--context minikube`, private image er `imagePullSecrets`, runner er nirapotta
- **Lab:** Repo r Settings, Actions, Runners, New self-hosted runner, Windows bachho. Je command dekhay, shegulo PowerShell e repo r baire ekta alada folder e (jemon `C:\actions-runner`) chalao. `config.cmd` er proshno gulote Enter, shudhu service er proshne `N`. `./run.cmd` chola terminal e `Listening for Jobs` dekho. Tarpor `07-self-hosted` branch e deploy job ar `.github/actionlint.yaml` jog kore main e merge koro (ei file chara actionlint `minikube` label chene na): runner er terminal e job ashe, ar `kubectl -n counter get pods -o wide` e notun Pod, image e shei commit er SHA.
- **Bhango:** Runner er terminal e `Ctrl+C` diye thamao, tarpor main e ekta choto commit push koro. Deploy job atke thake: `Waiting for a runner to pick up this job`. `./run.cmd` abar chalao: opekkhay thaka job nijei tule ney.
- **Note:** Self-hosted runner shudhu private repo te: public repo te je keu fork theke PR khule tomar PC te command chalate pare. Runner ke Windows service banio na: kajer shomoy `./run.cmd`, sheshe bondho. Deploy job shudhu main e push hole chole, PR e na. Runner tomar user hishebe chole, tai tomar kubeconfig pay; `--context minikube` bhul cluster e deploy atkay. `ImagePullBackOff` hole `ghcr` secret ar token er `read:packages` dekho. Runner ar ghcr er ongsho chaliye dekha hoyni; kubectl er command minikube e chaliye dekha.
- **Pass:** kubectl na chuye, shudhu push kore, minikube er Pod e notun commit er image ante paro
- **Docs:** [Adding self-hosted runners](https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/add-runners), [Secure use reference](https://docs.github.com/en/actions/reference/security/secure-use), [Private registry theke pull](https://kubernetes.io/docs/tasks/configure-pod-container/pull-image-private-registry/)

File `ci.yml e notun job (kind er pore)`:

```
  deploy:
    needs: [image, kind]
    if: github.event_name == 'push'
    runs-on: [self-hosted, minikube]
    defaults:
      run:
        shell: powershell
    steps:
      - run: kubectl --context minikube -n counter set image deployment/counter counter=${{ env.IMAGE }}:${{ github.sha }}
      - run: kubectl --context minikube -n counter rollout status deployment/counter --timeout=120s
```

File `.github/actionlint.yaml`:

```
self-hosted-runner:
  labels:
    - minikube
```

```
minikube start
# TOKEN: classic personal access token, shudhu read:packages
kubectl --context minikube create namespace counter
kubectl --context minikube -n counter create secret docker-registry ghcr --docker-server=ghcr.io --docker-username=YOURNAME --docker-password=TOKEN
# k8s/kustomization.yaml er newTag e ghcr e ache emon ekta puro SHA dao (etao ei branch e commit hobe), tarpor:
kubectl --context minikube apply -k k8s/
kubectl --context minikube -n counter get pods
# runner er folder e, GitHub je command dekhay shegulor shesh duto:
./config.cmd --url https://github.com/YOURNAME/counter-ci --token RUNNER_TOKEN --labels minikube
./run.cmd
```

### [ ] Lesson 8: Nirapod deploy: rollout, undo, hater button

Branch: `08-safe-rollout`

- **Keno:** Push e deploy chalu holo. Ebar kharap version ele? Deploy er por dekho app shotti chalu holo kina, na hole ageratay fero. Ar purono jekono version hate beche chalanor ekta button rakho.
- **Topic:** `rollout status --timeout` diye deploy er fol, `if: failure()` step, `rollout undo`, `concurrency` (ekshathe duto deploy na), `workflow_dispatch` er `inputs`, env var diye input, environment approval (public repo ba Pro te)
- **Lab:** Merge er por Actions, deploy, Run workflow e ager kono commit er puro SHA dao: app shei version e fere. `kubectl -n counter get deploy counter -o wide` e image dekho. Tarpor abar notun ta dao.
- **Bhango:** Run workflow e emon tag dao ja nei, jemon `nai`. Notun Pod `ErrImagePull` e atkay, `rollout status` 120 second por `timed out` diye lal, tarpor undo step chole. `kubectl -n counter get pods`: purono Pod gulo puro shomoy cholchilo, app ekbaro bondho hoyni.
- **Note:** Rolling update notun Pod ready na howa porjonto purono gulo rakhe, tai kharap version eo app cholte thake; undo shudhu Deployment ke ager obosthay feray. PowerShell 5.1 e `||` nei, tai undo alada step e, `if: failure()` diye. Free plan e private repo te environment nei; public repo te environment e required reviewer dile deploy job karo approve er opekkha kore. kubectl er ongsho minikube e chaliye dekha; workflow GitHub e chaliye dekha hoyni.
- **Pass:** Kharap version deploy hole nijei ageratay fere, ar jekono purono version ek button e chalate paro
- **Docs:** [kubectl rollout](https://kubernetes.io/docs/reference/kubectl/generated/kubectl_rollout/), [Concurrency](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/control-workflow-concurrency), [Manually run a workflow](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow)

File `ci.yml er deploy job er notun rup`:

```
  deploy:
    needs: [image, kind]
    if: github.event_name == 'push'
    runs-on: [self-hosted, minikube]
    defaults:
      run:
        shell: powershell
    concurrency:
      group: deploy-minikube
      cancel-in-progress: false
    steps:
      - run: kubectl --context minikube -n counter set image deployment/counter counter=${{ env.IMAGE }}:${{ github.sha }}
      - run: kubectl --context minikube -n counter rollout status deployment/counter --timeout=120s
      - name: Roll back if the new version never became ready
        if: failure()
        run: kubectl --context minikube -n counter rollout undo deployment/counter
```

File `.github/workflows/deploy.yml`:

```
name: deploy

on:
  workflow_dispatch:
    inputs:
      tag:
        description: Image tag to deploy (a full commit SHA)
        required: true

permissions: {}

env:
  # Lowercase only. Put your own GitHub username here.
  IMAGE: ghcr.io/yourname/counter-ci

concurrency:
  group: deploy-minikube
  cancel-in-progress: false

jobs:
  deploy:
    runs-on: [self-hosted, minikube]
    defaults:
      run:
        shell: powershell
    env:
      TAG: ${{ inputs.tag }}
    steps:
      - run: kubectl --context minikube -n counter set image deployment/counter "counter=${env:IMAGE}:${env:TAG}"
      - run: kubectl --context minikube -n counter rollout status deployment/counter --timeout=120s
      - name: Roll back if the new version never became ready
        if: failure()
        run: kubectl --context minikube -n counter rollout undo deployment/counter
```

```
git switch main
git pull
git switch -c 08-safe-rollout
git add .github/workflows
git commit -m "Safe deploys and a manual deploy button"
git push -u origin 08-safe-rollout
# deploy er itihash:
kubectl --context minikube -n counter rollout history deployment/counter
```

## Level 3: GitOps: Argo CD (Shoptaho 3)

### [ ] Lesson 9: Argo CD + tag bump

Branch: `09-argocd`

- **Keno:** Etokkhon CI cluster e dhuke deploy korto, tai tomar PC te runner lagto. GitOps e ulto: CI shudhu Git e lekhe kon image cholbe, ar cluster er bhitorer Argo CD Git dekhe nijei miliye ney. Runner lage na, ar cluster e ki cholche Git dekhei bola jay.
- **Topic:** Argo CD, Application, `repoURL` + `path`, automated sync, `prune`, `selfHeal`, deploy key (shudhu porar), CI theke `newTag` bodle commit, `contents: write`, `paths-ignore`, `GITHUB_TOKEN` er push notun run chalay na
- **Lab:** Sob Pod `Running` hole app.yaml apply koro, `get applications` e `Synced` ar `Healthy` asha porjonto dekho. Tarpor `09-argocd` branch e ci.yml theke deploy job ar deploy.yml muche notun `on` ar bump job bosao, main e merge koro. bump job `k8s/kustomization.yaml` e notun SHA likhe commit kore, ar koyek minute er moddhe Argo CD notun Pod chalay (Argo CD koyek minute porpor Git dekhe; tara thakle UI te Refresh). Sheshe runner shorao: Settings, Actions, Runners, Remove, ar PC te runner er folder muche felo. UI dekhte chaile `kubectl -n argocd port-forward svc/argocd-server 8080:443`, tarpor `https://localhost:8080`, user `admin`.
- **Bhango:** Hate `kubectl --context minikube -n counter scale deployment/counter --replicas=5` dao, koyek second por `get deploy`: abar 2. Git e ja lekha, Argo CD tai feray. Ekhon theke bodol shudhu Git diye.
- **Note:** UI r password (PowerShell): `[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String((kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath="{.data.password}")))`. `unable to authenticate` ele deploy key GitHub e jog hoyni ba url bhul. `GITHUB_TOKEN` diye kora push notun workflow run chalay na, tai bump er commit e CI abar ghore na. `paths-ignore` er karone shudhu `k8s/` bodlano commit eo notun image hoy na: Lesson 10 e kaje lagbe. main e ruleset thakle bot er push atke jay; boro dole tai manifest alada config repo te rakhe. Argo CD install, sync ar selfHeal ekta public repo diye minikube e chaliye dekha; deploy key diye tomar repo pora ar bump job chaliye dekha hoyni.
- **Pass:** Runner chara, shudhu push kore, minikube e notun commit er Pod ante paro, ar hate kora bodol Argo CD keno feray bojhate paro
- **Docs:** [Argo CD: getting started](https://argo-cd.readthedocs.io/en/stable/getting_started/), [Automated sync](https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/), [Private repositories](https://argo-cd.readthedocs.io/en/stable/user-guide/private-repositories/), [Deploy keys](https://docs.github.com/en/authentication/connecting-to-github-with-ssh/managing-deploy-keys)

File `argocd/app.yaml`:

```
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: counter
  namespace: argocd
spec:
  project: default
  source:
    repoURL: git@github.com:yourname/counter-ci.git
    targetRevision: main
    path: k8s
  destination:
    server: https://kubernetes.default.svc
    namespace: counter
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
```

File `ci.yml er on er notun rup`:

```
on:
  pull_request:
  push:
    branches: [main]
    # A commit that only changes k8s/ needs no new image: Argo CD applies it.
    paths-ignore:
      - "k8s/**"
```

File `ci.yml e deploy job er jaygay`:

```
  bump:
    needs: [image, kind]
    if: github.event_name == 'push'
    runs-on: ubuntu-latest
    permissions:
      contents: write
    concurrency:
      group: bump
      cancel-in-progress: false
    steps:
      - uses: actions/checkout@v7
      - name: Point k8s/ at the new image
        run: |
          sed -i "s|newTag: .*|newTag: \"$GITHUB_SHA\"|" k8s/kustomization.yaml
      - name: Commit and push
        run: |
          git config user.name "github-actions[bot]"
          git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
          git commit -am "Deploy $GITHUB_SHA"
          git pull --rebase
          git push
```

```
kubectl --context minikube create namespace argocd
kubectl --context minikube apply -n argocd --server-side --force-conflicts -f https://raw.githubusercontent.com/argoproj/argo-cd/v3.6.4/manifests/install.yaml
kubectl --context minikube -n argocd get pods
# key rakho repo r baire, home folder e, jate bhuleo commit na hoy. passphrase chaile dubar Enter:
ssh-keygen -t ed25519 -f $HOME/counter-ci-deploykey -C argocd
# counter-ci-deploykey.pub er lekha jay GitHub e: Settings, Deploy keys, Add (write access chara)
kubectl --context minikube -n argocd create secret generic counter-ci-repo --from-literal=type=git --from-literal=url=git@github.com:YOURNAME/counter-ci.git --from-file=sshPrivateKey=$HOME/counter-ci-deploykey
kubectl --context minikube -n argocd label secret counter-ci-repo argocd.argoproj.io/secret-type=repository
kubectl --context minikube apply -f argocd/app.yaml
kubectl --context minikube -n argocd get applications
```

### [ ] Lesson 10: Project 2: push theke live, git revert = rollback

Branch: `10-project-2`

- **Keno:** Sob ek jaygay, nijer app e. Sheshe tomar hate thakbe emon ekta repo ja interview e khule dekhano jay: PR e test, main e image, Git diye deploy, Git diyei rollback.
- **Lab:** Nijer app (na thakle counter) niye puro poth ta dar korao. Nicher sob gulo hole tick dao.
  - [ ] PR e test, build ar kind e smoke test
  - [ ] main e image push, tag puro commit SHA
  - [ ] Bump job `k8s/` e notun tag lekhe, Argo CD nije deploy kore
  - [ ] Self-hosted runner nei (GitHub er Runners page khali)
  - [ ] Repo te kono secret ba token nei, deploy key shudhu porar
  - [ ] Repo public, README te pipeline er chobi ar badge
- **Bhango:** `app.py` er uttore `{n} hits` ke `{n} visits` koro (test eta dhore na) ar merge koro. Koyek minute por `kubectl -n counter port-forward svc/counter 8000:8000` chaliye arek terminal e `curl.exe localhost:8000`: shesh shobdo ekhon `visits`. Dhoro etai kharap release. Druto fera: shesh bump commit `git revert` kore push koro. Shudhu `k8s/` bodlay, tai CI chole na, ar Argo CD ager SHA te fere. Tarpor thik kore egoo: `app.py` er commit tao revert koro, CI notun image baniye abar bump kore.
- **Note:** Rollback e kubectl laglo na: Git er itihash i deploy er itihash. Repo public korar age dekho runner shorano hoyeche ar kono token commit hoyni. Ei lesson GitHub e chaliye dekha hoyni.
- **Pass:** kubectl chara, shudhu git diye, kharap release theke ager version e firte paro
- **Docs:** [Argo CD: best practices](https://argo-cd.readthedocs.io/en/stable/user-guide/best_practices/), [git revert](https://git-scm.com/docs/git-revert)

File `.github/workflows/ci.yml (shesh rup)`:

```
name: ci

on:
  pull_request:
  push:
    branches: [main]
    # A commit that only changes k8s/ needs no new image: Argo CD applies it.
    paths-ignore:
      - "k8s/**"

permissions:
  contents: read

env:
  # Lowercase only. Put your own GitHub username here.
  IMAGE: ghcr.io/yourname/counter-ci

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-python@v7
        with:
          python-version: "3.13"
          cache: pip
      - run: pip install -r requirements.txt pytest
      - run: pytest -v

  image:
    needs: test
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write
    steps:
      - id: meta
        uses: docker/metadata-action@v6
        with:
          images: ${{ env.IMAGE }}
          tags: type=sha,format=long,prefix=
      - if: github.event_name == 'push'
        uses: docker/login-action@v4
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: docker/setup-buildx-action@v4
      - uses: docker/build-push-action@v7
        with:
          push: ${{ github.event_name == 'push' }}
          tags: ${{ steps.meta.outputs.tags }}
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

  kind:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - run: docker build -t counter:ci .
      - uses: helm/kind-action@v1
        with:
          cluster_name: ci
      - run: kind load docker-image counter:ci --name ci
      - name: Use the image built above (only in this CI copy)
        run: |
          sed -i -e 's|newName: .*|newName: counter|' -e 's|newTag: .*|newTag: ci|' k8s/kustomization.yaml
      - run: kubectl apply -k k8s/
      - run: kubectl -n counter rollout status deployment/redis --timeout=120s
      - run: kubectl -n counter rollout status deployment/counter --timeout=120s
      - name: Smoke test through the Service
        run: kubectl -n counter exec deploy/counter -- python -c "import urllib.request; print(urllib.request.urlopen('http://counter:8000').read().decode())"
      - name: What went wrong
        if: failure()
        run: kubectl -n counter get pods,events

  bump:
    needs: [image, kind]
    if: github.event_name == 'push'
    runs-on: ubuntu-latest
    permissions:
      contents: write
    concurrency:
      group: bump
      cancel-in-progress: false
    steps:
      - uses: actions/checkout@v7
      - name: Point k8s/ at the new image
        run: |
          sed -i "s|newTag: .*|newTag: \"$GITHUB_SHA\"|" k8s/kustomization.yaml
      - name: Commit and push
        run: |
          git config user.name "github-actions[bot]"
          git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
          git commit -am "Deploy $GITHUB_SHA"
          git pull --rebase
          git push
```

```
# kharap release theke druto fera: shesh bump commit ("Deploy ...") ulte dao
git switch main
git pull
git log --oneline -5
git revert --no-edit BUMP_COMMIT
git push
kubectl --context minikube -n argocd get applications
kubectl --context minikube -n counter get deploy counter -o wide
```

## Er por (dorkar hole)

- [ ] Kubernetes roadmap: Lesson 38 (GitOps) ar 40 (Capstone) ([shekho](../k8s/roadmap.html))
- [ ] Alada config repo: app ar manifest alada, boro doler GitOps ([shekho](https://argo-cd.readthedocs.io/en/stable/user-guide/best_practices/))
- [ ] Argo CD Image Updater: bump job chara notun tag dhora ([shekho](https://argocd-image-updater.readthedocs.io/en/stable/))
- [ ] Reusable workflow ar composite action: ekoi kaj onek repo te ([shekho](https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows))
- [ ] OIDC: chabi na rekhe cloud e (AWS, GCP, Azure) deploy ([shekho](https://docs.github.com/en/actions/concepts/security/openid-connect))
- [ ] Image scan: CI te Trivy diye durbolota khoja ([shekho](https://github.com/aquasecurity/trivy-action))
- [ ] Helm chart ar chart-testing ([shekho](https://github.com/helm/chart-testing-action))

## Shob shomoy kaje lagbe

- [GitHub Actions docs](https://docs.github.com/en/actions)
- [Workflow syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax)
- [Contexts](https://docs.github.com/en/actions/reference/workflows-and-actions/contexts)
- [Secure use reference](https://docs.github.com/en/actions/reference/security/secure-use)
- [actionlint playground: browser e workflow porikkha](https://rhysd.github.io/actionlint/)
- [Argo CD docs](https://argo-cd.readthedocs.io/en/stable/)
