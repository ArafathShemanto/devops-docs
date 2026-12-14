#!/usr/bin/env bash
# Linux roadmap lab: builds ~/lab with the files the lessons use.
# Safe to run again: it rebuilds ~/lab from scratch (your own files elsewhere are not touched).
set -euo pipefail

LAB="$HOME/lab"
rm -rf "$LAB"
mkdir -p "$LAB"/{logs,config,app,scripts,data}

# ---------------------------------------------------------------- logs/access.log
# 60 web requests from one morning, in nginx format. One letter = one request.
SEQ="chspckhsocphsckohpschohllllllllllllgeoeshescwhvsaecphkwsvcoh"
awk -v seq="$SEQ" 'BEGIN {
  t["c"]="192.0.2.10 GET / 200 7300 Mozilla/5.0"
  t["k"]="192.0.2.10 POST /cart 200 512 Mozilla/5.0"
  t["s"]="198.51.100.23 GET /products 200 5120 Mozilla/5.0"
  t["p"]="198.51.100.23 GET /products/12 200 2048 Mozilla/5.0"
  t["h"]="10.0.0.5 GET /healthz 200 2 kube-probe/1.31"
  t["l"]="203.0.113.7 POST /login 401 64 python-requests/2.31"
  t["g"]="203.0.113.7 POST /login 200 64 python-requests/2.31"
  t["o"]="192.0.2.44 POST /api/orders 201 256 Mozilla/5.0"
  t["e"]="192.0.2.44 POST /api/orders 500 128 Mozilla/5.0"
  t["w"]="198.51.100.99 GET /wp-login.php 404 162 zgrab/0.x"
  t["v"]="198.51.100.99 GET /.env 404 162 zgrab/0.x"
  t["a"]="198.51.100.99 GET /admin 403 162 zgrab/0.x"
  for (i = 0; i < length(seq); i++) {
    split(t[substr(seq, i + 1, 1)], f, " ")
    s = 32400 + i * 170 + (i * 7) % 13
    printf "%s - - [10/Dec/2026:%02d:%02d:%02d +0600] \"%s %s HTTP/1.1\" %s %s \"-\" \"%s\"\n",
      f[1], int(s / 3600), int(s % 3600 / 60), s % 60, f[2], f[3], f[4], f[5], f[6]
  }
}' > "$LAB/logs/access.log"

# ---------------------------------------------------------------- logs/app.log
cat > "$LAB/logs/app.log" <<'EOF'
2026-12-10 09:00:01 INFO  server started on 127.0.0.1:8080
2026-12-10 09:00:02 INFO  connected to database db.internal:5432
2026-12-10 09:22:44 INFO  order 1001 created
2026-12-10 09:42:31 INFO  order 1002 created
2026-12-10 09:51:15 WARN  slow query: 1250ms (products list)
2026-12-10 09:59:34 INFO  order 1003 created
2026-12-10 10:30:44 WARN  too many failed logins for user admin from 203.0.113.7
2026-12-10 10:39:21 INFO  login ok: user admin from 203.0.113.7
2026-12-10 10:42:05 ERROR order failed: database timeout after 5s (host=db.internal)
2026-12-10 10:45:02 INFO  order 1004 created
2026-12-10 10:47:46 ERROR order failed: database timeout after 5s (host=db.internal)
2026-12-10 10:56:11 ERROR order failed: database timeout after 5s (host=db.internal)
2026-12-10 11:18:55 ERROR order failed: database timeout after 5s (host=db.internal)
2026-12-10 11:44:23 INFO  order 1005 created
2026-12-10 11:48:46 WARN  disk usage 81% on /var
EOF

# ---------------------------------------------------------------- config/app.conf
cat > "$LAB/config/app.conf" <<'EOF'
# MiniShop settings
HOST=127.0.0.1
PORT=8080
DB_HOST=db.internal
LOG_LEVEL=info
EOF

