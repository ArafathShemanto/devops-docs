# Kubernetes রোডম্যাপ

Zero theke CKA, tarpor production. Browser e dekhte `roadmap.html` kholo.

> **Amar tier (2026-12-10, office DevOps er jonno):** protita lesson e `Amar tier` line ache. **Must** = 1-11, 16 (10 lesson + 2 project). **Kaj e lagle** = 21, 22, 24, 26, 28, 29, 35-39. **Ekhon na** = baki gulo. Browser e `roadmap.html` e eki badge dekhabe.

## Level 0: Prostuti

### Niyom

1. Din e 1 ghonta, ek din e ek topic. Druto jaoar cheye protidin kora beshi dorkari.
2. Age command chalao, tarpor keno poro. YAML nije type koro, copy na.
3. Protita lesson er nijer folder rakho `k8s/` er bhitore: `k8s/01-pod`, `k8s/02-deployment`.
4. Protita lesson e 3 ta kaj: banao, bhango, thik koro.
5. Pass er kaj ta na dekhe parle tobei tick dao.
6. Atke gele age nije 15 minute: `kubectl get`, `describe`, `logs`, `get events`. 2 din atke thakle porer lesson dhoro, pore fire esho.

### Age ja jana lagbe

- [ ] Linux: file, permission, process, `curl`, `grep`, `systemctl`, `journalctl`
- [ ] Docker: image, container, Dockerfile, port, volume ([Docker recap](../docker/roadmap.html), [shekho](https://docs.docker.com/get-started/))
- [ ] YAML: list, map, indentation ([YAML porte shekho](documentation/level-0/yaml.html), [aro](https://learnxinyminutes.com/yaml/))
- [ ] Network: IP, CIDR, port, DNS, HTTP ([shekho](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Overview))

### Setup

- [ ] Docker Desktop (Windows, Mac) ba Docker Engine (Linux) chalu
- [ ] `kubectl` install ([shekho](https://kubernetes.io/docs/tasks/tools/))
- [ ] minikube install (v1.39 ba notun: Lesson 16 er `traefik` addon er jonno lage), tarpor `minikube start` ([shekho](https://minikube.sigs.k8s.io/docs/start/))
- [ ] `kubectl get nodes` e `Ready` dekhay
- [ ] `kubectl version`: client ar server er majhe 1 minor version er beshi farak nai

### Age kichu shikhecho?

Docs na dekhe 5 tai parle Lesson 4 theke shuru koro.

- [ ] Deployment er YAML nije likhte paro
- [ ] Pod delete korle keno abar ashe bolte paro
- [ ] `kubectl rollout undo` korecho
- [ ] ClusterIP ar NodePort er farak bolte paro
- [ ] Service kivabe Pod khuje pay bolte paro

### Kon cluster kokhon

Sadharon (beshir bhag lesson):

```
minikube start
```

lab: ek node + Calico (Ingress, NetworkPolicy):

```
minikube start -p lab --driver=docker --cni=calico --memory=4096 --cpus=2
```

multi: duita node (Pod network, scheduling):

```
minikube start -p multi --nodes 2 --cni=calico
```

Ek shathe ekta cluster chalao, RAM bachbe:

```
minikube stop -p lab
kubectl config use-context minikube
```

Protita lesson er shuru te dekho kon cluster e acho. `minikube addons` ar `minikube ssh` e `-p` na dile default `minikube` cluster e chole:

```
kubectl config current-context
minikube profile list
```

## Level 1: Core (Week 1-2)

### [ ] Lesson 1: Architecture + Pod

Folder: `01-pod`

- **Amar tier:** **Must**
- **Keno:** Kubernetes e container shorashori chole na, Pod er bhitore chole. Baki sob kichu Pod er upor dariye.
- **Topic:** API server, etcd, scheduler, controller manager, kubelet, kube-proxy, Pod, `kubectl` basic, `kubectl explain`
- **Lab:** Browser e `http://localhost:8080` kholo. Tarpor Pod ta delete koro, ar `pod.yaml` ebar na dekhe nije likhe apply koro: field mone na thakle `kubectl explain` dekho.
- **Bhango:** `kubectl exec web -- kill 1` diye RESTARTS dekho. Tarpor `kubectl delete pod web`. Sheshe `kubectl run bad --image=nginx:bhul` dao, `kubectl describe pod bad` er Events poro.
- **Pass:** Container restart ar Pod delete er farak bojhate paro
- **Docs:** [Components](https://kubernetes.io/docs/concepts/overview/components/), [Pod](https://kubernetes.io/docs/concepts/workloads/pods/)
- **Notes:** [Architecture](notes/00-k8s-architecture.html#control-plane), [Pod er bhitor](notes/00-k8s-architecture.html#pod), [etcd](notes/00-k8s-architecture.html#etcd), [kubelet](notes/01-k8s-node-components.html#kubelet)

```
kubectl get nodes
kubectl get pods -A
kubectl apply -f pod.yaml
kubectl get pod web -o wide
kubectl describe pod web
kubectl logs web
kubectl explain pod.spec.containers
kubectl port-forward pod/web 8080:80
```

### [ ] Lesson 2: Deployment

Folder: `02-deployment`

- **Amar tier:** **Must**
- **Keno:** Ekta Pod more gele keu ferot ane na. Deployment shob shomoy thik koyta Pod chalay, ar downtime chara version bodlay.
- **Topic:** Label, selector, ReplicaSet, Deployment, scale, rolling update, rollback
- **Lab:** `deployment.yaml` nije type kore banao. Tarpor `replicas: 5` kore abar apply koro, `kubectl get pods` e 5 ta Pod dekho.
- **Bhango:** Ekta Pod delete koro, ki hoy dekho. File e image `nginx:bhul` diye apply koro, rollout atke jabe, `undo` diye ferao, tarpor file tao thik koro. Sheshe shudhu template er label `app: webb` kore apply dao, error poro.
- **Note:** Nije YAML likhte atke gele `kubectl create deployment web --image=nginx:1.29-alpine --dry-run=client -o yaml` diye kathamo nao, tarpor nije bodlao. CKA te eibhabei druto YAML banano hoy. Druto test e `kubectl set image deployment/web nginx=nginx:1.28-alpine` o chole, kintu tate file ar cluster alada hoye jay.
- **Pass:** Pod delete korle keno abar ashe, ReplicaSet er kaj shoho bojhate paro
- **Docs:** [Deployment](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/)
- **Notes:** [Controller pattern](notes/03-k8s-workloads.html#loop), [Rollout](notes/03-k8s-workloads.html#rollout), [Incident 9: kharap deploy](notes/06-k8s-incidents.html#inc-9)

```
kubectl apply -f deployment.yaml
kubectl rollout status deployment/web
kubectl get deploy,rs,pods
# deployment.yaml e image nginx:1.28-alpine koro, tarpor:
kubectl apply -f deployment.yaml
kubectl rollout history deployment/web
kubectl rollout undo deployment/web
```

### [ ] Lesson 3: Service + DNS

Folder: `03-service`

- **Amar tier:** **Must**
- **Keno:** Pod notun holei IP bodlay. Service ekta sthir naam ar IP dey, pichone Pod bodlaleo.
- **Topic:** ClusterIP, NodePort, LoadBalancer, EndpointSlice, cluster DNS
- **Lab:** `service.yaml` ar `service-nodeport.yaml` nije likhe apply koro. `client` Pod theke naam diye dako, ar browser e NodePort er URL kholo.
- **Bhango:** `service.yaml` e selector `app: webb` kore apply koro, endpoint khali hobe. `app: web` firiye abar apply koro.
- **Pass:** Pod er IP diye na deke Service lage keno, ar Service Pod khuje pay kivabe, bojhate paro
- **Docs:** [Service](https://kubernetes.io/docs/concepts/services-networking/service/), [DNS](https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/)
- **Notes:** [Service + CoreDNS](notes/04-k8s-networking.html#l2), [Incident 1: Pod Running, site bondho](notes/06-k8s-incidents.html#inc-1)

```
kubectl apply -f service.yaml
kubectl get svc web
kubectl get endpointslices -l kubernetes.io/service-name=web
kubectl run client --image=busybox:1.36 -- sleep 1d
kubectl exec client -- wget -qO- -T 3 http://web
kubectl apply -f service-nodeport.yaml
minikube service web-np --url
```

### [ ] Lesson 4: Namespace + context

Folder: `04-namespace`

- **Amar tier:** **Must**
- **Keno:** Ek cluster e dev ar prod alada rakhte, ar bhul cluster e command na chalate.
- **Topic:** Namespace, `-n`, kubeconfig, context, onno namespace er DNS naam
- **Lab:** `dev.yaml` copy kore `staging.yaml` banao: tin jaygay `dev` bodle `staging`, ar `replicas: 2`. Duitai apply koro, `kubectl get deploy -n dev` ar `-n staging` e replica shongkha milao.
- **Bhango:** `client` theke shudhu `http://web` dako, kon namespace er web uttor dey dekho.
- **Pass:** Ekhon kon cluster ar namespace e acho, ek command e bolte paro
- **Docs:** [Namespace](https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/)

```
kubectl apply -f dev.yaml
kubectl get deploy,svc,pods -n dev
kubectl exec client -- wget -qO- -T 3 http://web.dev.svc.cluster.local
kubectl config get-contexts
kubectl config set-context --current --namespace=dev
kubectl config set-context --current --namespace=default
```

### [ ] Lesson 5: ConfigMap + Secret

Folder: `05-config`

- **Amar tier:** **Must**
- **Keno:** Config image er bhitore thakle protita poribesh er jonno alada image lage. Baire thakle ek image sobkhane chole.
- **Topic:** env hishebe, file hishebe mount, Secret base64 (eta encryption na)
- **Lab:** Eki ConfigMap ebar volume hishebe `/etc/app` e mount koro: container e `volumeMounts`, Pod e `volumes`. `kubectl exec deploy/web -- cat /etc/app/MODE` e `dev` ele holo.
- **Bhango:** `configmap.yaml` e `MODE: prod` kore apply koro: env bodlay na, volume er file ek minute er moto pore bodlay. Bhul naam diye `CreateContainerConfigError` dekho. Purono Pod gulo keno tokhono cholche, bhabo.
- **Pass:** env ar volume mount er update er farak bolte paro
- **Docs:** [ConfigMap](https://kubernetes.io/docs/concepts/configuration/configmap/), [Secret](https://kubernetes.io/docs/concepts/configuration/secret/)

```
kubectl apply -f configmap.yaml -f secret.yaml
kubectl apply -f deployment.yaml
kubectl rollout status deployment/web
kubectl exec deploy/web -- printenv MODE DB_PASSWORD
kubectl get secret db-secret -o yaml
```

### [ ] Lesson 6: Project 1: web + Redis

Folder: `06-project-1`

- **Amar tier:** **Must**
- **Keno:** Level 1 er sob kichu ek jaygay.
- **Lab:** Docker roadmap er counter app (Lesson 2 er `app.py`, `requirements.txt`, `Dockerfile`) minikube e chalao: Redis ar counter er duita Deployment, duita Service, ekta ConfigMap (`APP_NAME`, `REDIS_HOST`), sob `counter` Namespace e. Sob YAML ek folder e rakho. Ei app e password nei, tai Secret lagbe na.
- **Bhango:** Namespace ta delete koro, tarpor `kubectl apply -f .` diye ferao. Gona abar 1 theke shuru hoy keno? (uttor Lesson 7 e)
- **Note:** Namespace er file er naam `00-namespace.yaml` dao, jate `kubectl apply -f .` e Namespace age toiri hoy.
- **Pass:** `kubectl apply -f .` diye sob abar dar korate paro
- **Docs:** [Guestbook + Redis](https://kubernetes.io/docs/tutorials/stateless-application/guestbook/)

```
cd app
minikube image build -t counter:v1 .
cd ../k8s
kubectl apply -f .
kubectl get pods -n counter
kubectl port-forward -n counter svc/counter 8000:8000
```

## Level 2: Real app (Week 3-4)

### [ ] Lesson 7: Storage: PV + PVC

Folder: `07-storage`

- **Amar tier:** **Must**
- **Keno:** Container er file Pod er shathe more jay. Database er data Pod er baire rakhte hoy.
- **Topic:** emptyDir, PV, PVC, StorageClass, dynamic provisioning, access mode, reclaim policy
- **Lab:** `data` naam e 1Gi er PVC likho, Pod e `/data` te mount koro, file likho, Pod delete koro, file ache kina dekho. Tarpor Lesson 6 er Redis ke PVC dao, Redis er Pod delete koreo gona thake kina dekho.
- **Bhango:** `storageClassName: fast` diye notun PVC banao (emon class nei), `Pending` thakbe. `kubectl describe pvc` er Events e karon poro.
- **Pass:** PVC `Pending` hole karon khuje ber korte paro
- **Docs:** [Persistent Volume](https://kubernetes.io/docs/concepts/storage/persistent-volumes/), [StorageClass](https://kubernetes.io/docs/concepts/storage/storage-classes/)
- **Notes:** [Incident 4: database faka](notes/06-k8s-incidents.html#inc-4)

```
kubectl get storageclass
kubectl apply -f pvc.yaml -f pod.yaml
kubectl get pvc,pv
kubectl describe pvc data
kubectl exec app -- sh -c 'echo hello > /data/note.txt'
kubectl delete pod app
kubectl apply -f pod.yaml
kubectl wait --for=condition=Ready pod/app
kubectl exec app -- cat /data/note.txt
```

### [ ] Lesson 8: Probes

Folder: `08-probes`

- **Amar tier:** **Must**
- **Keno:** Container chalu mane app toiri na. Probe diye Kubernetes bojhe kokhon traffic dibe, kokhon restart korbe.
- **Topic:** startupProbe, readinessProbe, livenessProbe
- **Lab:** nginx Deployment e tin ta probe ar `preStop` (`sleep 5`) likho. Rolling restart er shomoy `client` theke loop e request pathao: ekbar `preStop` chara, ekbar shoho. FAIL gune dekho.
- **Bhango:** Liveness er path bhul dao: rollout sofol bole, kintu Pod 30 second porpor restart hoy. Readiness bhul dao: notun Pod `0/1` e atke thake, rollout egoy na, purono Pod cholte thake. `rollout undo` diye ferao.
- **Pass:** Kon probe fail korle ki hoy, na dekhe bolte paro
- **Docs:** [Probe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/)
- **Notes:** [Tin probe er table](notes/01-k8s-node-components.html#kubelet), [Incident 2: deploy er shomoy error](notes/06-k8s-incidents.html#inc-2)

```
kubectl apply -f deployment.yaml -f service.yaml
kubectl describe pod -l app=web
kubectl exec client -- sh -c 'while true; do wget -qO- -T 1 http://web > /dev/null && echo ok || echo FAIL; sleep 0.5; done'
# onno terminal e
kubectl rollout restart deployment/web
kubectl get pods -l app=web -w
```

### [ ] Lesson 9: Requests + limits

Folder: `09-resources`

- **Amar tier:** **Must**
- **Keno:** Na dile ek app puro node er RAM kheye onno app mere felte pare.
- **Topic:** requests, limits, QoS class, OOMKilled, exit code 137, CPU throttling
- **Lab:** Ekta Deployment e requests ar limits likho, `kubectl describe pod` e QoS class dekho (`Burstable`). Requests ke limits er shoman koro, QoS hobe `Guaranteed`.
- **Bhango:** `polinux/stress` image e memory limit `100Mi` dao, `stress --vm 1 --vm-bytes 250M --vm-hang 1` chalao, `OOMKilled` nije dekho. Log e kichu thake na, karon thake `describe` er `Last State` e (`Exit Code: 137`).
- **Pass:** Log e kichu na thakleo OOMKilled dhorte paro
- **Docs:** [Resource](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/), [Memory limit](https://kubernetes.io/docs/tasks/configure-pod-container/assign-memory-resource/)
- **Notes:** [Incident 3: Pod bar bar more](notes/06-k8s-incidents.html#inc-3)

```
kubectl apply -f deployment.yaml
kubectl describe pod -l app=web
minikube addons enable metrics-server
kubectl top nodes
kubectl top pods
kubectl apply -f stress.yaml
kubectl describe pod stress
```

### [ ] Lesson 10: Troubleshooting

Folder: `10-troubleshooting`

- **Amar tier:** **Must**
- **Keno:** CKA er 30% etai, ar chakri te protidin lage.
- **Topic:** `get`, `describe`, `logs --previous`, `exec`, `get events`, `kubectl debug`
- **Lab:** Nicher protita error nije banao, tarpor thik koro. Thik kora mane file thik kore abar apply, `kubectl edit` na.
  - [ ] ImagePullBackOff
  - [ ] CrashLoopBackOff
  - [ ] Pending Pod
  - [ ] OOMKilled
  - [ ] Service e endpoint nai
  - [ ] PVC Pending
  - [ ] Readiness fail
  - [ ] Bhul ConfigMap ba Secret naam
- **Pass:** Protita 10 minute er moddhe
- **Docs:** [App debug](https://kubernetes.io/docs/tasks/debug/debug-application/)

```
kubectl apply -f broken.yaml
kubectl get pods
kubectl describe pod bad-image
kubectl logs crash --previous
kubectl describe pod too-big
kubectl get events --sort-by=.lastTimestamp
```

### [ ] Lesson 11: Project 2: frontend + backend + database

Folder: `11-project-2`

- **Amar tier:** **Must**
- **Keno:** Asol app er moto tin layer.
- **Lab:** Frontend, backend ar Postgres (ek replica, PVC shoho), sob `project-2` Namespace e. Probe, requests, limits, ConfigMap, Secret sob lagao. Nijer app na thakle docs er choto visits app nao.
- **Bhango:** Database er Pod delete koro, tarpor `curl`: shongkha ager jayga theke cholbe.
- **Note:** `postgres:18` image e PVC `/var/lib/postgresql` e mount koro, `/var/lib/postgresql/data` e na. Version 18 theke path bodleche, purono tutorial e bhul path.
- **Pass:** Database er Pod delete korleo data thake, ar frontend ba backend er rolling update e request fail hoy na
- **Docs:** [Postgres image](https://hub.docker.com/_/postgres)

```
cd backend
minikube image build -t backend:v1 .
cd ../frontend
minikube image build -t frontend:v1 .
cd ../k8s
kubectl apply -f .
kubectl get pods,pvc -n project-2
kubectl port-forward -n project-2 svc/frontend 8080:80
```

## Level 3: Networking (Week 5-7)

### [ ] Lesson 12: Nije hate Pod network

Folder: `12-netns`

- **Amar tier:** Ekhon na
- **Keno:** CNI plugin ja kore, seta ekbar hate korle Calico, Flannel, Cilium sob shohoj lage.
- **Topic:** network namespace, veth pair, bridge, pause container
- **Bhango:** `ip link set va-br down` dao, ping bondho hobe. `up` diye ferao.
- **Pass:** Duita namespace er moddhe packet kon pothe jay, eke dekhate paro
- **Notes:** [Pod-to-Pod + CNI](notes/04-k8s-networking.html#l1)

```
docker run --rm -it --privileged alpine:3.22 sh
# ekhon container er bhitore
apk add --no-cache iproute2
ip netns add a
ip netns add b
ip link add br0 type bridge
ip link set br0 up
ip link add va type veth peer name va-br
ip link add vb type veth peer name vb-br
ip link set va netns a
ip link set vb netns b
ip link set va-br master br0
ip link set vb-br master br0
ip link set va-br up
ip link set vb-br up
ip -n a addr add 10.10.0.2/24 dev va
ip -n b addr add 10.10.0.3/24 dev vb
ip -n a link set va up
ip -n b link set vb up
ip netns exec a ping -c 3 10.10.0.3
```

### [ ] Lesson 13: Pod-to-Pod + CNI

Folder: `13-cni`

- **Amar tier:** Ekhon na
- **Keno:** Alada node er Pod shorashori IP te kotha bole. Ei kaj CNI kore.
- **Topic:** Pod CIDR, overlay (VXLAN), routing (BGP), MTU
- **Lab:** Lesson 2 er `deployment.yaml` e `replicas: 4` kore apply koro, jate dui node ei Pod pore. Tarpor alada node er duita Pod bachho, ekta theke onnotar IP te `wget` koro.
- **Bhango:** `ip route` e kon Pod IP range kon node er dike jay, `kubectl get pods -o wide` er shathe milao.
- **Pass:** Node 1 er Pod theke node 2 er Pod e packet er poth bojhate paro
- **Docs:** [Cluster networking](https://kubernetes.io/docs/concepts/cluster-administration/networking/), [Network plugin](https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/network-plugins/)
- **Notes:** [Pod-to-Pod + CNI](notes/04-k8s-networking.html#l1)

```
minikube start -p multi --nodes 2 --cni=calico
kubectl get nodes -o wide
kubectl apply -f deployment.yaml
kubectl get pods -o wide
kubectl get ippools.crd.projectcalico.org -o yaml
minikube ssh -p multi -- ip route
# kaj sheshe, RAM bachate
minikube stop -p multi
kubectl config use-context minikube
```

### [ ] Lesson 14: CoreDNS

Folder: `14-coredns`

- **Amar tier:** Ekhon na
- **Keno:** Network er onek shomossha asole DNS er shomossha.
- **Topic:** kube-dns Service, Corefile, `/etc/resolv.conf`, search domain
- **Bhango:** `kubectl scale deployment coredns -n kube-system --replicas=0` dao: naam diye hobe na, IP diye hobe. `--replicas=1` diye ferao.
- **Pass:** Shomossha DNS er na network er, 2 command e alada korte paro
- **Docs:** [DNS debug](https://kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/)
- **Notes:** [CoreDNS](notes/04-k8s-networking.html#l2), [Addons](notes/01-k8s-node-components.html#addons)

```
kubectl get pods -n kube-system -l k8s-app=kube-dns
kubectl get configmap coredns -n kube-system -o yaml
kubectl run client --image=busybox:1.36 -- sleep 1d
kubectl exec client -- cat /etc/resolv.conf
kubectl exec client -- nslookup kubernetes.default.svc.cluster.local
```

### [ ] Lesson 15: kube-proxy + iptables

Folder: `15-kube-proxy`

- **Amar tier:** Ekhon na
- **Keno:** ClusterIP kono machine e boshano nai. Packet tahole kothay jay, seta ekhane bojha jay.
- **Topic:** DNAT, conntrack, iptables, nftables mode
- **Lab:** Lesson 2-3 er `web` na thakle abar banao. ClusterIP theke KUBE-SVC, tarpor KUBE-SEP, tarpor Pod IP porjonto rule dhore dhore jao.
- **Bhango:** Replica 3 theke 1 koro, rule koyta komlo dekho (`grep -c` e 11 theke 5).
- **Pass:** Ekta Service er packet iptables rule e trace korte paro
- **Docs:** [Virtual IP](https://kubernetes.io/docs/reference/networking/virtual-ips/)
- **Notes:** [kube-proxy](notes/01-k8s-node-components.html#kube-proxy)

```
kubectl config use-context minikube
kubectl get deployment web
kubectl get svc web
minikube ssh -- "sudo iptables-save -t nat | grep default/web"
```

### [ ] Lesson 16: Ingress + TLS

Folder: `16-ingress`

- **Amar tier:** **Must**
- **Keno:** Protita Service er jonno alada LoadBalancer na niye ek dorja diye sob app khola.
- **Topic:** Ingress, Ingress controller, host ar path rule, TLS Secret
- **Lab:** `/api` ar `/web` duita Service e pathao, `ingressClassName: traefik` diye. Tarpor `openssl` diye `shop.local` er self-signed cert banao, `kubectl create secret tls` diye Secret koro, Ingress er `tls` e dao.
- **Bhango:** Backend port bhul dao, 404 dekho, controller er log e asol karon khojo (`service port not found`).
- **Note:** `traefik` addon minikube v1.39 theke ache. `ingress-nginx` 2026 er March e retire, purono tutorial e dekhle bebohar koro na.
- **Pass:** 404, 502 ar 503 er shombhabbo karon alada kore bolte paro
- **Docs:** [Ingress](https://kubernetes.io/docs/concepts/services-networking/ingress/)
- **Notes:** [Ingress](notes/04-k8s-networking.html#l3), [Incident 5: domain e khole na](notes/06-k8s-incidents.html#inc-5)

```
minikube start -p lab --driver=docker --cni=calico --memory=4096 --cpus=2
minikube addons enable traefik -p lab
kubectl get ingressclass
kubectl apply -f apps.yaml -f ingress.yaml
kubectl port-forward -n kube-system svc/traefik 8088:80 8443:443
# onno terminal e, Windows PowerShell e curl er jaygay curl.exe
curl -i -H "Host: shop.local" http://localhost:8088/api
curl -ik --resolve shop.local:8443:127.0.0.1 https://shop.local:8443/api
```

### [ ] Lesson 17: Gateway API

Folder: `17-gateway`

- **Amar tier:** Ekhon na
- **Keno:** Ingress er notun uttorshuri. CKA te ache.
- **Topic:** GatewayClass, Gateway, HTTPRoute
- **Lab:** Envoy Gateway boshao (install file e Gateway API er CRD o ache). Lesson 16 er Ingress ta (`shop.local`, `/api` ar `/web`, TLS shoho) Gateway ar HTTPRoute diye koro.
- **Bhango:** HTTPRoute er `parentRefs` e `name: egg` dao: status puronoi thake (`Observed Generation` pichiye), Gateway er `Attached Routes` hoy 0. `backendRefs` bhul dile status nijei bole `BackendNotFound`.
- **Pass:** Gateway ar HTTPRoute ke likhe (infra team na app team), bojhate paro
- **Docs:** [Gateway API](https://kubernetes.io/docs/concepts/services-networking/gateway/), [Project site](https://gateway-api.sigs.k8s.io/)

```
kubectl apply --server-side -f https://github.com/envoyproxy/gateway/releases/download/v1.10.0/install.yaml
kubectl wait --timeout=5m -n envoy-gateway-system deployment/envoy-gateway --for=condition=Available
kubectl api-resources --api-group=gateway.networking.k8s.io
kubectl apply -f gateway.yaml -f httproute.yaml
kubectl get gatewayclass,gateway,httproute
kubectl get svc -n envoy-gateway-system -l gateway.envoyproxy.io/owning-gateway-name=eg
# Service er naam nijer output theke
kubectl port-forward -n envoy-gateway-system svc/envoy-default-eg-e41e7b31 8089:80 8444:443
```

### [ ] Lesson 18: NetworkPolicy

Folder: `18-netpol`

- **Amar tier:** Ekhon na
- **Keno:** Default e shob Pod shob Pod er shathe kotha bolte pare. Ek Pod hack hole database o khola.
- **Topic:** default deny, ingress, egress, podSelector, namespaceSelector, DNS er egress
- **Lab:** Lab cluster e Project 2 chalao (namespace `project-2`). Prothome default deny, tarpor DNS khulo, tarpor shudhu backend ke database er port e dhukte dao, ar frontend ke backend e.
- **Bhango:** `allow-dns.yaml` muche dao: app 500 dey, backend er log e `failed to resolve host`.
- **Note:** CNI policy na manle YAML apply hobe kintu kichu block hobe na. Tai Calico shoho `lab` cluster lage.
- **Pass:** Frontend theke database block, backend theke khola, `nc` diye proman koro
- **Docs:** [NetworkPolicy](https://kubernetes.io/docs/concepts/services-networking/network-policies/)
- **Notes:** [NetworkPolicy](notes/04-k8s-networking.html#l4), [Incident 6: ek Pod hack](notes/06-k8s-incidents.html#inc-6)

```
minikube start -p lab
kubectl config current-context
kubectl get networkpolicy -n project-2
kubectl apply -f default-deny.yaml
kubectl apply -f allow-dns.yaml
kubectl apply -f backend-to-db.yaml -f frontend-to-backend.yaml
kubectl exec -n project-2 deploy/frontend -- nc -zv -w 2 postgres 5432
```

### [ ] Lesson 19: Calico vs Cilium

Folder: `19-cni-compare`

- **Amar tier:** Ekhon na
- **Keno:** Production e CNI bachai korte hoy, ar eBPF ekhon khub cholche.
- **Topic:** Calico, Flannel, Cilium, eBPF, Hubble
- **Lab:** Cilium er guide dhore Hubble chalu koro, Pod er traffic dekho.
- **Pass:** Kon CNI NetworkPolicy mane, kon ta mane na, ar keno bolte paro
- **Docs:** [Cilium](https://docs.cilium.io/en/stable/), [Hubble](https://docs.cilium.io/en/stable/observability/hubble/)

```
minikube start -p cilium --cni=cilium
kubectl get pods -n kube-system -l k8s-app=cilium
# kaj sheshe
minikube delete -p cilium
```

### [ ] Lesson 20: Project 3: network bhango ar thik koro

Folder: `20-net-debug`

- **Amar tier:** Ekhon na
- **Keno:** Networking level er final test.
- **Lab:** Project 2 ke `lab` cluster e chalao (NetworkPolicy er jonno Calico lage), tarpor eigula ek ek kore bhango. Onno keu bhangle aro bhalo.
  - [ ] Service selector bhul
  - [ ] targetPort bhul
  - [ ] CoreDNS bondho
  - [ ] NetworkPolicy te DNS block
  - [ ] Ingress er host bhul
- **Pass:** Ki bhanga hoyeche na jeneo protita 15 minute e ber korte paro

## Level 4: Workload + scaling (Week 8-9)

### [ ] Lesson 21: StatefulSet

Folder: `21-statefulset`

- **Amar tier:** Kaj e lagle
- **Keno:** Database er protita Pod er nijer naam ar nijer disk lage.
- **Topic:** Sthir naam, headless Service, volumeClaimTemplates, ordered start
- **Lab:** 3 replica er StatefulSet banao, Pod er naam ar PVC dekho. Tarpor `kubectl scale` diye replicas 1 koro: `web-2` age jay, tin ta PVC i theke jay.
- **Bhango:** Namer sheshe `-1` wala Pod ta delete koro: eki naam, eki PVC (`www-web-1`) ar purono lekha niye ferot ashe, shudhu IP bodlay.
- **Pass:** Database e Deployment na diye StatefulSet keno, bojhate paro
- **Docs:** [StatefulSet](https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/)
- **Notes:** [StatefulSet](notes/03-k8s-workloads.html#statefulset)

```
# ek terminal e
kubectl get pods -l app=web -w
# onno terminal e
kubectl apply -f service.yaml -f statefulset.yaml
kubectl rollout status statefulset/web
kubectl get statefulset,pods,pvc
kubectl run client --image=busybox:1.36 -- sleep 1d
kubectl exec client -- nslookup web
kubectl exec client -- ping -c 1 web-0.web
kubectl exec web-0 -- sh -c 'hostname > /usr/share/nginx/html/index.html'
kubectl exec client -- wget -qO- http://web-0.web
kubectl delete pod web-1
kubectl describe pod web-1
kubectl scale statefulset web --replicas=1
kubectl get pods,pvc -l app=web
kubectl delete -f statefulset.yaml -f service.yaml
kubectl delete pvc -l app=web
```

### [ ] Lesson 22: DaemonSet, Job, CronJob

Folder: `22-jobs`

- **Amar tier:** Kaj e lagle
- **Keno:** Sob kaj shob shomoy chole na. Kichu protita node e, kichu ekbar, kichu protidin.
- **Topic:** DaemonSet, Job, backoffLimit, CronJob, concurrencyPolicy
- **Lab:** CronJob er kaj `sleep 90` koro, `concurrencyPolicy` tin bhabe (`Allow`, `Forbid`, `Replace`) chaliye `kubectl get jobs -w` e dekho koyta Job ekshathe chole, konta bad pore. Job e `completions: 6`, `parallelism: 3` diye age hishab koro koto dofay shesh hobe.
- **Bhango:** Job er command `false` dao: default `backoffLimit` 6 e 7 ta Pod fail kore, birti dwigun hote hote share dosh minute er moto pore Job `Failed` (`BackoffLimitExceeded`). `backoffLimit: 1` dile 2 ta Pod ei shesh.
- **Pass:** Fail kora Job er retry control korte paro
- **Docs:** [DaemonSet](https://kubernetes.io/docs/concepts/workloads/controllers/daemonset/), [Job](https://kubernetes.io/docs/concepts/workloads/controllers/job/), [CronJob](https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/)
- **Notes:** [DaemonSet](notes/03-k8s-workloads.html#daemonset), [Job, CronJob](notes/03-k8s-workloads.html#job)

```
kubectl get daemonset -A
kubectl apply -f daemonset.yaml
kubectl get pods -l app=node-logger -o wide
kubectl logs daemonset/node-logger
kubectl apply -f job.yaml
kubectl get pods -l job-name=report
kubectl wait --for=condition=complete job/report --timeout=120s
kubectl get job report
kubectl logs job/report
kubectl apply -f cronjob.yaml
kubectl get cronjob tick
kubectl get jobs
kubectl delete -f cronjob.yaml
kubectl apply -f fail.yaml
kubectl get pods -l job-name=fail --sort-by=.metadata.creationTimestamp
kubectl get job fail
kubectl describe job fail
```

### [ ] Lesson 23: Init + sidecar container

Folder: `23-multi-container`

- **Amar tier:** Ekhon na
- **Keno:** App er age kichu kaj, ba app er pashe shohojogi container lagle.
- **Topic:** initContainers, native sidecar (`restartPolicy: Always`), shared volume, localhost
- **Lab:** `kubectl logs app -c log-reader -f` khola rekhe sidecar theke `localhost` e bhul path e request pathao. Tarpor `pod-lab.yaml` e `error.log` er jonno ditiyo sidecar jog koro: cholonto Pod e container jog hoy na, Pod muche apply korle READY `3/3`.
- **Bhango:** `db` Service chara Pod chalao: `wait-db` shesh hoy na, Pod `Init:0/2` e atke thake (sidecar o init er talikay gona hoy). `kubectl logs app -c wait-db` dekho, tarpor Service banao.
- **Pass:** Duita container ek Pod e kokhon rakhbe, kokhon rakhbe na, bolte paro
- **Docs:** [Init container](https://kubernetes.io/docs/concepts/workloads/pods/init-containers/), [Sidecar](https://kubernetes.io/docs/concepts/workloads/pods/sidecar-containers/)
- **Notes:** [Init + sidecar](notes/00-k8s-architecture.html#pod)

```
kubectl apply -f service.yaml -f pod.yaml
kubectl get pod app -w
kubectl logs app -c wait-db
kubectl exec app -c log-reader -- wget -qO- http://localhost
kubectl logs app -c log-reader
kubectl exec app -c log-reader -- ls /logs
kubectl exec app -c app -- ls /var/log/nginx
kubectl delete -f pod.yaml -f service.yaml
kubectl apply -f pod.yaml
kubectl get pod app
kubectl logs app -c wait-db
kubectl apply -f service.yaml
kubectl get pod app -w
```

### [ ] Lesson 24: HPA

Folder: `24-hpa`

- **Amar tier:** Kaj e lagle
- **Keno:** Bhir barle Pod nije barbe, komle komabe.
- **Topic:** metrics-server, HPA, target utilization, requests er shathe shomporko
- **Lab:** `hpa.yaml` na dekhe nije likho, load dao, protibar `REPLICAS` bodlanor age hishab koro HPA koyta chaibe. Tarpor `kubectl autoscale deployment hpa-web --cpu=50% --min=1 --max=5 --dry-run=client -o yaml` er shathe nijer file milao.
- **Bhango:** `deployment.yaml` theke `resources` muche apply koro: HPA dekhay `cpu: <unknown>/50%`, `describe` e `missing request for cpu`. Shurur ek minute er `<unknown>` alada, seta nijei thik hoy.
- **Note:** Je Deployment ke HPA chalay, tar file e `replicas` likho na: noile protita `kubectl apply` e Pod er shongkha file er shongkhay fire jay.
- **Pass:** HPA koyta Pod chaibe, hishab kore bolte paro
- **Docs:** [HPA](https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/)
- **Notes:** [Incident 7: traffic 10 gun](notes/06-k8s-incidents.html#inc-7)

```
kubectl config use-context minikube
minikube addons enable metrics-server
kubectl apply -f deployment.yaml -f service.yaml -f hpa.yaml
kubectl get hpa
kubectl top pod
kubectl get hpa hpa-web -w
# onno terminal e
kubectl run load --image=busybox:1.36 -- sh -c 'while true; do wget -qO- http://hpa-web > /dev/null; done'
kubectl describe hpa hpa-web
kubectl delete pod load --now
```

### [ ] Lesson 25: Scheduling + PDB

Folder: `25-scheduling`

- **Amar tier:** Ekhon na
- **Keno:** Kon Pod kon node e boshbe, ar node bondho korar shomoy app jeno na pore.
- **Topic:** nodeSelector, taint, toleration, affinity, topology spread, drain, PodDisruptionBudget
- **Lab:** File gulo nije likho. `db.yaml` theke `nodeSelector` muche dekho toleration shudhu onumoti dey, tarpor `kubectl get pdb -w` chalu rekhe `multi-m02` drain koro, ar `minAvailable: 4` dile drain keno shesh hoy na dekho.
- **Bhango:** `big.yaml` e `cpu: "100"` request dao: Pod `Pending`. `describe` er `FailedScheduling` event poro (`2 Insufficient cpu`), tarpor request komiye Pod muche abar apply koro.
- **Note:** Toleration shudhu boshar onumoti dey, oi node e pathay na. Pathate `nodeSelector` ba affinity lage.
- **Pass:** Pod `Pending` hole event pore karon bolte paro
- **Docs:** [Taint](https://kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration/), [Node assign](https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/), [PDB](https://kubernetes.io/docs/tasks/run-application/configure-pdb/)
- **Notes:** [Incident 7: drain ar PDB](notes/06-k8s-incidents.html#inc-7)

```
minikube start -p multi --nodes 2 --cni=calico
kubectl config current-context
kubectl label nodes multi-m02 team=db
kubectl taint nodes multi-m02 team=db:NoSchedule
kubectl get nodes -L team
kubectl apply -f spread.yaml
kubectl apply -f db.yaml
kubectl get pods -o wide
kubectl taint nodes multi-m02 team=db:NoSchedule-
kubectl rollout restart deployment spread
kubectl apply -f pdb.yaml
kubectl get pdb
kubectl drain multi-m02 --ignore-daemonsets --delete-emptydir-data
kubectl get pods -o wide
kubectl get events --field-selector reason=FailedScheduling
kubectl uncordon multi-m02
kubectl apply -f big.yaml
kubectl describe pod big
# kaj sheshe (multi ar lagbe na)
minikube delete -p multi
kubectl config use-context minikube
```

## Level 5: Security + extension (Week 10-11)

### [ ] Lesson 26: ServiceAccount + RBAC

Folder: `26-rbac`

- **Amar tier:** Kaj e lagle
- **Keno:** Kar ki korar permission ache, seta thik na korle ek bhul command e shob jay.
- **Topic:** ServiceAccount, Role, ClusterRole, RoleBinding
- **Lab:** Shesher duita command e prothomta `yes`, porerta `no` hobe.
- **Bhango:** RoleBinding er Role er naam bhul dao, ki permission thake dekho.
- **Note:** `dev` namespace age theke thakle AlreadyExists error bad dao.
- **Pass:** Ekta ServiceAccount shudhu Pod dekhte pare, delete pare na, `can-i` diye proman koro
- **Docs:** [RBAC](https://kubernetes.io/docs/reference/access-authn-authz/rbac/)
- **Notes:** [RBAC](notes/02-k8s-rbac.html), [403 debug](notes/02-k8s-rbac.html#debug)

```
kubectl create namespace dev
kubectl create serviceaccount viewer -n dev
kubectl create role pod-viewer -n dev --verb=get,list,watch --resource=pods
kubectl create rolebinding pod-viewer -n dev --role=pod-viewer --serviceaccount=dev:viewer
kubectl auth can-i list pods -n dev --as=system:serviceaccount:dev:viewer
kubectl auth can-i delete pods -n dev --as=system:serviceaccount:dev:viewer
```

### [ ] Lesson 27: Pod security

Folder: `27-pod-security`

- **Amar tier:** Ekhon na
- **Keno:** Container root hishebe chalale hack hole khoti beshi.
- **Topic:** SecurityContext, runAsNonRoot, readOnlyRootFilesystem, capabilities, Pod Security Admission
- **Lab:** Error ta poro, tarpor SecurityContext likhe Pod ta pass korao.
- **Note:** `nginx` image root hishebe port 80 e chole, SecurityContext dileo crash korbe. Pass korate `nginx/nginx-unprivileged` image nao (port 8080, user 101).
- **Pass:** Project 2 er backend `restricted` namespace e chole
- **Docs:** [Pod Security](https://kubernetes.io/docs/concepts/security/pod-security-standards/), [SecurityContext](https://kubernetes.io/docs/tasks/configure-pod-container/security-context/)

```
kubectl create namespace secure
kubectl label namespace secure pod-security.kubernetes.io/enforce=restricted
kubectl run bad -n secure --image=nginx:1.29-alpine
```

### [ ] Lesson 28: Kustomize

Folder: `28-kustomize`

- **Amar tier:** Kaj e lagle
- **Keno:** Dev ar prod er YAML er beshir bhag eki. Copy na kore shudhu farak tuku lekha.
- **Topic:** base, overlay, patch, `kubectl apply -k`
- **Lab:** Project 2 ke base koro, `dev` e 1 replica ar `prod` e 3 replica.
- **Pass:** Ek base theke dev ar prod chalate paro
- **Docs:** [Kustomize](https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/)

```
kubectl kustomize overlays/dev
kubectl apply -k overlays/dev
```

### [ ] Lesson 29: Helm

Folder: `29-helm`

- **Amar tier:** Kaj e lagle
- **Keno:** Onner banano app install, ar nijer app package kora.
- **Topic:** chart, values, release, upgrade, rollback
- **Lab:** Project 2 er Helm chart banao.
- **Note:** Helm alada install korte hoy.
- **Pass:** Upgrade bhul hole rollback korte paro
- **Docs:** [Helm quickstart](https://helm.sh/docs/intro/quickstart/)

```
helm create mychart
helm install demo ./mychart
helm upgrade demo ./mychart --set replicaCount=3
helm history demo
helm rollback demo 1
```

### [ ] Lesson 30: CRD + Operator

Folder: `30-operator`

- **Amar tier:** Ekhon na
- **Keno:** Backup, failover er moto kaj Operator nije kore. CKA te ache.
- **Topic:** CRD, CR, controller, reconciliation loop
- **Lab:** Nije ekta choto CRD ar CR likho. Tarpor cert-manager ba CloudNativePG install kore tar CR banao.
- **Bhango:** CRD te `minimum: 1` dao, CR e `replicas: 0` diye apply koro.
- **Pass:** CRD, CR ar controller er kaj alada kore bojhate paro
- **Docs:** [Custom resource](https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/), [Operator](https://kubernetes.io/docs/concepts/extend-kubernetes/operator/)
- **Notes:** [Operator](notes/05-k8s-operator.html#blocks), [Controller runtime](notes/07-k8s-controller-runtime.html), [Controller patterns](notes/08-k8s-controller-patterns.html), [Controller deploy](notes/09-k8s-controller-deploy.html)

```
kubectl get crd
kubectl apply -f mydatabase-crd.yaml
kubectl api-resources
kubectl explain mydatabase.spec
```

## Level 6: Cluster admin + CKA (Week 12-14)

### [ ] Lesson 31: kubeadm cluster

Folder: `31-kubeadm`

- **Amar tier:** Ekhon na
- **Keno:** minikube sob lukiye rakhe. Asol cluster nije banale bojha jay bhitore ki ache.
- **Topic:** kubeadm init, join, container runtime, CNI boshano, HA control plane
- **Lab:** Duita Linux VM e (ba Killercoda te) 1 control plane + 1 worker banao.
- **Bhango:** CNI na boshale node `NotReady` thake. Keno?
- **Pass:** Guide dekhe 1 ghontay cluster banate paro
- **Docs:** [kubeadm](https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/create-cluster-kubeadm/), [Killercoda](https://killercoda.com/)

### [ ] Lesson 32: Upgrade + etcd backup

Folder: `32-maintenance`

- **Amar tier:** Ekhon na
- **Keno:** etcd te cluster er sob data. Backup na thakle cluster sesh.
- **Topic:** cordon, drain, uncordon, kubeadm upgrade, etcdctl snapshot, etcdutl restore
- **Lab:** Cluster ek minor version upgrade koro. etcd snapshot niye ekta Deployment delete koro, tarpor restore koro.
- **Note:** Ei lab minikube e na, kubeadm cluster e koro. Upgrade er age `pkgs.k8s.io` repo notun minor version e bodlao, tarpor age `kubeadm`, pore `kubelet`. `etcdctl` ba `etcdutl` na thakle etcd er release theke nao.
- **Pass:** Restore er por delete kora Deployment ferot ashe
- **Docs:** [Upgrade](https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-upgrade/), [etcd](https://kubernetes.io/docs/tasks/administer-cluster/configure-upgrade-etcd/)
- **Notes:** [etcd](notes/00-k8s-architecture.html#etcd)

```
sudo kubeadm upgrade plan
# plan e je version dekhay seta dao
sudo kubeadm upgrade apply v1.37.x
sudo etcdctl --endpoints=https://127.0.0.1:2379 --cacert=/etc/kubernetes/pki/etcd/ca.crt --cert=/etc/kubernetes/pki/etcd/server.crt --key=/etc/kubernetes/pki/etcd/server.key snapshot save /tmp/etcd.db
sudo etcdutl snapshot restore /tmp/etcd.db --data-dir /var/lib/etcd-restore
# tarpor /etc/kubernetes/manifests/etcd.yaml e etcd-data er hostPath /var/lib/etcd-restore koro
```

### [ ] Lesson 33: Cluster troubleshooting

Folder: `33-cluster-debug`

- **Amar tier:** Ekhon na
- **Keno:** App thik, kintu node ba control plane noshto hole ki korbe.
- **Topic:** kubelet, static Pod, `journalctl -u kubelet`, `crictl`, certificate
- **Lab:** Nicher protita nije bhango, tarpor thik koro. Emon cluster e koro ja delete korleo khoti nai.
  - [ ] kubelet bondho, node NotReady
  - [ ] API server er static Pod manifest e bhul
  - [ ] Scheduler bondho, Pod Pending
  - [ ] kubeconfig e bhul server address
- **Pass:** Protita 20 minute er moddhe
- **Docs:** [Cluster debug](https://kubernetes.io/docs/tasks/debug/debug-cluster/)
- **Notes:** [kubelet bhitor theke](notes/01-k8s-node-components.html#kubelet)

### [ ] Lesson 34: CKA mock exam

Folder: `34-cka`

- **Amar tier:** Ekhon na
- **Keno:** Exam 2 ghonta, 15-20 ta hate kora kaj, pass 66%, Kubernetes v1.37 (December 2026 er tottho).
- **Topic:** Troubleshooting 30%, Cluster Architecture 25%, Services + Networking 20%, Workloads + Scheduling 15%, Storage 10%
- **Lab:** Registration er shathe killer.sh er 2 ta mock pawa jay. Prothomta diye durbol jayga ber koro, sheshta exam er 1 shoptaho age.
- **Note:** Protita task er bola host e `ssh` kore kaj koro, sheshe `exit`. `k` alias ar autocompletion deya thake. Exam e shudhu `kubernetes.io/docs`, `kubernetes.io/blog`, `helm.sh/docs` ar `gateway-api.sigs.k8s.io` khola jay. Exam er age official curriculum miliye nao, bodlate pare.
- **Pass:** Shomoy er moddhe mock sesh, ar durbol domain gula abar kora
- **Docs:** [CKA page](https://training.linuxfoundation.org/certification/certified-kubernetes-administrator-cka/), [Curriculum](https://github.com/cncf/curriculum), [killer.sh](https://killer.sh/), [Free CKA lab](https://killercoda.com/killer-shell-cka), [Exam tips](https://docs.linuxfoundation.org/tc-docs/certification/tips-cka-and-ckad)

```
export do="--dry-run=client -o yaml"
k create deployment web --image=nginx:1.29-alpine $do > web.yaml
k explain deployment.spec.strategy
```

## Level 7: Production (CKA er por, 4-6 week)

### [ ] Lesson 35: Monitoring

Folder: `35-monitoring`

- **Amar tier:** Kaj e lagle
- **Keno:** Customer er age tomar jana uchit je site bondho.
- **Topic:** Prometheus, Grafana, Alertmanager, metrics
- **Lab:** kube-prometheus-stack Helm chart install koro, ekta dashboard ar ekta alert banao.
- **Bhango:** Ekta Pod bar bar crash korao.
- **Pass:** Pod bar bar restart hole alert ashe
- **Docs:** [Prometheus](https://prometheus.io/docs/introduction/overview/), [Resource monitoring](https://kubernetes.io/docs/tasks/debug/debug-cluster/resource-usage-monitoring/)
- **Notes:** [Incident 8: customer age janlo](notes/06-k8s-incidents.html#inc-8)

### [ ] Lesson 36: Logging

Folder: `36-logging`

- **Amar tier:** Kaj e lagle
- **Keno:** Pod more gele tar log o jay, tai baire joma rakhte hoy.
- **Topic:** node log agent, Loki, log query
- **Lab:** Loki ar ekta log agent boshao, Grafana te log khojo.
- **Note:** Promtail 2026 er March e bondho (EOL). Log agent hishebe Grafana Alloy nao.
- **Pass:** Delete hoye jawa Pod er log o khuje pao
- **Docs:** [Logging](https://kubernetes.io/docs/concepts/cluster-administration/logging/), [Loki](https://grafana.com/docs/loki/latest/), [Alloy](https://grafana.com/docs/alloy/latest/)

### [ ] Lesson 37: CI/CD

Folder: `37-cicd`

- **Amar tier:** Kaj e lagle
- **Keno:** Hate build ar deploy korle bhul hoy.
- **Topic:** test, image build, registry, image tag
- **Lab:** GitHub Actions e: push, test, image build, registry (jemon `ghcr.io`) te pathao.
- **Note:** Dhape dhape puro poth (PR e test, `ghcr.io`, minikube e deploy, Argo CD) ache pasher CI/CD set e: [CI/CD roadmap](../cicd/roadmap.html).
- **Pass:** Image tag e `latest` na, commit SHA
- **Docs:** [GitHub Actions](https://docs.github.com/en/actions)

### [ ] Lesson 38: GitOps

Folder: `38-gitops`

- **Amar tier:** Kaj e lagle
- **Keno:** Cluster e ki cholche, Git dekhei bola jay.
- **Topic:** Argo CD, sync, drift, self-heal
- **Lab:** Argo CD boshao, Git e push korle auto deploy hoy emon koro.
- **Bhango:** Hat diye replica bodlao, Argo CD ki kore dekho.
- **Note:** Plain Secret Git e rakhbe na, base64 encryption na. Sealed Secrets ba External Secrets Operator bebohar koro.
- **Pass:** Hate kora change Argo CD ferot ane
- **Docs:** [Argo CD](https://argo-cd.readthedocs.io/en/stable/getting_started/)
- **Notes:** [Incident 9: drift](notes/06-k8s-incidents.html#inc-9)

### [ ] Lesson 39: Managed Kubernetes

Folder: `39-cloud`

- **Amar tier:** Kaj e lagle
- **Keno:** Onek company EKS, GKE ba AKS chalay.
- **Topic:** managed control plane, node pool, cloud LoadBalancer, IAM
- **Lab:** EKS, GKE ba AKS er ekta te Project 2 chalao.
- **Note:** Taka kate. Age budget alert dao, kaj sheshe cluster ar LoadBalancer delete koro.
- **Pass:** Cluster delete er por kono resource er bill baki nai

### [ ] Lesson 40: Capstone

Folder: `40-capstone`

- **Amar tier:** Ekhon na
- **Keno:** Interview te dekhanor moto kaj.
- **Lab:** Project 2 ke: Helm + GitOps + RBAC + NetworkPolicy + monitoring. README te chobi ar ki shikhecho likho.
- **Pass:** Notun cluster e shudhu Git theke sob dar kore

## Er por (dorkar hole)

- [ ] Kubernetes the Hard Way: `kubeadm` chara cluster ([shekho](https://github.com/kelseyhightower/kubernetes-the-hard-way))
- [ ] Nijer CRD + controller, kubebuilder diye ([shekho](https://book.kubebuilder.io/), notes: [07](notes/07-k8s-controller-runtime.html), [08](notes/08-k8s-controller-patterns.html), [09](notes/09-k8s-controller-deploy.html))
- [ ] Broken cluster 30 minute e thik kora
- [ ] NetworkPolicy keno kaj korche na, CNI level e debug
- [ ] Service mesh: Istio ba Linkerd
- [ ] Autoscaling: KEDA, Karpenter
- [ ] Policy: Kyverno
- [ ] Multi-cluster

## Shob shomoy kaje lagbe

- [Official docs](https://kubernetes.io/docs/home/)
- [kubectl quick reference](https://kubernetes.io/docs/reference/kubectl/quick-reference/)
- [Killercoda: browser e free lab](https://killercoda.com/)
