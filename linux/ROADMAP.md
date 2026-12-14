# Linux রোডম্যাপ

DevOps er kaje jotutuku Linux lage: terminal e ghora theke service chalano, network er gondogol dhora, ar sheshe container er nicher namespace ar cgroup. Protita lesson 15-30 minute. Browser e dekhte `roadmap.html` kholo, lesson er alada page (dhape dhape nora chobi shoho) `documentation/index.html` e.

> **Amar tier (2026-12-14, office DevOps er jonno):** protita lesson e `Amar tier` line ache. **Must** = 2-5, 7-9, 11, 14-17, 20. **Kaj e lagle** = 1, 6, 10, 12-13. **Ekhon na** = 18-19. Browser e `roadmap.html` e eki badge dekhabe.

Ekta i niyom: tara nei. Klanto din e shudhu `documentation/level-0/cheat-sheet.html` dekho. Taratari chaile shudhu **Must** er 13 ta lesson koro: `roadmap.html` er "shudhu dorkari" button shudhu eigulo dekhay.

Sob lab nijer machine e: WSL er Ubuntu 24.04, home e `~/lab` folder (`lab/make-lab.sh` banay). Lesson gulo krome cholo: Lesson 9 er `lab-app` service porer lesson gulote lage.

## Level 0: Prostuti

### Niyom

1. Din e ekta lesson, 15-30 minute. Klanto din e shudhu cheat sheet e chokh bulao, shetao gona hobe. Niyom ekta i: porpor 2 din bad na.
2. Age chobi, tarpor hat: lesson er page e "chokhe dekho" r chobi ta dhape dhape chalao, tarpor command.
3. Command nije type koro, copy na. Tab diye nam puron, upor arrow diye ager command.
4. `sudo` ar `rm` er age thamo: Enter dewar age puro line arekbar poro.
5. Protita lesson e 3 ta kaj: banao, bhango, thik koro.
6. Pass er kaj ta na dekhe parle tobei tick dao.
7. Error dekhle age tar shesh ongsho poro, tarpor cheat sheet er error table. Nije 10 minute; tarpor o na hole porer lesson dhoro, pore fire esho.

### Age ja jana lagbe

- [ ] Windows 10 ba 11 e WSL chole, ba hate jekono Ubuntu machine ba VM
- [ ] Keyboard e command lekha ar copy-paste; Linux age na dekhleo cholbe
- [ ] Level 4 er jonno: Docker ba Kubernetes ektu chena (na janleo pora jay) ([shekho](../docker/roadmap.html))

### Setup

