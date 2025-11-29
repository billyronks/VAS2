#!/bin/bash
# Automated Deployment Script for Active-Active HA Cluster
# Deploys Catalyst VAS Platform on 2 Physical Servers

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Configuration
NODE1_IP="192.168.101.11"
NODE2_IP="192.168.101.12"
VIP_HTTP="192.168.101.100"
VIP_SMPP="192.168.101.101"
VIP_SIGTRAN="192.168.101.102"

DEPLOY_DIR="/opt/catalyst"
LOG_FILE="${DEPLOY_DIR}/deployment.log"

# Logging
log() {
    echo -e "[$(date +'%Y-%m-%d %H:%M:%S')] $1" | tee -a "${LOG_FILE}"
}

success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1" | tee -a "${LOG_FILE}"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1" | tee -a "${LOG_FILE}"
    exit 1
}

warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1" | tee -a "${LOG_FILE}"
}

info() {
    echo -e "${BLUE}[INFO]${NC} $1" | tee -a "${LOG_FILE}"
}

# Banner
cat << "EOF"
====================================================================
     Catalyst VAS Platform - Active-Active HA Deployment
====================================================================
   ____      _        _           _
  / ___|__ _| |_ __ _| |_   _ ___| |_
 | |   / _` | __/ _` | | | | / __| __|
 | |__| (_| | || (_| | | |_| \__ \ |_
  \____\__,_|\__\__,_|_|\__, |___/\__|
                        |___/
====================================================================
EOF

log "Starting deployment at $(date)"

# Check prerequisites
log "Checking prerequisites..."

# Check if running as root
if [ "$EUID" -ne 0 ]; then
    error "Please run as root"
fi

# Check connectivity to both nodes
ping -c 1 ${NODE1_IP} > /dev/null 2>&1 || error "Cannot reach Node 1 (${NODE1_IP})"
ping -c 1 ${NODE2_IP} > /dev/null 2>&1 || error "Cannot reach Node 2 (${NODE2_IP})"

success "Prerequisites check passed"

#----------------------------------------------------------------------
# Phase 1: System Preparation
#----------------------------------------------------------------------
log "Phase 1: System Preparation"

# Function to run commands on remote nodes
run_on_node() {
    local node_ip=$1
    local command=$2
    ssh -o StrictHostKeyChecking=no root@${node_ip} "${command}"
}

# Update both nodes
for node in ${NODE1_IP} ${NODE2_IP}; do
    info "Updating system on ${node}..."
    run_on_node ${node} "apt-get update && apt-get upgrade -y" &
done
wait

# Install base packages
for node in ${NODE1_IP} ${NODE2_IP}; do
    info "Installing base packages on ${node}..."
    run_on_node ${node} "apt-get install -y \
        curl wget vim git htop iotop net-tools \
        nfs-common glusterfs-client \
        keepalived haproxy \
        docker.io docker-compose \
        python3 python3-pip" &
done
wait

success "System preparation complete"

#----------------------------------------------------------------------
# Phase 2: Network Configuration
#----------------------------------------------------------------------
log "Phase 2: Network Configuration"

# Configure network interfaces
info "Configuring network interfaces..."

# Node 1
run_on_node ${NODE1_IP} "cat > /etc/netplan/01-netcfg.yaml <<EOF
network:
  version: 2
  ethernets:
    eth0:
      addresses: [192.168.100.11/24]
      gateway4: 192.168.100.1
      nameservers:
        addresses: [8.8.8.8, 8.8.4.4]
    eth1:
      addresses: [192.168.101.11/24]
    eth2:
      addresses: [192.168.102.11/24]
    eth3:
      addresses: [192.168.103.11/24]
EOF
netplan apply"

# Node 2
run_on_node ${NODE2_IP} "cat > /etc/netplan/01-netcfg.yaml <<EOF
network:
  version: 2
  ethernets:
    eth0:
      addresses: [192.168.100.12/24]
      gateway4: 192.168.100.1
      nameservers:
        addresses: [8.8.8.8, 8.8.4.4]
    eth1:
      addresses: [192.168.101.12/24]
    eth2:
      addresses: [192.168.102.12/24]
    eth3:
      addresses: [192.168.103.12/24]
EOF
netplan apply"

success "Network configuration complete"

#----------------------------------------------------------------------
# Phase 3: Kubernetes Installation
#----------------------------------------------------------------------
log "Phase 3: Installing Kubernetes..."

# Install kubeadm, kubelet, kubectl
for node in ${NODE1_IP} ${NODE2_IP}; do
    info "Installing Kubernetes on ${node}..."
    run_on_node ${node} "curl -fsSL https://packages.cloud.google.com/apt/doc/apt-key.gpg | apt-key add -
    echo 'deb https://apt.kubernetes.io/ kubernetes-xenial main' > /etc/apt/sources.list.d/kubernetes.list
    apt-get update
    apt-get install -y kubelet=1.28.0-00 kubeadm=1.28.0-00 kubectl=1.28.0-00
    apt-mark hold kubelet kubeadm kubectl" &
done
wait

# Initialize Kubernetes on Node 1
info "Initializing Kubernetes cluster on Node 1..."
run_on_node ${NODE1_IP} "kubeadm init \
    --control-plane-endpoint=${VIP_HTTP}:6443 \
    --upload-certs \
    --pod-network-cidr=10.244.0.0/16"

# Get join command
JOIN_CMD=$(run_on_node ${NODE1_IP} "kubeadm token create --print-join-command")

# Join Node 2 to cluster
info "Joining Node 2 to cluster..."
run_on_node ${NODE2_IP} "${JOIN_CMD}"

# Configure kubectl
run_on_node ${NODE1_IP} "mkdir -p /root/.kube
cp /etc/kubernetes/admin.conf /root/.kube/config"

# Install Calico CNI
info "Installing Calico CNI..."
run_on_node ${NODE1_IP} "kubectl apply -f https://raw.githubusercontent.com/projectcalico/calico/v3.26.0/manifests/calico.yaml"

# Wait for nodes to be ready
info "Waiting for nodes to be ready..."
sleep 60

success "Kubernetes installation complete"

#----------------------------------------------------------------------
# Phase 4: Storage Setup (GlusterFS)
#----------------------------------------------------------------------
log "Phase 4: Setting up shared storage..."

# Install GlusterFS
for node in ${NODE1_IP} ${NODE2_IP}; do
    info "Installing GlusterFS on ${node}..."
    run_on_node ${node} "apt-get install -y glusterfs-server
    systemctl enable glusterd
    systemctl start glusterd" &
done
wait

# Create GlusterFS volume
info "Creating GlusterFS volume..."
run_on_node ${NODE1_IP} "gluster peer probe ${NODE2_IP}
mkdir -p /data/glusterfs/catalyst
gluster volume create catalyst-vol replica 2 \
    ${NODE1_IP}:/data/glusterfs/catalyst \
    ${NODE2_IP}:/data/glusterfs/catalyst
gluster volume start catalyst-vol"

# Mount GlusterFS on both nodes
for node in ${NODE1_IP} ${NODE2_IP}; do
    run_on_node ${node} "mkdir -p /mnt/catalyst
    mount -t glusterfs localhost:/catalyst-vol /mnt/catalyst
    echo 'localhost:/catalyst-vol /mnt/catalyst glusterfs defaults,_netdev 0 0' >> /etc/fstab"
done

success "Shared storage setup complete"

#----------------------------------------------------------------------
# Phase 5: Database Setup (PostgreSQL)
#----------------------------------------------------------------------
log "Phase 5: Setting up PostgreSQL with replication..."

# Install PostgreSQL on both nodes
for node in ${NODE1_IP} ${NODE2_IP}; do
    info "Installing PostgreSQL on ${node}..."
    run_on_node ${node} "apt-get install -y postgresql-16 postgresql-contrib-16" &
done
wait

# Configure PostgreSQL primary on Node 1
info "Configuring PostgreSQL primary on Node 1..."
run_on_node ${NODE1_IP} "sudo -u postgres psql -c \"CREATE USER replicator WITH REPLICATION ENCRYPTED PASSWORD 'repl_password';\"
cat >> /etc/postgresql/16/main/postgresql.conf <<EOF
listen_addresses = '*'
wal_level = replica
max_wal_senders = 3
wal_keep_size = 64
EOF
cat >> /etc/postgresql/16/main/pg_hba.conf <<EOF
host replication replicator ${NODE2_IP}/32 md5
EOF
systemctl restart postgresql"

# Configure PostgreSQL replica on Node 2
info "Configuring PostgreSQL replica on Node 2..."
run_on_node ${NODE2_IP} "systemctl stop postgresql
rm -rf /var/lib/postgresql/16/main/*
sudo -u postgres pg_basebackup -h ${NODE1_IP} -U replicator -D /var/lib/postgresql/16/main -P --wal-method=stream
cat > /var/lib/postgresql/16/main/postgresql.auto.conf <<EOF
primary_conninfo = 'host=${NODE1_IP} port=5432 user=replicator password=repl_password'
EOF
touch /var/lib/postgresql/16/main/standby.signal
systemctl start postgresql"

success "PostgreSQL replication setup complete"

#----------------------------------------------------------------------
# Phase 6: Redis Setup
#----------------------------------------------------------------------
log "Phase 6: Setting up Redis with Sentinel..."

# Install Redis on both nodes
for node in ${NODE1_IP} ${NODE2_IP}; do
    info "Installing Redis on ${node}..."
    run_on_node ${node} "apt-get install -y redis-server redis-sentinel" &
done
wait

# Configure Redis master on Node 1
run_on_node ${NODE1_IP} "cat >> /etc/redis/redis.conf <<EOF
bind 0.0.0.0
requirepass redis_password
masterauth redis_password
EOF
systemctl restart redis-server"

# Configure Redis slave on Node 2
run_on_node ${NODE2_IP} "cat >> /etc/redis/redis.conf <<EOF
bind 0.0.0.0
replicaof ${NODE1_IP} 6379
requirepass redis_password
masterauth redis_password
EOF
systemctl restart redis-server"

success "Redis setup complete"

#----------------------------------------------------------------------
# Phase 7: HAProxy Configuration
#----------------------------------------------------------------------
log "Phase 7: Configuring HAProxy..."

# Copy HAProxy config
scp haproxy-loadbalancer.cfg root@${NODE1_IP}:/etc/haproxy/haproxy.cfg
scp haproxy-loadbalancer.cfg root@${NODE2_IP}:/etc/haproxy/haproxy.cfg

# Restart HAProxy
for node in ${NODE1_IP} ${NODE2_IP}; do
    run_on_node ${node} "systemctl restart haproxy
    systemctl enable haproxy"
done

success "HAProxy configuration complete"

#----------------------------------------------------------------------
# Phase 8: Keepalived Configuration
#----------------------------------------------------------------------
log "Phase 8: Configuring Keepalived..."

# Copy Keepalived configs
scp keepalived-node1.conf root@${NODE1_IP}:/etc/keepalived/keepalived.conf
scp keepalived-node2.conf root@${NODE2_IP}:/etc/keepalived/keepalived.conf

# Create health check scripts
for node in ${NODE1_IP} ${NODE2_IP}; do
    run_on_node ${node} "cat > /usr/local/bin/check_haproxy.sh <<'EOF'
#!/bin/bash
systemctl is-active haproxy > /dev/null 2>&1 || exit 1
EOF
chmod +x /usr/local/bin/check_haproxy.sh

cat > /usr/local/bin/check_k8s.sh <<'EOF'
#!/bin/bash
kubectl get nodes > /dev/null 2>&1 || exit 1
EOF
chmod +x /usr/local/bin/check_k8s.sh"
done

# Start Keepalived
for node in ${NODE1_IP} ${NODE2_IP}; do
    run_on_node ${node} "systemctl restart keepalived
    systemctl enable keepalived"
done

success "Keepalived configuration complete"

#----------------------------------------------------------------------
# Phase 9: Deploy Applications
#----------------------------------------------------------------------
log "Phase 9: Deploying Catalyst applications..."

# Apply Kubernetes configurations
kubectl apply -f kubernetes-ha-config.yaml

# Wait for deployments
info "Waiting for deployments to be ready..."
kubectl wait --for=condition=available --timeout=600s \
    deployment/ocs-service \
    deployment/sdp-core \
    -n catalyst-prod

success "Applications deployed successfully"

#----------------------------------------------------------------------
# Phase 10: Verification
#----------------------------------------------------------------------
log "Phase 10: Verification..."

# Check VIPs
info "Checking Virtual IPs..."
ping -c 3 ${VIP_HTTP} || warning "HTTP VIP not responding"
ping -c 3 ${VIP_SMPP} || warning "SMPP VIP not responding"
ping -c 3 ${VIP_SIGTRAN} || warning "SIGTRAN VIP not responding"

# Check services
info "Checking services..."
curl -k https://${VIP_HTTP}/healthz || warning "HTTP health check failed"

# Check Kubernetes
info "Checking Kubernetes cluster..."
kubectl get nodes
kubectl get pods -n catalyst-prod

success "Verification complete"

#----------------------------------------------------------------------
# Final Summary
#----------------------------------------------------------------------
cat << EOF

====================================================================
                   DEPLOYMENT COMPLETE
====================================================================

Cluster Information:
  - Node 1: ${NODE1_IP}
  - Node 2: ${NODE2_IP}

Virtual IPs:
  - HTTP/HTTPS: ${VIP_HTTP}
  - SMPP: ${VIP_SMPP}
  - SIGTRAN: ${VIP_SIGTRAN}

Services:
  - HTTP/HTTPS: https://${VIP_HTTP}
  - SMPP: ${VIP_SMPP}:2775
  - SIGTRAN: ${VIP_SIGTRAN}:2905

Kubernetes:
  - API Server: https://${VIP_HTTP}:6443
  - Dashboard: kubectl proxy

Monitoring:
  - HAProxy Stats: http://${VIP_HTTP}:8404/stats
  - Prometheus: http://${VIP_HTTP}:9090
  - Grafana: http://${VIP_HTTP}:3000

Next Steps:
  1. Review deployment logs: ${LOG_FILE}
  2. Run security scan: ./comprehensive-security-scan.sh
  3. Configure SSL certificates
  4. Setup monitoring and alerting
  5. Perform load testing

====================================================================
EOF

log "Deployment completed successfully at $(date)"
exit 0
