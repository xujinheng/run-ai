#!/bin/bash
# Sync this working tree to the GPU VM and run the repo's local-dev.sh there.
# local-dev.sh already skips a service when its source hash is unchanged,
# rebuilds it when the hash changes, and redeploys. This script does not
# build images on the machine where the code lives.
#
#   ./dev-cicd.sh <vm-ip>
#
# That one command is the whole workflow. It syncs this tree to the VM and
# decides the rest there: create the Kind cluster with the host GPU driver
# when there is no healthy cluster, reuse it when there is, rebuild a service
# only when its source hash changed, and publish https://<vm-ip> with admin
# test@run.ai / VMwareBRCM0123!. A cluster that is listed but not answering
# is deleted and created again; image hashes and the local registry stay.
# RUNAI_SSH_USER (default vmware) and RUNAI_SSH_PASS (default vmware) override
# the login. The VM user needs passwordless sudo and access to Docker.
set -euo pipefail

IP="${1:-}"
if [[ ! "$IP" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "usage: $0 <vm-ip> [-- local-dev.sh args...]" >&2
  exit 2
fi
shift

EXTRA=()
if [[ "${1:-}" == "--" ]]; then
  shift
  EXTRA=("$@")
fi

USER_NAME="${RUNAI_SSH_USER:-vmware}"
PASS="${RUNAI_SSH_PASS:-vmware}"
REMOTE_DIR="/home/${USER_NAME}/run-ai"
ROOT="$(cd "$(dirname "$0")" && pwd)"

if ! command -v sshpass >/dev/null || ! command -v rsync >/dev/null; then
  echo "sshpass and rsync must already be on this machine. Not installing them here." >&2
  exit 2
fi

SSH_OPTS=(
  -o StrictHostKeyChecking=accept-new
  -o LogLevel=ERROR
  -o ServerAliveInterval=30
  -o ServerAliveCountMax=120
)
SSH=(sshpass -p "$PASS" ssh "${SSH_OPTS[@]}")
RSYNC_SSH="sshpass -p ${PASS} ssh ${SSH_OPTS[*]}"

"${SSH[@]}" "${USER_NAME}@${IP}" "sudo -n true"
"${SSH[@]}" "${USER_NAME}@${IP}" "docker info >/dev/null"

echo "sync ${ROOT} -> ${USER_NAME}@${IP}:${REMOTE_DIR}"
rsync -az --delete \
  --exclude .local-dev/certs \
  --exclude .local-dev/hashes \
  --exclude .local-dev/logs \
  --exclude .local-dev/bin \
  --exclude .gradle \
  --exclude control-plane/frontend/node_modules \
  -e "$RSYNC_SSH" \
  "${ROOT}/" "${USER_NAME}@${IP}:${REMOTE_DIR}/"

need_ip=1
need_pw=1
for arg in "${EXTRA[@]}"; do
  [[ "$arg" == "--access-ip" ]] && need_ip=0
  [[ "$arg" == "--admin-password" ]] && need_pw=0
done
if [[ "$need_ip" -eq 1 ]]; then
  EXTRA+=(--access-ip "$IP")
fi
if [[ "$need_pw" -eq 1 ]]; then
  EXTRA+=(--admin-password 'VMwareBRCM0123!')
fi

EXTRA_QUOTED=""
if ((${#EXTRA[@]} > 0)); then
  printf -v EXTRA_QUOTED ' %q' "${EXTRA[@]}"
fi
"${SSH[@]}" "${USER_NAME}@${IP}" "bash -s" << EOF
set -euo pipefail
cd ${REMOTE_DIR}
chmod 755 ./local-dev.sh
# Image hashes record the cluster stamp. local-dev writes a new stamp when it
# creates a cluster, which would throw those hashes away. If hashes already
# exist and the stamp file does not, put back the stamp they were built with.
if [[ ! -s .local-dev/cluster-stamp && -n "\$(ls -A .local-dev/hashes 2>/dev/null)" ]]; then
  mkdir -p .local-dev
  stamp="\$(cut -d: -f2 .local-dev/hashes/*.hash | sort -u | head -1)"
  printf '%s' "\${stamp}" > .local-dev/cluster-stamp
fi
# This lab's egress is rate-limited by Maven Central. Gradle for
# keycloak-extensions reads init scripts from its user home, which the
# Makefile sets inside the repo. Keep that home out of rsync.
# Corporate DNS sinkholes registry.npmjs.org (it resolves to dnsblock).
# The frontend image build runs npm inside the repo, so an .npmrc there is enough.
rm -rf control-plane/frontend/node_modules
cat > control-plane/frontend/.npmrc << 'NPMRC'
registry=https://repo.huaweicloud.com/repository/npm/
NPMRC
mkdir -p control-plane/keycloak-extensions/.gradle/init.d
cat > control-plane/keycloak-extensions/.gradle/init.d/maven-mirror.init.gradle << 'GRADLE'
gradle.projectsEvaluated {
    rootProject.allprojects { p ->
        p.repositories.withType(MavenArtifactRepository).configureEach { repo ->
            def u = repo.url.toString()
            if (u.startsWith('https://repo.maven.apache.org/maven2') || u.startsWith('https://repo1.maven.org/maven2')) {
                repo.url = 'https://maven-central.storage-download.googleapis.com/maven2/'
            }
        }
        p.buildscript.repositories.withType(MavenArtifactRepository).configureEach { repo ->
            def u = repo.url.toString()
            if (u.startsWith('https://repo.maven.apache.org/maven2') || u.startsWith('https://repo1.maven.org/maven2')) {
                repo.url = 'https://maven-central.storage-download.googleapis.com/maven2/'
            }
        }
    }
}
GRADLE
run_local_dev() {
  mkdir -p .local-dev/logs
  : > .local-dev/logs/cicd.log
  # nohup so a dropped SSH does not kill the deploy on the next log line.
  nohup ./local-dev.sh "\$@" >> .local-dev/logs/cicd.log 2>&1 &
  local pid=\$!
  echo "\$pid" > .local-dev/logs/cicd.pid
  tail -n +1 -F .local-dev/logs/cicd.log --pid="\$pid"
  wait "\$pid"
}
for arg in${EXTRA_QUOTED}; do
  if [[ "\$arg" == "--teardown" || "\$arg" == "--purge" ]]; then
    run_local_dev${EXTRA_QUOTED}
    exit
  fi
done
cluster_up() {
  command -v kind >/dev/null || return 1
  kind get clusters 2>/dev/null | grep -qx runai-local || return 1
  command -v kubectl >/dev/null || return 1
  local i
  for i in 1 2 3; do
    kubectl --context kind-runai-local --request-timeout=8s get nodes >/dev/null 2>&1 && return 0
    sleep 3
  done
  return 1
}
if cluster_up; then
  echo "cluster runai-local is up; reusing it and rebuilding only changed code"
  run_local_dev --skip-cluster${EXTRA_QUOTED}
  exit
fi
if command -v kind >/dev/null && kind get clusters 2>/dev/null | grep -qx runai-local; then
  echo "cluster runai-local is not answering; deleting it and creating it again"
  kind delete cluster --name runai-local
fi
if sudo -n ss -lnt | grep -qE ':80 |:443 '; then
  echo "ports 80 or 443 are already in use. Kind needs both. Stop the other stack first." >&2
  sudo -n ss -lnt | grep -E ':80 |:443 ' >&2 || true
  exit 1
fi
echo "creating Kind cluster runai-local with the host GPU driver"
run_local_dev --gpu-operator${EXTRA_QUOTED}
EOF