- [ ] `wsl --install -d Ubuntu-24.04`, Ubuntu khole ([shekho](https://learn.microsoft.com/windows/wsl/install))
- [ ] Prompt `$` diye shesh (root na), `id` e `sudo` group ache
- [ ] `ps -p 1 -o comm=` bole `systemd`
- [ ] `sudo apt update` chole
- [ ] `lab` folder theke `bash make-lab.sh`, tarpor `ls ~/lab` e `app config data logs scripts`

```
# PowerShell e:
wsl --install -d Ubuntu-24.04
# Ubuntu te, ei set er lab folder e (Explorer er address bar e `wsl` likhle oikhanei terminal khule):
sudo apt update
bash make-lab.sh
ls ~/lab
```

`$'\r': command not found` dekhale file ta Windows er line ending (CRLF) peyeche: `sed -i 's/\r$//' make-lab.sh` diye abar chalao.

### Age kichu shikhecho?

Docs na dekhe 5 tai parle Lesson 7 theke shuru koro, age Setup er lab baniye.

- [ ] `ls -l` er line dekhe owner, group ar bakira ki pare bolte paro, ar file ke `640` korte paro
- [ ] `access.log` theke kon status code kotobar, ek line er pipe e (`cut`, `sort`, `uniq -c`)
- [ ] `>`, `>>` ar `2>&1` er tofat bolte paro
- [ ] `find` diye gato ek dine bodlano `.log` file, `grep -rn` diye ekta lekha kon line e
- [ ] vim e ekta line bodle save kore ber hote paro, ar save na koreo

### Porishkar rakho

Lab notun kore (`lab` folder theke):

```
rm -rf ~/lab
bash make-lab.sh
sudo systemctl restart lab-app
```

Birotir age thamao (file sob thake):

```
sudo systemctl disable --now lab-app shop
crontab -r
```

Sob muche felo (lab ar tar service):

```
sudo systemctl disable --now lab-app shop
sudo rm -f /etc/systemd/system/lab-app.service /etc/systemd/system/shop.service
sudo systemctl daemon-reload
sudo sed -i '/shop.local/d' /etc/hosts
sudo rm -f /etc/motd-lab
crontab -r
rm -rf ~/lab ~/.local/bin/hello
```

### Cheat sheet

File, process, service, network er command ar chena error er mane ek page e: `documentation/level-0/cheat-sheet.html`.

## Level 1: Terminal e hata (Shoptaho 1)

### [ ] Lesson 1: Linux ki: kernel, shell ar file tree

- **Amar tier:** Kaj e lagle
- **Keno:** Server, container, Kubernetes er node: DevOps er prae sob kichu Linux e chole. Shurute bujhe nao Linux ashole ki, terminal e ke ki kore, ar file gulo kothay thake.
- **Topic:** kernel ar distro, shell (`bash`), terminal, WSL, `whoami`, `hostname`, `pwd`, `uname -r`, `/etc/os-release`, file tree (`/etc`, `/var/log`, `/home`, `/tmp`, `/proc`), `type`
- **Lab:** `whoami`, `hostname`, `pwd`, `uname -r`, `head -2 /etc/os-release`, `ls /`, `type cd`, `type cat`.
- **Bhango:** `Ls` lekho: `command not found`. `cd /nope`: `No such file or directory`.
- **Pass:** Na dekhe kernel, distro ar shell er tofat bolte paro, ar `/etc`, `/var/log`, `~` kontay ki thake bolte paro
- **Docs:** [Ubuntu: The Linux command line for beginners](https://ubuntu.com/tutorials/command-line-for-beginners), [Filesystem Hierarchy Standard](https://refspecs.linuxfoundation.org/FHS_3.0/fhs/index.html)

```
whoami
hostname
uname -r
ls /
type cd
```

### [ ] Lesson 2: File ar folder: ghora, banano, pora

- **Amar tier:** **Must**
- **Keno:** Server e kajer ordhek i holo thik folder e giye thik file khola. Ekhane ghora, banano, copy, shorano, mochha ar log pora shekho.
- **Topic:** `pwd`, `ls -la`, `cd` (`..`, `~`), absolute ar relative path, `mkdir -p`, `touch`, `cp`, `mv`, `rm`, `rm -r`, `cat`, `less`, `head`, `tail`, `tail -f`, `wc -l`, hidden file
- **Lab:** `~/play` baniye `touch`, `cp`, `mv`, `cd ..`, `head`, `tail`, `tail -f`, sheshe `rm -r ~/play`.
- **Bhango:** `rm notes`: `Is a directory`. `cd file.log`: `Not a directory`. `cat nothing.log`: `No such file or directory`.
- **Pass:** Na dekhe `~/play/a/b` baniye tate file copy korte, nam bodlate, sheshe puro `~/play` muchte paro, ar ekta log er shesh 20 line dekhate paro
- **Docs:** [Ubuntu tutorial: folders and files](https://ubuntu.com/tutorials/command-line-for-beginners#4-creating-folders-and-files), [GNU coreutils manual](https://www.gnu.org/software/coreutils/manual/html_node/index.html)

```
pwd
ls -la
mkdir -p ~/play/notes
cp a.txt b.txt
mv b.txt notes/
rm -r ~/play
tail -f ~/lab/logs/app.log
```

### [ ] Lesson 3: Permission: ke porbe, ke likhbe, ke chalabe

- **Amar tier:** **Must**
- **Keno:** `Permission denied` DevOps er shobcheye chena error. Ke file porte, likhte, chalate pare, Linux sheta protita file e likhe rakhe. Porte shikhle error ta ar bhoyer thake na.
- **Topic:** user ar group, `id`, `ls -l` er `rwx`, owner/group/others, `chmod +x`, `chmod 600`/`644`/`755`, `chown`, `sudo`, root, `sudo tee`
- **Lab:** `./hello.sh` (denied), `chmod +x`, `secret.txt` e `600`, `cat /etc/shadow` bonam `sudo head`, `chown`.
- **Bhango:** `chmod 000` nijer file: owner hoyeo denied. `sudo echo hi > /etc/x`: denied, karon `>` tomar shell er.
- **Pass:** Na dekhe ekta script chalanor jogyo korte paro, ekta secret file shudhu nijer jonno (`600`) korte paro, ar `750` er mane bolte paro
- **Docs:** [chmod (GNU coreutils)](https://www.gnu.org/software/coreutils/manual/html_node/chmod-invocation.html), [Ubuntu Server: User management](https://documentation.ubuntu.com/server/how-to/security/user-management/)

```
ls -l
chmod +x hello.sh
chmod 600 secret.txt
sudo chown $USER: /tmp/report.txt
echo hello | sudo tee /etc/motd-lab
```

### [ ] Lesson 4: Pipe ar redirect: choto command jure boro kaj

- **Amar tier:** **Must**
- **Keno:** Linux er ashol jor ekhane: choto choto command, prottekey ekta kaj bhalo pare. `|` diye jurle 60 line er log theke ek line e uttor.
- **Topic:** stdin, stdout, stderr, `|`, `>`, `>>`, `2>`, `2>&1`, `/dev/null`, `tee`, `grep`, `grep -c`, `wc -l`, `cut -d -f`, `sort`, `sort -rn`, `uniq -c`, `head`
- **Lab:** access.log e `wc -l`, `grep`, `cut`, IP ar status gona, `>`/`>>`, `2>&1`, `2>/dev/null`, `tee`.
- **Bhango:** `>>` er jaygay `>`: ager lekha hawa. `sort` chara `uniq -c`: gona bhul.
- **Pass:** Na dekhe access.log theke status code onujayi gona ber korte paro, ar ekta command er error chup koriye shudhu fol file e rakhte paro
- **Docs:** [Bash manual: Pipelines](https://www.gnu.org/software/bash/manual/html_node/Pipelines.html), [Bash manual: Redirections](https://www.gnu.org/software/bash/manual/html_node/Redirections.html)

```
cd ~/lab/logs
grep " 500 " access.log
cut -d' ' -f1 access.log | sort | uniq -c | sort -rn
grep " 500 " access.log > errors.txt
ls ~/lab nothing-here > out.txt 2>&1
```

### [ ] Lesson 5: Khoja ar bodlano: find, grep -r, vim

- **Amar tier:** **Must**
- **Keno:** Server e config kothay, kon file e kon lekha, ar sheta kivabe bodlabe, mouse chara. `find` nam diye khoje, `grep` bhitorer lekhay, ar bodlao vim diye (CKA exam eo vim).
- **Topic:** `find -name`, `-type`, `-size`, `-mtime`, `2>/dev/null`, `grep -rn`, `-i`, `-v`, `^`, vim er mode (`i`, `Esc`, `:wq`, `:q!`, `/khoja`, `dd`, `u`), `nano`
- **Lab:** `find` nam, dhoron, size diye; `grep -rn`, `-i`, `-v`; vim e `LOG_LEVEL` bodle `:wq`.
- **Bhango:** `find /root`: `Permission denied`, tai `2>/dev/null`. vim e bodle `:q`: `E37`.
- **Pass:** Na dekhe `~/lab` er sob `.log` file ar `db.internal` lekha sob line khuje ber korte paro, ar vim diye ekta line bodle save korte paro
- **Docs:** [GNU find manual](https://www.gnu.org/software/findutils/manual/html_mono/find.html), [GNU grep manual](https://www.gnu.org/software/grep/manual/grep.html), [Vim user manual: first steps](https://vimhelp.org/usr_02.txt.html)

```
find ~/lab -name "*.log"
find /etc -name "*.conf" 2>/dev/null | head -5
grep -rn "db.internal" ~/lab
grep -v "^#" ~/lab/config/app.conf
vim ~/lab/config/app.conf
```

### [ ] Lesson 6: Project 1: log theke ghotonar golpo

- **Amar tier:** Kaj e lagle
- **Keno:** Level 1 er sob ek jaygay. Ek shokaler web log ar app log dekhe ber koro ashole ki hoyechilo: ke beshi aghat koreche, kothay error, ar keu dhuke poreche kina.
- **Topic:** pipe diye proshner uttor: mot request, shirsho IP, 5xx, dui log shomoy diye melano, ghonta onujayi bhag, brute force chena, `{ ... } > report.txt`
- **Lab:** 7 ta proshner uttor pipe diye, tarpor `report.txt`.
- **Bhango:** Bhul field (`-f8`): sob line e `HTTP/1.1"`. Age `head -1 | tr ' ' '\n' | cat -n`.
- **Pass:** Na dekhe nijer 3 ta proshno baniye (jemon kon path e shobcheye beshi 404) pipe diye uttor ber kore `report.txt` banate paro
- **Docs:** [nginx: log format](https://nginx.org/en/docs/http/ngx_http_log_module.html), [HTTP status codes (MDN)](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status)

```
cd ~/lab/logs
wc -l < access.log
grep " 500 " access.log | cut -d' ' -f7 | sort | uniq -c
grep ERROR app.log
grep 203.0.113.7 access.log | cut -d' ' -f9 | sort | uniq -c
```

## Level 2: Machine chalano (Shoptaho 2)

### [ ] Lesson 7: Process: cholmaan program dekha ar thamano

- **Amar tier:** **Must**
- **Keno:** App cholche kina, konta CPU khacche, atke gele kivabe thamabe. Ar Kubernetes pod thamanor shomoy app ke je signal pathay, shetao ekhanei bojha jay.
- **Topic:** process ar PID, `&`, `jobs`, `ps -ef`, `pgrep -a`, `top`, `kill`, SIGTERM (15), SIGKILL (9), SIGINT (Ctrl+C), exit code, `$?`, 143 ar 137
- **Lab:** `server.py` pechone chalao, `jobs`, `ps`, `pgrep`, `top`, `kill` diye log e SIGTERM dekho, `kill -9`, exit code 143 ar 137.
- **Bhango:** `kill 99999`: `No such process`. Ekoi app dubar: `Address already in use`.
- **Pass:** Na dekhe ekta process pechone chaliye tar PID ber korte, bhodrobhabe thamate paro, ar 137 ar 143 er mane bolte paro
- **Docs:** [Kubernetes: Pod termination](https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#pod-termination), [signal(7) manual](https://man7.org/linux/man-pages/man7/signal.7.html)

```
python3 server.py &
pgrep -a python3
ps -ef | grep server
top
kill <PID>
kill -9 <PID>
echo $?
```

### [ ] Lesson 8: Package ar PATH: tool bosano, khuje pawa

- **Amar tier:** **Must**
- **Keno:** Notun server e prothom kaj dorkari tool bosano. `apt` diye bosao, ar bojho shell kivabe program khuje pay, jate `command not found` dekhe ghabre na jao.
- **Topic:** `apt update`, `apt install`, `apt remove`, `apt search`, `dpkg -l`, `dpkg -L`, `which`, `type`, `$PATH`, `/usr/local/bin`, `~/.local/bin`, `~/.profile`, `curl -LO` diye binary bosano
- **Lab:** `which`, `$PATH`, `apt install tree jq`, `dpkg -l`/`-L`, `jq`, `kubectl` binary `/usr/local/bin` e, nijer script `~/.local/bin` e.
- **Bhango:** `apt install` sudo chara: lock `Permission denied`. Notun `~/.local/bin`: `command not found` jotokkhon na `source ~/.profile`.
- **Pass:** Na dekhe ekta package boshiye tar file kothay gelo bolte paro, ar nijer script `~/.local/bin` e rekhe nam dhore chalate paro
- **Docs:** [Ubuntu Server: Package management](https://documentation.ubuntu.com/server/how-to/software/package-management/), [Install kubectl on Linux](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/)

```
sudo apt update
sudo apt install -y tree jq
dpkg -L tree
echo $PATH | tr ':' '\n'
which kubectl
```

### [ ] Lesson 9: systemd: app ke service banano

- **Amar tier:** **Must**
- **Keno:** Terminal bondho korle `&` diye chalano app more jay, crash korle keu abar chalay na. systemd app ke service banay: boot e chalu, morle abar chalu, log ek jaygay. kubelet, containerd, docker sobai evabei chole.
- **Topic:** systemd (PID 1), unit file, `systemctl start`/`stop`/`restart`/`status`/`enable`, `daemon-reload`, `Restart=always`, `journalctl -u -n -f`, `203/EXEC`, `reset-failed`
- **Lab:** `lab-app.service` lekho, `daemon-reload`, `start`, `status`, `kill -9` diye restart dekho, `enable`, `stop`.
- **Bhango:** `daemon-reload` bhule jao: purono unit chole. `ExecStart` e banan bhul: `203/EXEC`, tarpor `Start request repeated too quickly`.
- **Pass:** Na dekhe ekta script ke service baniye chalu ar enable korte paro, ar `status` e `203/EXEC` dekhe karon bolte paro
- **Docs:** [systemd.service manual](https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html), [journalctl manual](https://www.freedesktop.org/software/systemd/man/latest/journalctl.html)

```
sudo systemctl daemon-reload
sudo systemctl enable --now lab-app
systemctl status lab-app
journalctl -u lab-app -n 20
systemctl --failed
```

### [ ] Lesson 10: Bash script: hater kaj jontro ke dewa

- **Amar tier:** Kaj e lagle
- **Keno:** Ekoi command barbar likhcho? Script banao. Deploy, backup, health check: DevOps er onek automation ashole choto bash script. Ekhane variable, if, loop, ar shobcheye joruri jinish: bhul hole script jeno thame.
- **Topic:** shebang, `chmod +x`, variable ar quote, `export`, `$(...)`, `$1`, `${1:-default}`, `if [ ]`, `for`, exit code, `&&`, `||`, `set -euo pipefail`, CRLF
- **Lab:** variable, `export`, `$(...)`, if, for, `check.sh` (retry ar exit code), `&&`/`||`.
- **Bhango:** `NAME = x`: `command not found`. `set -e` chara byartho `cd` er poreo chole. `-u` banan bhul dhore. CRLF: `bash\r`.
- **Pass:** Na dekhe ekta script likhte paro jeta argument ney, na pele default dhore, ar byartho hole exit 1 dey
- **Docs:** [Bash reference manual](https://www.gnu.org/software/bash/manual/bash.html), [ShellCheck](https://www.shellcheck.net/)

```
#!/usr/bin/env bash
set -euo pipefail
URL="${1:-http://localhost:8080/healthz}"
if curl -sf "$URL" > /dev/null; then echo OK; else exit 1; fi
```

### [ ] Lesson 11: Disk: jayga dekha, bhore gele khoja

- **Amar tier:** **Must**
- **Keno:** `No space left on device` production er khub chena bipod: log ba purono file disk bhoriye dey, tarpor app, database sob theme jay. Kothay jayga gelo khuje ber kora, ar mount ashole ki, ekhane.
- **Topic:** `df -h`, `du -sh`, `sort -rh`, `lsblk`, `mount`, `umount`, tmpfs, `No space left on device`, `target is busy`, `find -size`, `df -i`
- **Lab:** `df`, `du`, `lsblk`, 20 MB tmpfs mount kore bhorao, boro file khuje mochho, umount.
- **Bhango:** Bhora disk: `No space left on device`. Bhitore dariye umount: `target is busy`.
- **Pass:** Na dekhe ekta machine er shobcheye boro 5 ta folder ber korte paro, ar `No space left on device` dekhe ki korbe bolte paro
- **Docs:** [df (GNU coreutils)](https://www.gnu.org/software/coreutils/manual/html_node/df-invocation.html), [Kubernetes: Node-pressure eviction](https://kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/)

```
df -h
du -sh ~/lab/*
sudo du -h /var --max-depth=1 | sort -rh | head -5
lsblk
sudo mount -t tmpfs -o size=20M tmpfs ~/lab/data
sudo umount ~/lab/data
```

### [ ] Lesson 12: Project 2: health check ar cron

- **Amar tier:** Kaj e lagle
- **Keno:** Level 2 er sob ek jaygay: ekta script jeta disk, service ar URL dekhe, shomossha pele exit 1 dey, ar cron sheta proti minute e chalay. Chotto ekta monitoring, nijer hate.
- **Topic:** health check script, `df --output`, `systemctl is-active --quiet`, `curl -sf`, exit code, `crontab -e`/`-l`/`-r`, cron er shomoy lekha, cron er choto PATH, `>> log 2>&1`
- **Lab:** `health.sh` lekho (disk, service, URL), app thamiye FAIL dekho, cron e proti minute e chalao, `health.log` poro.
- **Bhango:** cron e `hello`: `hello: not found`, karon cron er PATH choto. Puro path dile thik.
- **Pass:** Na dekhe health.sh e nijer ekta porikkha jog kore (jemon `/var/log` 1 GB er beshi kina) cron diye proti 5 minute e chalate paro
- **Docs:** [crontab(5) manual](https://man7.org/linux/man-pages/man5/crontab.5.html), [Kubernetes: Liveness, Readiness and Startup Probes](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/), [crontab.guru](https://crontab.guru/)

```
~/lab/scripts/health.sh; echo $?
crontab -e
* * * * * $HOME/lab/scripts/health.sh >> $HOME/lab/logs/health.log 2>&1
crontab -l
crontab -r
```

## Level 3: Network (Shoptaho 3)

### [ ] Lesson 13: IP, interface ar route: machine er thikana

- **Amar tier:** Kaj e lagle
- **Keno:** App chalu, kintu onno jayga theke pawa jay na? Praei karon tintar ekta: bhul IP te shunche, poth nei, ba firewall. Prothom duto bujhte jante hobe machine er koyta interface, kon IP, ar packet kon pothe jay.
- **Topic:** interface (`lo`, `eth0`), IP ar `/20`, `ip -br a`, `ip a`, `ip r`, default gateway, `ip route get`, `ping`, `hostname -I`, `127.0.0.1` bonam `0.0.0.0`
- **Lab:** `ip -br a`, `ip a show eth0`, `ip r`, `ip route get`, `ping`; app `127.0.0.1` ar `0.0.0.0` e chaliye dui thikanay `curl`.
- **Bhango:** App `127.0.0.1` e: nijer IP diye `Couldn't connect`. `0.0.0.0` dile thik.
- **Pass:** Na dekhe nijer machine er IP ar gateway bolte paro, ar ekta app keno nijer IP diye pawa jacche na sheta `ss` dekhe dhorte paro
- **Docs:** [ip(8) manual](https://man7.org/linux/man-pages/man8/ip.8.html), [Kubernetes: Cluster networking](https://kubernetes.io/docs/concepts/cluster-administration/networking/)

```
ip -br a
ip r
ip route get 8.8.8.8
ping -c 2 <gateway>
hostname -I
```

### [ ] Lesson 14: DNS: nam theke IP

- **Amar tier:** **Must**
- **Keno:** Manush nam mone rakhe, machine IP. Kubernetes e Service khoja, database er host, baire er API: sob nam diye. Nam bhul IP dile ba na mille app bhange, ar error dekhe bojha kothin. Tai Linux kothay kothay nam khoje, sheta jano.
- **Topic:** `/etc/hosts`, `/etc/resolv.conf`, `/etc/nsswitch.conf`, `getent hosts`, `dig`, `dig +short`, A ar CNAME record, TTL, `Could not resolve host`
- **Lab:** Tin file poro, `getent`, `dnsutils` boshiye `dig`, `/etc/hosts` e `shop.local`.
- **Bhango:** `dig shop.local`: kichu na, karon dig hosts dekhe na. Nei emon nam: `Could not resolve host`.
- **Pass:** Na dekhe ekta namer IP dui upaye ber korte paro, `/etc/hosts` e nijer nam jog korte paro, ar `getent` ar `dig` er uttor keno alada hoy bolte paro
- **Docs:** [Kubernetes: DNS for Services and Pods](https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/), [hosts(5) manual](https://man7.org/linux/man-pages/man5/hosts.5.html)

```
cat /etc/hosts
cat /etc/resolv.conf
getent hosts github.com
dig +short github.com
echo "127.0.0.1 shop.local" | sudo tee -a /etc/hosts
```

### [ ] Lesson 15: Port: ke kon dorjay shunche

- **Amar tier:** **Must**
- **Keno:** IP jodi building er thikana hoy, port holo flat number. App thik port e shunche kina, kon process port dhore ache, ar connect byartho hole error dekhe bojha kothay atkalo: network debug er ordhek eta i.
- **Topic:** port, TCP, LISTEN, `ss -tlnp`, `curl -v`, `curl -w '%{http_code}'`, `nc -zv`, `Connection refused`, `timed out`, `Could not resolve host`, `Address already in use`, chena port
- **Lab:** `ss -tlnp` poro, `curl -v`, status code, `nc -zv`; refused, timeout, resolve tinta nije banao; port er maramari.
- **Bhango:** `curl 127.0.0.1:9999`: refused. `curl -m 3 192.0.2.1`: timeout. Ekoi port e dui app: `Address already in use`.
- **Pass:** Na dekhe bolte paro kon process kon port e shunche, ar curl er tin rokom error dekhe kothay khujbe bolte paro
- **Docs:** [ss(8) manual](https://man7.org/linux/man-pages/man8/ss.8.html), [libcurl error codes](https://curl.se/libcurl/c/libcurl-errors.html)

```
sudo ss -tlnp
curl -v localhost:8080/healthz
curl -s -o /dev/null -w "%{http_code}\n" localhost:8080
nc -zv 127.0.0.1 8080
```

### [ ] Lesson 16: SSH: durer machine e nirapode dhoka

- **Amar tier:** **Must**
- **Keno:** Server e kaj mane i SSH: login, file pathano, emonki baire bondho port e pouchano (tunnel). Password er bodole key diye dhoka nirapod, ar automation er jonno dorkar: CI, Ansible sobai key diyei dhoke.
- **Topic:** `openssh-server`, `ssh-keygen -t ed25519`, private ar public key, `~/.ssh/authorized_keys`, `ssh-copy-id`, `known_hosts`, `~/.ssh/config`, `ssh host command`, `scp`, `ssh -L` tunnel, key er permission
- **Lab:** `openssh-server`, `ssh-keygen`, `authorized_keys`, `ssh localhost`, `~/.ssh/config` e `lab`, `scp`, `ssh -L` tunnel.
- **Bhango:** `chmod 644` private key: `UNPROTECTED PRIVATE KEY FILE`, key batil.
- **Pass:** Na dekhe key baniye password chara login korte paro, `~/.ssh/config` e choto nam dite paro, ar tunnel diye server er bhitorer port dekhte paro
- **Docs:** [OpenSSH manual pages](https://www.openssh.com/manual.html), [ssh_config(5) manual](https://man7.org/linux/man-pages/man5/ssh_config.5.html)

```
ssh-keygen -t ed25519
ssh-copy-id user@server
ssh user@server 'uptime'
scp file user@server:/tmp/
ssh -L 9000:127.0.0.1:8080 user@server
```

### [ ] Lesson 17: Project 3: app chole, browser e ashe na

- **Amar tier:** **Must**
- **Keno:** Level 3 er sob ek jaygay. Ekta script machine er network ichche kore tin jaygay noshto korbe. Lokkho: `curl http://shop.local:8090` jeno uttor dey, ar `shop.local` jeno ei machine er nijer IP hoy. Dhape dhape khujbe, onumane na.
- **Topic:** debug er shiri: nam (`getent`), poth (timeout na refused), port (`ss -tlnp`), bind (`127.0.0.1` bonam `0.0.0.0`), `/etc/hosts` thik kora, systemd unit bodlano
- **Lab:** `break-net.sh` chalao, tarpor nam, poth, port, bind dhape dhape thik koro.
- **Bhango:** Bhul IP te nam: timeout. Bhul port: refused. `127.0.0.1` e bind: nijer IP theke refused.
- **Pass:** Na dekhe `break-net.sh` er tinta shomossha 10 minute er moddhe khuje thik korte paro, ar protita dhape kon command keno chalale bolte paro
- **Docs:** [Kubernetes: Debug Services](https://kubernetes.io/docs/tasks/debug/debug-application/debug-service/)

```
getent hosts shop.local
hostname -I
sudo ss -tlnp
sudo systemctl daemon-reload && sudo systemctl restart shop
curl -v http://shop.local:8090
```

## Level 4: Container er niche (Shoptaho 4)

### [ ] Lesson 18: Namespace: container ashole ki (1)

- **Amar tier:** Ekhon na
- **Keno:** Container kono choto virtual machine na. Eta shadharon Linux process, shudhu kernel take alada choshma poriye dey: nijer process er talika, nijer hostname, nijer network. Ei choshmar nam namespace. Hate baniye dekhle Docker ar Pod er network e ar rohoshyo thake na.
- **Topic:** namespace (pid, net, uts, mnt), `unshare`, `/proc/$$/ns`, `ip netns`, veth pair, `ip netns exec`, `lsns`, Pod IP, namespace kokhon moche
- **Lab:** pid ar uts namespace `unshare` diye, net namespace baniye veth jure ping, bhitore app chaliye host theke `curl`, sheshe porishkar.
- **Bhango:** Notun namespace e `ping 127.0.0.1`: `Network is unreachable`. Bhitore process rekhe namespace mochho: veth theke jay.
- **Pass:** Na dekhe ekta net namespace baniye veth diye host er shathe jure ping korate paro, ar sheshe kichu na rekhe porishkar korte paro
- **Docs:** [namespaces(7) manual](https://man7.org/linux/man-pages/man7/namespaces.7.html), [ip-netns(8) manual](https://man7.org/linux/man-pages/man8/ip-netns.8.html)

```
sudo unshare --pid --fork --mount-proc ps -ef
sudo ip netns add lab-ns
sudo ip link add veth-host type veth peer name veth-pod
sudo ip link set veth-pod netns lab-ns
sudo ip netns exec lab-ns ip -br a
sudo ip netns del lab-ns
```

### [ ] Lesson 19: cgroup: container ashole ki (2)

- **Amar tier:** Ekhon na
- **Keno:** Namespace thik kore container ki dekhbe; cgroup thik kore kotota khabe: koto memory, koto CPU. Kubernetes er `resources.limits` ashole cgroup er shongkha, ar `OOMKilled` mane cgroup er memory shima chhoya. Nije shima boshiye dekho.
- **Topic:** cgroup v2, `/sys/fs/cgroup`, `memory.max`, `memory.current`, `cpu.max`, `systemd-run -p MemoryMax`, `CPUQuota`, OOM killer, exit 137, `dmesg`, `systemctl set-property`, `reset-failed`
- **Lab:** lab-app er cgroup poro, shima chara ar 100 MB shimay `memhog.py`, 20% CPU, cholmaan service e `set-property`.
- **Bhango:** 100 MB shimay memory-kheko: `Killed`, exit 137, `dmesg` e `Memory cgroup out of memory`.
- **Pass:** Na dekhe ekta command memory shima diye chalate paro, OOM er proman `dmesg` e dekhate paro, ar `OOMKilled` dekhle ki korbe bolte paro
- **Docs:** [Linux kernel: Control Group v2](https://docs.kernel.org/admin-guide/cgroup-v2.html), [Kubernetes: Resource Management for Pods and Containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/)

```
cat /sys/fs/cgroup/system.slice/lab-app.service/memory.current
sudo systemd-run --scope -p MemoryMax=100M python3 memhog.py
sudo dmesg | grep -i "killed process"
sudo systemctl set-property lab-app MemoryMax=200M
```

### [ ] Lesson 20: Triage: ochena machine e prothom 5 minute

- **Amar tier:** **Must**
- **Keno:** Raat dutoy alert: "server slow". Kotha theke shuru korbe? Ekta thik kora krom thakle ghabranor shomoy thake na. Ei lesson puro set er command ek talikay ane, ar ekta ichche kore bhanga machine e chalay.
- **Topic:** triage er krom: `uptime`, `free -h`, `df -h`, `top`, `ps --sort`, `systemctl --failed`, `journalctl -u`, `journalctl -p err -b`, `ss -tlnp`, `dmesg -T`, load average pora, ek shomossha ek shomadhan
- **Lab:** `trouble.sh` chalao, talika dhore tinta shomossha khojo, ekta ekta kore thik koro, sheshe abar miliye nao.
- **Bhango:** Prothomei restart: proman shesh. Thik korar poreo load beshi dekhe ghabrano: ota gor, dhire name.
- **Pass:** Na dekhe `trouble.sh` er tinta shomossha 5 minute e khuje ber korte paro, ar protita kon command e dhora porlo bolte paro
- **Docs:** [Netflix: Linux Performance Analysis in 60,000 Milliseconds](https://netflixtechblog.com/linux-performance-analysis-in-60-000-milliseconds-accc10403c55), [Kubernetes: Troubleshooting Clusters](https://kubernetes.io/docs/tasks/debug/debug-cluster/)

```
uptime
free -h
df -h
ps aux --sort=-%cpu | head
systemctl --failed
journalctl -p err -b | tail
sudo ss -tlnp
sudo dmesg -T | tail
```

## Er por (dorkar hole)

- [ ] Firewall: `ufw`, tar niche `nftables`/`iptables`; kube-proxy o egulo diyei chole
- [ ] User ar `sudoers`: ekoi server e onek manush
- [ ] `logrotate` ar journald er shima; onek server er log ek jaygay (Loki, ELK)
- [ ] Gobhir debug: `strace`, `lsof`, `tcpdump`
- [ ] Disk er boro kaj: partition, `mkfs`, `/etc/fstab`, LVM
- [ ] Onek server ekshathe: Ansible (SSH key diye), Terraform
- [ ] Kubernetes roadmap: Level 3 ar 4 er bhitti ([shekho](../k8s/roadmap.html))

## Shob shomoy kaje lagbe

- [OverTheWire: Bandit](https://overthewire.org/wargames/bandit/)
- [Linux Upskill Challenge](https://linuxupskillchallenge.org/)
- [Killercoda](https://killercoda.com/)
- [The Linux Command Line (book)](https://linuxcommand.org/tlcl.php)
- [Brendan Gregg: Linux Performance](https://www.brendangregg.com/linuxperf.html)
- [man7.org man pages](https://man7.org/linux/man-pages/)
- [WSL docs](https://learn.microsoft.com/windows/wsl/)
