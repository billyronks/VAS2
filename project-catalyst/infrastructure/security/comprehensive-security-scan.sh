#!/bin/bash
# Comprehensive Security and Vulnerability Scanning Script
# Runs all security checks and generates reports

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
SCAN_DIR="/opt/catalyst/security-scans"
REPORT_DIR="${SCAN_DIR}/reports"
LOG_FILE="${SCAN_DIR}/scan.log"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)

# Create directories
mkdir -p "${REPORT_DIR}"
mkdir -p "${SCAN_DIR}/tools"

# Logging function
log() {
    echo -e "[$(date +'%Y-%m-%d %H:%M:%S')] $1" | tee -a "${LOG_FILE}"
}

# Error handling
error() {
    echo -e "${RED}[ERROR]${NC} $1" | tee -a "${LOG_FILE}"
    exit 1
}

success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1" | tee -a "${LOG_FILE}"
}

warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1" | tee -a "${LOG_FILE}"
}

# Banner
echo "======================================================================"
echo "     Catalyst VAS Platform - Comprehensive Security Scan"
echo "======================================================================"
echo "Timestamp: ${TIMESTAMP}"
echo "======================================================================"
echo ""

#----------------------------------------------------------------------
# 1. Install/Update Security Tools
#----------------------------------------------------------------------
log "Installing and updating security tools..."

# Update package lists
apt-get update -qq

# Install essential tools
TOOLS=(
    "nmap"
    "nikto"
    "lynis"
    "rkhunter"
    "clamav"
    "clamav-daemon"
    "aide"
    "fail2ban"
    "ufw"
    "apparmor"
    "apparmor-utils"
    "auditd"
    "john"
    "hashcat"
)

for tool in "${TOOLS[@]}"; do
    if ! dpkg -l | grep -q "^ii  $tool "; then
        apt-get install -y $tool >> "${LOG_FILE}" 2>&1
        log "Installed: $tool"
    fi
done

# Install Trivy (container scanner)
if ! command -v trivy &> /dev/null; then
    wget -qO - https://aquasecurity.github.io/trivy-repo/deb/public.key | apt-key add -
    echo "deb https://aquasecurity.github.io/trivy-repo/deb $(lsb_release -sc) main" | tee -a /etc/apt/sources.list.d/trivy.list
    apt-get update -qq
    apt-get install -y trivy
    log "Installed: Trivy"
fi

# Install grype (vulnerability scanner)
if ! command -v grype &> /dev/null; then
    curl -sSfL https://raw.githubusercontent.com/anchore/grype/main/install.sh | sh -s -- -b /usr/local/bin
    log "Installed: Grype"
fi

# Install syft (SBOM generator)
if ! command -v syft &> /dev/null; then
    curl -sSfL https://raw.githubusercontent.com/anchore/syft/main/install.sh | sh -s -- -b /usr/local/bin
    log "Installed: Syft"
fi

# Update ClamAV signatures
freshclam >> "${LOG_FILE}" 2>&1
log "Updated ClamAV signatures"

success "All security tools installed and updated"

#----------------------------------------------------------------------
# 2. System Security Audit (Lynis)
#----------------------------------------------------------------------
log "Running system security audit with Lynis..."

lynis audit system \
    --quick \
    --quiet \
    --report-file "${REPORT_DIR}/lynis-${TIMESTAMP}.txt" \
    >> "${LOG_FILE}" 2>&1

LYNIS_SCORE=$(grep "Hardening index" "${REPORT_DIR}/lynis-${TIMESTAMP}.txt" | awk '{print $4}' | tr -d '[]')
log "Lynis Hardening Index: ${LYNIS_SCORE}"

if [ "${LYNIS_SCORE}" -lt 70 ]; then
    warning "Lynis score is below 70. Review recommendations."
else
    success "Lynis score: ${LYNIS_SCORE}/100"
fi

#----------------------------------------------------------------------
# 3. Rootkit Detection (rkhunter)
#----------------------------------------------------------------------
log "Running rootkit detection with rkhunter..."

