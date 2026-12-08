# devops-docs

Pachta roadmap, eki look e:

- **Kubernetes** (`k8s/`): zero theke CKA, tarpor production. 8 ta level e 40 ta lesson.
- **Docker recap** (`docker/`): Docker bhule gele druto recap. 17 ta choto lesson, protita 15-25 minute.
- **CI/CD** (`cicd/`): GitHub Actions diye nijer app er test, image build, minikube e deploy, sheshe Argo CD. 10 ta choto lesson, protita 15-25 minute.
- **Go recap** (`golang/`): Go bhule gele druto recap, sheshe nijer MiniShop backend e notun endpoint. 15 ta choto lesson, protita page e animation diye chokhe dekha.
- **Database** (`database/`): PostgreSQL diye SQL theke table design, index, transaction ar nijer app er database. 20 ta lesson, protita lesson e dhape dhape nora chobi ar ashol fol.

Protita lesson e ache keno shikhbo, ki topic, command, hands-on lab, ki bhenge dekhbo, ar kokhon tick dibo.

Docker ar Linux jana thakle din e 1 ghonta kore CKA porjonto moto 14 shoptaho lage.

## Kivabe shuru korbo

Online e porte [arafathshemanto.github.io/devops-docs](https://arafathshemanto.github.io/devops-docs/) kholo. Home page e 5 ta roadmap ek jaygay, ar `Ctrl K` diye shob set e ek shathe khoja jay. Offline e porte:

1. Repo clone koro:

   ```
   git clone https://github.com/ArafathShemanto/devops-docs.git
   cd devops-docs
   ```

2. Browser e `k8s/roadmap.html` kholo. Lesson e tick dile browser nije mone rakhe, kono server lage na.
3. Lesson gulo bistarito porte `k8s/documentation/index.html` kholo. Internet chara o chole.
4. Level 0 theke shuru koro: niyom, ki age jana lagbe, setup, ar kon lesson e kon cluster.

Docker bhule gele age `docker/roadmap.html` diye recap koro. Push korlei test ar deploy chaile `cicd/roadmap.html`. Go bhule gele `golang/roadmap.html`. Database shikhte `database/roadmap.html`, lesson gulo chobi shoho `database/documentation/index.html` e.

Kichu age theke jana thakle Level 0 er "Age kichu shikhecho?" dekho. Docs na dekhe 5 tai parle Lesson 4 theke shuru koro.

## Ki ki ache

| File / folder | Ki |
|---|---|
| `index.html` | Home page: 5 ta roadmap er link, ar shob set er lesson e ek search |
| `k8s/roadmap.html` | Main roadmap: 40 lesson er checklist, progress browser e save hoy |
| `k8s/ROADMAP.md` | Eki roadmap plain text e, GitHub e shorashori pora jay |
| `k8s/documentation/` | Protita lesson er alada page, search shoho |
| `k8s/notes/` | Topic dhore lomba notes: node components, RBAC, workloads, networking, Operator, production incident |
| `docker/` | Docker bhule gele recap: nijer `roadmap.html`, `ROADMAP.md`, `documentation/` ar `notes/`, eki look e. 17 ta choto lesson |
| `cicd/` | GitHub Actions diye CI/CD: nijer `roadmap.html`, `ROADMAP.md` ar `documentation/`. 3 level e 10 ta lesson: CI, self-hosted runner diye deploy, Argo CD |
| `golang/` | Go recap: nijer `roadmap.html`, `ROADMAP.md` ar `documentation/`. 4 level e 15 ta lesson: basic, Go er nijoshsho jinish, test/concurrency/web, sheshe MiniShop |
| `database/` | PostgreSQL: nijer `roadmap.html`, `ROADMAP.md`, `documentation/` (protita lesson e step animation) ar `lab/shop.sql`. 4 level e 20 ta lesson: SQL, design, index ar transaction, app ar backup |

## Kubernetes er level

| Level | Ki shikhbo | Lesson | Shomoy |
|---|---|---|---|
| 0 | Prostuti: niyom, setup, cluster | - | Shuru te |
| 1 | Core: Pod, Deployment, Service, Namespace, ConfigMap, Secret | 1-6 | Week 1-2 |
| 2 | Real app: Storage, Probes, Resources, Troubleshooting | 7-11 | Week 3-4 |
| 3 | Networking: Pod network, CNI, CoreDNS, kube-proxy, Ingress, Gateway API, NetworkPolicy | 12-20 | Week 5-7 |
| 4 | Workload + scaling: StatefulSet, Job, sidecar, HPA, Scheduling | 21-25 | Week 8-9 |
| 5 | Security + extension: RBAC, Pod security, Kustomize, Helm, Operator | 26-30 | Week 10-11 |
| 6 | Cluster admin + CKA: kubeadm, upgrade, etcd backup, cluster debug, mock exam | 31-34 | Week 12-14 |
| 7 | Production: Monitoring, Logging, CI/CD, GitOps, Managed Kubernetes, Capstone | 35-40 | CKA er por, 4-6 week |

Shudhu CKA porjonto jete chaile `k8s/roadmap.html` e "Shudhu CKA porjonto" chapo.

## Ki lagbe

- Linux, Docker, YAML ar network (IP, CIDR, DNS, HTTP) er basic
- Docker Desktop (Windows, Mac) ba Docker Engine (Linux)
- `kubectl` ar `minikube` (v1.39 ba notun)
- Kichu lesson e 4 GB RAM er cluster lage, tai machine e ektu beshi RAM thakle bhalo

## Kivabe porbo

- Din e 1 ghonta, ek din e ek topic.
- Age command chalao, tarpor keno poro. YAML nije type koro, copy na.
- Protita lesson e 3 ta kaj: banao, bhango, thik koro.
- Lab er file gulo lesson er folder e rakho, roadmap er nijer folder er bhitore: `k8s/01-pod`, `k8s/02-deployment`, ... Docker er gulo `docker/01-container`, `docker/02-dockerfile`, ... Go er gulo `golang/01-hello`, `golang/02-basics`, ...
- "Pass" er kaj ta na dekhe parle tobei tick dao.

## Progress

Tick gulo shudhu tomar browser e thake (localStorage). Kototuku sesh holo karo shathe share korte roadmap e "Progress copy koro" chapo, ek line er summary copy hobe.

## Kaje lagbe

- [Kubernetes docs](https://kubernetes.io/docs/home/)
- [kubectl quick reference](https://kubernetes.io/docs/reference/kubectl/quick-reference/)
- [Killercoda: browser e free lab](https://killercoda.com/)
