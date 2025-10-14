# SMSC Firewall - Quick Reference Guide

## 🚀 Quick Commands

### Installation & Setup
```bash
# Extract package
tar -xzf smsc-firewall-complete.tar.gz
cd smsc-firewall

# Install (automated)
./install.sh

# Start system
./start.sh

# Stop system
./stop.sh
```

### Manual Start (Production)
```bash
# Start MongoDB
sudo systemctl start mongod

# Start Redis
sudo systemctl start redis-server

# Start Backend (with PM2)
cd backend
pm2 start server.js --name smsc-firewall

# Build & Serve Frontend (with NGINX)
cd frontend
npm run build
# Copy build/ to /var/www/html/
```

### Docker Commands
```bash
# Start with Docker Compose
cd deployment
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down

# Rebuild
docker-compose build --no-cache
```

---

## 📍 Access URLs

### Development
- **Dashboard**: http://localhost:3001
- **Backend API**: http://localhost:3000
- **Health Check**: http://localhost:3000/api/firewall/health

### Production (default)
- **Dashboard**: https://your-domain.com
- **Backend API**: https://your-domain.com/api
- **WebSocket**: wss://your-domain.com

---

## 🔑 Default Credentials

**Username**: `admin`  
**Password**: `admin123`  

⚠️ **CHANGE IMMEDIATELY AFTER FIRST LOGIN!**

---

## 📊 Key API Endpoints

### Authentication
```bash
# Login
POST /api/auth/login
Body: {"username":"admin","password":"admin123"}

# Response includes JWT token
```

### Message Processing
```bash
# Process message
POST /api/firewall/process
Headers: Authorization: Bearer <token>
Body: {
  "source": "+1234567890",
  "destination": "+0987654321",
  "message": "Text",
  "type": "MT"
}
```

### Configuration
```bash
# Add to blacklist
POST /api/firewall/blacklist
Body: {"type":"msisdn","value":"+1234567890","reason":"Spam"}

# Add to whitelist
POST /api/firewall/whitelist
Body: {"type":"msisdn","value":"+0987654321","description":"Trusted"}

# Create rate limit
POST /api/firewall/rate-limits
Body: {"type":"msisdn","maxCount":100,"timeWindow":3600}

# Create custom rule
POST /api/firewall/rules
Body: {
  "name":"Block Premium",
  "condition":{"field":"destination","operator":"starts_with","value":"+1900"},
  "action":"BLOCK"
}
```

### Analytics
```bash
# Get dashboard stats
GET /api/firewall/stats/dashboard

# Get message logs
GET /api/firewall/logs?action=BLOCK&startDate=2025-10-01

# Get alerts
GET /api/firewall/alerts?severity=high
```

---

## 🔧 Configuration Files

### Backend Environment
```bash
# Location
backend/.env

# Key Settings
PORT=3000
MONGODB_URI=mongodb://localhost:27017/smsc_firewall
JWT_SECRET=<generate-strong-secret>
SMSC_GATEWAY_HOST=<your-gateway-ip>
MAX_MESSAGES_PER_SECOND=100
```

### Frontend Environment
```bash
# Location
frontend/.env

# Key Settings
REACT_APP_API_URL=http://localhost:3000/api
REACT_APP_WS_URL=http://localhost:3000
```

---

## 🔍 Troubleshooting Commands

### Check Service Status
```bash
# Backend
curl http://localhost:3000/api/firewall/health

# MongoDB
sudo systemctl status mongod

# Redis
sudo systemctl status redis-server

# PM2 processes
pm2 list
pm2 logs smsc-firewall
```

### View Logs
```bash
# Backend log
tail -f backend.log

# Application log
tail -f backend/logs/firewall.log

# MongoDB log
tail -f /var/log/mongodb/mongod.log

# NGINX log
tail -f /var/log/nginx/error.log
```

### Restart Services
```bash
# PM2
pm2 restart smsc-firewall

# MongoDB
sudo systemctl restart mongod

# Redis
sudo systemctl restart redis-server

# NGINX
sudo systemctl restart nginx
```

### Port Conflicts
```bash
# Find process on port 3000
lsof -ti :3000

# Kill process
kill -9 $(lsof -ti :3000)
```

### Database Issues
```bash
# Check MongoDB connection
mongo --eval "db.adminCommand('ping')"

# Check Redis connection
redis-cli ping

# Restart MongoDB
sudo systemctl restart mongod

# Clear Redis cache
redis-cli FLUSHALL
```

---

## 📈 Monitoring Commands

### System Health
```bash
# API health
curl http://localhost:3000/api/firewall/health

# Database connections
mongo --eval "db.serverStatus().connections"

# Redis info
redis-cli INFO

# System resources
htop
```

### Performance Metrics
```bash
# PM2 monitoring
pm2 monit

# Database stats
mongo smsc_firewall --eval "db.stats()"

# Memory usage
free -h

# Disk usage
df -h
```

### Real-time Stats
```bash
# Watch message logs
watch -n 1 'mongo smsc_firewall --quiet --eval "db.messageLogs.countDocuments()"'

# Watch rate limits
watch -n 1 'curl -s http://localhost:3000/api/firewall/stats/realtime | jq'
```

---

## 🧪 Testing Commands