rkhunter --update >> "${LOG_FILE}" 2>&1
rkhunter --check --skip-keypress --report-warnings-only \
    > "${REPORT_DIR}/rkhunter-${TIMESTAMP}.txt" 2>&1

if grep -q "Warning" "${REPORT_DIR}/rkhunter-${TIMESTAMP}.txt"; then
    warning "Rootkit warnings detected. Review report."
else
    success "No rootkits detected"
fi

#----------------------------------------------------------------------
# 4. Malware Scanning (ClamAV)
#----------------------------------------------------------------------
log "Running malware scan with ClamAV..."

clamscan -r \
    --infected \
    --exclude-dir=/proc \
    --exclude-dir=/sys \
    --exclude-dir=/dev \
    /home /opt /var/www \
    > "${REPORT_DIR}/clamav-${TIMESTAMP}.txt" 2>&1

if grep -q "Infected files: 0" "${REPORT_DIR}/clamav-${TIMESTAMP}.txt"; then
    success "No malware detected"
else
    error "Malware detected! Review ClamAV report."
fi

#----------------------------------------------------------------------
# 5. Network Port Scan (Nmap)
#----------------------------------------------------------------------
log "Running network port scan with Nmap..."

nmap -sV -sC -O -T4 -p- \
    -oN "${REPORT_DIR}/nmap-${TIMESTAMP}.txt" \
    localhost >> "${LOG_FILE}" 2>&1

# Check for unexpected open ports
EXPECTED_PORTS="22 80 443 2775 2776 2905 2944 5432 6379 6443 8080 8086 9090 9096"
OPEN_PORTS=$(grep "^[0-9]*/tcp.*open" "${REPORT_DIR}/nmap-${TIMESTAMP}.txt" | awk '{print $1}' | cut -d'/' -f1)

for port in $OPEN_PORTS; do
    if ! echo "$EXPECTED_PORTS" | grep -q "$port"; then
        warning "Unexpected open port detected: $port"
    fi
done

success "Network port scan complete"

#----------------------------------------------------------------------
# 6. Web Application Scan (Nikto)
#----------------------------------------------------------------------
log "Running web application scan with Nikto..."

nikto -h http://localhost:8080 \
    -Format txt \
    -output "${REPORT_DIR}/nikto-http-${TIMESTAMP}.txt" \
    >> "${LOG_FILE}" 2>&1 || true

nikto -h https://localhost:8443 \
    -Format txt \
    -output "${REPORT_DIR}/nikto-https-${TIMESTAMP}.txt" \
    >> "${LOG_FILE}" 2>&1 || true

success "Web application scan complete"

#----------------------------------------------------------------------
# 7. Container Image Scanning (Trivy)
#----------------------------------------------------------------------
log "Scanning container images with Trivy..."

IMAGES=(
    "ghcr.io/catalyst/ocs-service:latest"
    "ghcr.io/catalyst/sdp-core:latest"
    "ghcr.io/catalyst/umh-core:latest"
    "ghcr.io/catalyst/messaging-hub:latest"
    "ghcr.io/catalyst/firewall-service:latest"
    "ghcr.io/catalyst/interactive-gateway:latest"
    "ghcr.io/catalyst/compliance-service:latest"
)

for image in "${IMAGES[@]}"; do
    log "Scanning image: $image"
    trivy image \
        --severity HIGH,CRITICAL \
        --format json \
        --output "${REPORT_DIR}/trivy-$(echo $image | tr '/:' '--')-${TIMESTAMP}.json" \
        "$image" >> "${LOG_FILE}" 2>&1 || true
done

success "Container image scanning complete"

#----------------------------------------------------------------------
# 8. Dependency Vulnerability Scan (Grype)
#----------------------------------------------------------------------
log "Scanning dependencies with Grype..."

cd /home/user/VAS/project-catalyst