# ---------------------------------------------------------------- app/server.py
cat > "$LAB/app/server.py" <<'EOF'
# A tiny web app for the lessons. HOST and PORT come from the environment.
import os, signal, sys
from http.server import HTTPServer, BaseHTTPRequestHandler

HOST = os.environ.get("HOST", "127.0.0.1")
PORT = int(os.environ.get("PORT", "8080"))

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        body = b"ok\n" if self.path == "/healthz" else f"MiniShop says hi (pid {os.getpid()})\n".encode()
        self.send_response(200)
        self.send_header("Content-Type", "text/plain")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, fmt, *args):
        print(self.address_string(), fmt % args, flush=True)

def on_sigterm(signum, frame):
    print("got SIGTERM: finishing work, then exit", flush=True)
    sys.exit(0)

signal.signal(signal.SIGTERM, on_sigterm)
print(f"listening on {HOST}:{PORT} (pid {os.getpid()})", flush=True)
HTTPServer((HOST, PORT), Handler).serve_forever()
EOF

# ---------------------------------------------------------------- app/memhog.py
cat > "$LAB/app/memhog.py" <<'EOF'
# Eats memory 20 MB at a time, to see what a memory limit does.
import time
chunks = []
for i in range(1, 51):
    chunks.append(bytearray(20 * 1024 * 1024))
    print(f"using {i * 20} MB", flush=True)
    time.sleep(0.2)
print("done, no limit stopped me")
EOF

# ---------------------------------------------------------------- scripts
cat > "$LAB/scripts/hello.sh" <<'EOF'
#!/usr/bin/env bash
echo "hello from $(hostname), I am $(whoami)"
EOF
chmod 644 "$LAB/scripts/hello.sh"

# Lesson 17: hides three mistakes. Fix them, do not read this file first.
cat > "$LAB/scripts/break-net.sh" <<'EOF'
#!/usr/bin/env bash
set -e
sudo tee /etc/systemd/system/shop.service >/dev/null <<UNIT
[Unit]
Description=MiniShop for Project 3

[Service]
User=$USER
Environment=HOST=127.0.0.1
Environment=PORT=8091
ExecStart=/usr/bin/python3 $HOME/lab/app/server.py
Restart=always

[Install]
WantedBy=multi-user.target
UNIT
sudo systemctl daemon-reload
sudo systemctl restart shop
sudo sed -i '/shop.local/d' /etc/hosts
echo "10.9.9.9 shop.local" | sudo tee -a /etc/hosts >/dev/null
echo "ready. goal: curl http://shop.local:8090 answers, and shop.local is this machine's own IP"
EOF

# Lesson 20: makes three problems at once. "trouble.sh fix" cleans up.
cat > "$LAB/scripts/trouble.sh" <<'EOF'
#!/usr/bin/env bash
if [ "${1:-}" = fix ]; then
  pkill -x yes || true
  sudo systemctl stop lab-report 2>/dev/null || true
  sudo rm -f /etc/systemd/system/lab-report.service
  sudo systemctl daemon-reload
  sudo systemctl reset-failed
  rm -f "$HOME/lab/data/big.bin"
  mountpoint -q "$HOME/lab/data" && sudo umount "$HOME/lab/data"
  echo "all clean"
  exit 0
fi
nohup yes > /dev/null 2>&1 &
sudo tee /etc/systemd/system/lab-report.service >/dev/null <<UNIT
[Unit]
Description=Nightly report

[Service]
ExecStart=/usr/bin/python3 $HOME/lab/app/report.py
UNIT
sudo systemctl daemon-reload
sudo systemctl start lab-report || true
mountpoint -q "$HOME/lab/data" || sudo mount -t tmpfs -o size=50M tmpfs "$HOME/lab/data"
sudo chown "$USER" "$HOME/lab/data"
head -c 48M /dev/zero > "$HOME/lab/data/big.bin"
echo "something is wrong on this machine. find it."
EOF

chmod +x "$LAB/scripts/break-net.sh" "$LAB/scripts/trouble.sh"

echo "lab ready: $LAB"
find "$LAB" -type f | sort