### Basic Test
```bash
# Get token
TOKEN=$(curl -s -X POST http://localhost:3000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}' | jq -r '.token')

# Test message
curl -X POST http://localhost:3000/api/firewall/process \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"source":"+1234567890","destination":"+0987654321","message":"Test","type":"MT"}'
```

### Load Test
```bash
# Install Apache Bench
sudo apt-get install apache2-utils

# Run test
ab -n 1000 -c 10 -p test.json -T application/json \
  -H "Authorization: Bearer $TOKEN" \
  http://localhost:3000/api/firewall/process
```

---

## 💾 Backup & Restore

### Backup
```bash
# MongoDB backup
mongodump --uri="mongodb://localhost:27017/smsc_firewall" \
  --out=./backup/$(date +%Y%m%d)

# Redis backup
redis-cli SAVE
cp /var/lib/redis/dump.rdb ./backup/redis_$(date +%Y%m%d).rdb

# Application config
tar -czf config_backup.tar.gz backend/.env frontend/.env
```

### Restore
```bash
# MongoDB restore
mongorestore --uri="mongodb://localhost:27017/smsc_firewall" \
  --drop ./backup/20251013

# Redis restore
redis-cli FLUSHALL
redis-cli --rdb ./backup/redis_20251013.rdb
```

---

## 🔒 Security Commands

### Generate JWT Secret
```bash
openssl rand -base64 32
```

### SSL Certificate (Let's Encrypt)
```bash
sudo certbot --nginx -d your-domain.com
```

### Firewall Rules
```bash
# Allow HTTP/HTTPS
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp

# Allow SSH (if remote)
sudo ufw allow 22/tcp

# Enable firewall
sudo ufw enable
```

### User Management
```bash
# Create admin user (via API)
curl -X POST http://localhost:3000/api/auth/register \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"username":"newadmin","password":"secure123","role":"admin"}'
```

---

## 📚 Common Operations

### Add Number to Blacklist
```bash
curl -X POST http://localhost:3000/api/firewall/blacklist \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"type":"msisdn","value":"+1234567890","reason":"Spam sender"}'
```

### Remove from Blacklist
```bash
curl -X DELETE http://localhost:3000/api/firewall/blacklist/<id> \
  -H "Authorization: Bearer $TOKEN"
```

### Create Rate Limit
```bash
curl -X POST http://localhost:3000/api/firewall/rate-limits \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "type":"msisdn",
    "identifier":"+1234567890",
    "maxCount":100,
    "timeWindow":3600,
    "action":"BLOCK"
  }'
```

### View Logs
```bash
curl http://localhost:3000/api/firewall/logs?limit=100 \
  -H "Authorization: Bearer $TOKEN" | jq
```

---

## 📖 Documentation Paths

```bash
docs/
├── API.md              # Complete API reference
├── INTEGRATION.md      # SMSC Gateway integration
├── DEPLOYMENT.md       # Production deployment
└── QUICKSTART.md       # 5-minute quickstart
```

---

## 🆘 Emergency Procedures

### System Down
```bash
# Check all services
sudo systemctl status mongod redis-server nginx
pm2 list

# Restart everything
sudo systemctl restart mongod redis-server nginx
pm2 restart all
```

### High CPU Usage
```bash
# Check top processes
top

# Check PM2 processes
pm2 monit

# Restart backend
pm2 restart smsc-firewall
```

### Database Full
```bash
# Check disk space
df -h

# Clean old logs
mongo smsc_firewall --eval "db.messageLogs.deleteMany({timestamp:{$lt:new Date(Date.now()-30*24*60*60*1000)}})"

# Compact database
mongo smsc_firewall --eval "db.runCommand({compact:'messageLogs'})"
```

### Memory Issues
```bash
# Clear Redis cache
redis-cli FLUSHALL

# Restart services
pm2 restart smsc-firewall
sudo systemctl restart redis-server
```

---

## 📞 Quick Support

- **Logs Location**: `backend/logs/firewall.log`
- **Config Files**: `backend/.env`, `frontend/.env`
- **Database**: MongoDB on port 27017
- **Cache**: Redis on port 6379
- **API**: Port 3000
- **Frontend**: Port 3001 (dev) or 80/443 (prod)

---

## 🎯 Performance Tuning

### MongoDB Indexes
```bash
mongo smsc_firewall
> db.messageLogs.createIndex({timestamp: -1})
> db.messageLogs.createIndex({sourceAddr: 1})
> db.messageLogs.createIndex({destAddr: 1})
```

### PM2 Cluster Mode
```bash
pm2 start server.js -i max --name smsc-firewall
```

### NGINX Optimization
```nginx
# In nginx.conf
worker_processes auto;
worker_connections 10000;
keepalive_timeout 65;
```

---

## ✅ Pre-Production Checklist

- [ ] Change default password
- [ ] Generate new JWT secret
- [ ] Configure SSL/TLS
- [ ] Setup firewall rules
- [ ] Configure MongoDB auth
- [ ] Configure Redis password
- [ ] Setup log rotation
- [ ] Configure backups
- [ ] Setup monitoring
- [ ] Test message flow
- [ ] Load test
- [ ] Setup alerts

---

**Quick Reference Version**: 1.0.0  
**Last Updated**: October 2025