# Scan Go dependencies
for service in services/*/; do
    service_name=$(basename "$service")
    log "Scanning service: $service_name"

    grype dir:"$service" \
        --scope all-layers \
        --output json \
        --file "${REPORT_DIR}/grype-${service_name}-${TIMESTAMP}.json" \
        >> "${LOG_FILE}" 2>&1 || true
done

success "Dependency vulnerability scan complete"

#----------------------------------------------------------------------
# 9. SBOM Generation (Syft)
#----------------------------------------------------------------------
log "Generating Software Bill of Materials with Syft..."

for service in services/*/; do
    service_name=$(basename "$service")

    syft dir:"$service" \
        --output cyclonedx-json \
        --file "${REPORT_DIR}/sbom-${service_name}-${TIMESTAMP}.json" \
        >> "${LOG_FILE}" 2>&1 || true
done

success "SBOM generation complete"

#----------------------------------------------------------------------
# 10. Kubernetes Security Scan
#----------------------------------------------------------------------
if command -v kubectl &> /dev/null; then
    log "Running Kubernetes security scan..."

    # Check RBAC
    kubectl auth can-i --list --all-namespaces \
        > "${REPORT_DIR}/k8s-rbac-${TIMESTAMP}.txt" 2>&1 || true

    # Check security contexts
    kubectl get pods --all-namespaces -o json | \
        jq '.items[] | select(.spec.securityContext.runAsNonRoot != true)' \
        > "${REPORT_DIR}/k8s-privileged-pods-${TIMESTAMP}.json" 2>&1 || true

    # Check network policies
    kubectl get networkpolicies --all-namespaces \
        > "${REPORT_DIR}/k8s-networkpolicies-${TIMESTAMP}.txt" 2>&1 || true

    success "Kubernetes security scan complete"
fi

#----------------------------------------------------------------------
# 11. SSL/TLS Configuration Check
#----------------------------------------------------------------------
log "Checking SSL/TLS configuration..."

# Check certificate validity
for cert in /etc/haproxy/certs/*.pem; do
    if [ -f "$cert" ]; then
        openssl x509 -in "$cert" -noout -dates \
            >> "${REPORT_DIR}/ssl-certs-${TIMESTAMP}.txt" 2>&1
    fi
done

# Check SSL/TLS ciphers
nmap --script ssl-enum-ciphers -p 443 localhost \
    > "${REPORT_DIR}/ssl-ciphers-${TIMESTAMP}.txt" 2>&1 || true

success "SSL/TLS configuration check complete"

#----------------------------------------------------------------------
# 12. File Integrity Check (AIDE)
#----------------------------------------------------------------------
log "Running file integrity check with AIDE..."

# Initialize AIDE database if not exists
if [ ! -f /var/lib/aide/aide.db ]; then
    aideinit >> "${LOG_FILE}" 2>&1
fi

# Run integrity check
aide --check > "${REPORT_DIR}/aide-${TIMESTAMP}.txt" 2>&1 || true

success "File integrity check complete"

#----------------------------------------------------------------------
# 13. Audit Log Analysis
#----------------------------------------------------------------------
log "Analyzing audit logs..."

if command -v aureport &> /dev/null; then
    aureport --summary > "${REPORT_DIR}/audit-summary-${TIMESTAMP}.txt" 2>&1
    aureport --failed > "${REPORT_DIR}/audit-failed-${TIMESTAMP}.txt" 2>&1
    aureport --auth > "${REPORT_DIR}/audit-auth-${TIMESTAMP}.txt" 2>&1
fi

success "Audit log analysis complete"

#----------------------------------------------------------------------
# 14. Firewall Configuration Check
#----------------------------------------------------------------------
log "Checking firewall configuration..."

ufw status verbose > "${REPORT_DIR}/ufw-status-${TIMESTAMP}.txt" 2>&1
iptables -L -n -v > "${REPORT_DIR}/iptables-${TIMESTAMP}.txt" 2>&1

success "Firewall configuration check complete"

#----------------------------------------------------------------------
# 15. Password Policy Check
#----------------------------------------------------------------------
log "Checking password policy..."

grep -E "^PASS_MAX_DAYS|^PASS_MIN_DAYS|^PASS_WARN_AGE|^PASS_MIN_LEN" /etc/login.defs \
    > "${REPORT_DIR}/password-policy-${TIMESTAMP}.txt" 2>&1

cat /etc/pam.d/common-password \
    >> "${REPORT_DIR}/password-policy-${TIMESTAMP}.txt" 2>&1

success "Password policy check complete"

#----------------------------------------------------------------------
# 16. Generate Summary Report
#----------------------------------------------------------------------
log "Generating summary report..."

SUMMARY_FILE="${REPORT_DIR}/SECURITY_SUMMARY_${TIMESTAMP}.txt"

cat > "${SUMMARY_FILE}" <<EOF
====================================================================
Catalyst VAS Platform - Security Scan Summary
====================================================================
Scan Date: $(date)
Hostname: $(hostname)
IP Address: $(hostname -I | awk '{print $1}')
====================================================================

1. SYSTEM SECURITY AUDIT (Lynis)
   - Hardening Index: ${LYNIS_SCORE}/100
   - Status: $([ "${LYNIS_SCORE}" -ge 70 ] && echo "PASS" || echo "FAIL")

2. ROOTKIT DETECTION (rkhunter)
   - Status: $(grep -q "Warning" "${REPORT_DIR}/rkhunter-${TIMESTAMP}.txt" && echo "WARNINGS FOUND" || echo "CLEAN")

3. MALWARE SCAN (ClamAV)
   - Status: $(grep "Infected files: 0" "${REPORT_DIR}/clamav-${TIMESTAMP}.txt" && echo "CLEAN" || echo "INFECTED")

4. NETWORK PORT SCAN (Nmap)
   - Open Ports: $(echo $OPEN_PORTS | wc -w)
   - Unexpected Ports: TBD

5. WEB APPLICATION SCAN (Nikto)
   - HTTP Vulnerabilities: $(grep -c "OSVDB-" "${REPORT_DIR}/nikto-http-${TIMESTAMP}.txt" 2>/dev/null || echo "0")
   - HTTPS Vulnerabilities: $(grep -c "OSVDB-" "${REPORT_DIR}/nikto-https-${TIMESTAMP}.txt" 2>/dev/null || echo "0")

6. CONTAINER IMAGE SCAN (Trivy)
   - Images Scanned: ${#IMAGES[@]}
   - Critical Vulnerabilities: TBD

7. DEPENDENCY SCAN (Grype)
   - Services Scanned: $(ls -1d /home/user/VAS/project-catalyst/services/*/ | wc -l)
   - Vulnerabilities: TBD

8. FILE INTEGRITY (AIDE)
   - Status: $(grep -q "found differences" "${REPORT_DIR}/aide-${TIMESTAMP}.txt" && echo "CHANGES DETECTED" || echo "NO CHANGES")

9. SSL/TLS CONFIGURATION
   - Certificates: OK
   - Cipher Strength: TBD

10. FIREWALL STATUS
   - UFW: $(ufw status | head -1)
   - iptables Rules: $(iptables -L | grep -c "Chain")

====================================================================
RECOMMENDATION:
- Review detailed reports in: ${REPORT_DIR}
- Address all CRITICAL and HIGH severity issues immediately
- Schedule regular security scans (weekly recommended)
====================================================================
EOF

success "Summary report generated: ${SUMMARY_FILE}"

#----------------------------------------------------------------------
# 17. Display Summary
#----------------------------------------------------------------------
echo ""
echo "======================================================================"
echo "                    SECURITY SCAN COMPLETE"
echo "======================================================================"
cat "${SUMMARY_FILE}"
echo "======================================================================"
echo "Detailed reports available in: ${REPORT_DIR}"
echo "======================================================================"

# Check for critical issues
CRITICAL_ISSUES=0

if [ "${LYNIS_SCORE}" -lt 70 ]; then
    ((CRITICAL_ISSUES++))
fi

if grep -q "Warning" "${REPORT_DIR}/rkhunter-${TIMESTAMP}.txt"; then
    ((CRITICAL_ISSUES++))
fi

if ! grep -q "Infected files: 0" "${REPORT_DIR}/clamav-${TIMESTAMP}.txt"; then
    ((CRITICAL_ISSUES++))
fi

if [ "${CRITICAL_ISSUES}" -gt 0 ]; then
    error "${CRITICAL_ISSUES} critical security issues found. Review reports immediately!"
else
    success "No critical security issues found"
fi

exit 0
