// Jenkins Pipeline for Project Catalyst VAS Platform
// High-performance CI/CD with security scanning and automated testing

pipeline {
    agent {
        kubernetes {
            yaml """
apiVersion: v1
kind: Pod
metadata:
  labels:
    jenkins: agent
spec:
  containers:
  - name: golang
    image: golang:1.22-alpine
    command:
    - cat
    tty: true
    resources:
      requests:
        memory: "2Gi"
        cpu: "1000m"
      limits:
        memory: "4Gi"
        cpu: "2000m"
  - name: docker
    image: docker:24-dind
    securityContext:
      privileged: true
    volumeMounts:
    - name: docker-sock
      mountPath: /var/run/docker.sock
    resources:
      requests:
        memory: "2Gi"
        cpu: "1000m"
      limits:
        memory: "4Gi"
        cpu: "2000m"
  - name: trivy
    image: aquasec/trivy:latest
    command:
    - cat
    tty: true
  - name: kubectl
    image: bitnami/kubectl:latest
    command:
    - cat
    tty: true
  volumes:
  - name: docker-sock
    hostPath:
      path: /var/run/docker.sock
"""
        }
    }

    options {
        buildDiscarder(logRotator(numToKeepStr: '10'))
        disableConcurrentBuilds()
        timeout(time: 60, unit: 'MINUTES')
        timestamps()
    }

    environment {
        // Docker Registry
        DOCKER_REGISTRY = credentials('docker-registry')
        REGISTRY_URL = 'ghcr.io'
        IMAGE_PREFIX = 'catalyst'

        // Version info
        VERSION = "${env.BRANCH_NAME == 'main' ? env.BUILD_NUMBER : env.BRANCH_NAME}-${env.BUILD_NUMBER}"
        COMMIT = sh(script: 'git rev-parse --short HEAD', returnStdout: true).trim()
        BUILD_TIME = sh(script: 'date -u +"%Y-%m-%dT%H:%M:%SZ"', returnStdout: true).trim()

        // Go settings
        CGO_ENABLED = '0'
        GOOS = 'linux'
        GOARCH = 'amd64'

        // Kubernetes
        K8S_NAMESPACE = "${env.BRANCH_NAME == 'main' ? 'catalyst-prod' : 'catalyst-dev'}"
    }

    stages {
        stage('Checkout') {
            steps {
                checkout scm
                script {
                    env.GIT_COMMIT_MSG = sh(script: 'git log -1 --pretty=%B', returnStdout: true).trim()
                }
            }
        }

        stage('Setup') {
            steps {
                container('golang') {
                    sh '''
                        apk add --no-cache git make gcc musl-dev
                        go version
                        go env
                    '''
                }
            }
        }

        stage('Dependencies') {
            steps {
                container('golang') {
                    dir('project-catalyst') {
                        sh '''
                            go mod download
                            go mod verify
                        '''
                    }
                }
            }
        }

        stage('Code Quality') {
            parallel {
                stage('Lint') {
                    steps {
                        container('golang') {
                            dir('project-catalyst') {
                                sh '''
                                    # Install golangci-lint
                                    wget -O- -nv https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s v1.55.2

                                    # Run linting
                                    ./bin/golangci-lint run --timeout=10m --out-format=checkstyle > golangci-lint-report.xml || true
                                '''
                            }
                        }
                    }
                    post {
                        always {
                            junit allowEmptyResults: true, testResults: 'project-catalyst/golangci-lint-report.xml'
                        }
                    }
                }

                stage('Security Scan - Code') {
                    steps {
                        container('golang') {
                            dir('project-catalyst') {
                                sh '''
                                    # Install gosec
                                    go install github.com/securego/gosec/v2/cmd/gosec@latest

                                    # Run security scan
                                    $HOME/go/bin/gosec -fmt=json -out=gosec-report.json ./... || true
                                '''
                            }
                        }
                    }
                    post {
                        always {
                            archiveArtifacts artifacts: 'project-catalyst/gosec-report.json', allowEmptyArchive: true
                        }
                    }
                }
            }
        }

        stage('Unit Tests') {
            steps {
                container('golang') {
                    dir('project-catalyst') {
                        sh '''
                            # Run tests with coverage
                            go test -v -race -coverprofile=coverage.out -covermode=atomic ./... 2>&1 | tee test-output.txt

                            # Convert coverage to HTML
                            go tool cover -html=coverage.out -o coverage.html

                            # Convert to JUnit format
                            go install github.com/jstemmer/go-junit-report/v2@latest
                            cat test-output.txt | $HOME/go/bin/go-junit-report -set-exit-code > junit-report.xml
                        '''
                    }
                }
            }
            post {
                always {
                    junit allowEmptyResults: true, testResults: 'project-catalyst/junit-report.xml'
                    publishHTML([
                        allowMissing: false,
                        alwaysLinkToLastBuild: true,
                        keepAll: true,
                        reportDir: 'project-catalyst',
                        reportFiles: 'coverage.html',
                        reportName: 'Coverage Report'
                    ])
                }
            }
        }

        stage('Build Services') {
            parallel {
                stage('Build SDP Core') {
                    steps {
                        container('docker') {
                            dir('project-catalyst') {
                                sh """
                                    docker build \
                                        --build-arg VERSION=${VERSION} \
                                        --build-arg COMMIT=${COMMIT} \
                                        --build-arg BUILD_TIME=${BUILD_TIME} \
                                        -t ${REGISTRY_URL}/${IMAGE_PREFIX}/sdp-core:${VERSION} \
                                        -f services/sdp-core/Dockerfile \
                                        .
                                """
                            }
                        }
                    }
                }

                stage('Build UMH Core') {
                    steps {
                        container('docker') {
                            dir('project-catalyst') {
                                sh """
                                    docker build \
                                        --build-arg VERSION=${VERSION} \
                                        --build-arg COMMIT=${COMMIT} \
                                        --build-arg BUILD_TIME=${BUILD_TIME} \
                                        -t ${REGISTRY_URL}/${IMAGE_PREFIX}/umh-core:${VERSION} \
                                        -f services/umh-core/Dockerfile \
                                        .
                                """
                            }
                        }
                    }
                }

                stage('Build Messaging Hub') {
                    steps {
                        container('docker') {
                            dir('project-catalyst') {
                                sh """
                                    docker build \
                                        --build-arg VERSION=${VERSION} \
                                        --build-arg COMMIT=${COMMIT} \
                                        --build-arg BUILD_TIME=${BUILD_TIME} \
                                        -t ${REGISTRY_URL}/${IMAGE_PREFIX}/messaging-hub:${VERSION} \
                                        -f services/messaging-hub/Dockerfile \
                                        .
                                """
                            }
                        }
                    }
                }

                stage('Build Firewall') {
                    steps {
                        container('docker') {
                            dir('project-catalyst') {
                                sh """
                                    docker build \
                                        --build-arg VERSION=${VERSION} \
                                        --build-arg COMMIT=${COMMIT} \
                                        --build-arg BUILD_TIME=${BUILD_TIME} \
                                        -t ${REGISTRY_URL}/${IMAGE_PREFIX}/firewall-service:${VERSION} \
                                        -f services/firewall-service/Dockerfile \
                                        .
                                """
                            }
                        }
                    }
                }

                stage('Build Interactive Gateway') {
                    steps {
                        container('docker') {
                            dir('project-catalyst') {
                                sh """
                                    docker build \
                                        --build-arg VERSION=${VERSION} \
                                        --build-arg COMMIT=${COMMIT} \
                                        --build-arg BUILD_TIME=${BUILD_TIME} \
                                        -t ${REGISTRY_URL}/${IMAGE_PREFIX}/interactive-gateway:${VERSION} \
                                        -f services/interactive-gateway/Dockerfile \
                                        .
                                """
                            }
                        }
                    }
                }

                stage('Build Compliance') {
                    steps {
                        container('docker') {
                            dir('project-catalyst') {
                                sh """
                                    docker build \
                                        --build-arg VERSION=${VERSION} \
                                        --build-arg COMMIT=${COMMIT} \
                                        --build-arg BUILD_TIME=${BUILD_TIME} \
                                        -t ${REGISTRY_URL}/${IMAGE_PREFIX}/compliance-service:${VERSION} \
                                        -f services/compliance-service/Dockerfile \
                                        .
                                """
                            }
                        }
                    }
                }

                stage('Build OCS') {
                    steps {
                        container('docker') {
                            dir('project-catalyst') {
                                sh """
                                    docker build \
                                        --build-arg VERSION=${VERSION} \
                                        --build-arg COMMIT=${COMMIT} \
                                        --build-arg BUILD_TIME=${BUILD_TIME} \
                                        -t ${REGISTRY_URL}/${IMAGE_PREFIX}/ocs-service:${VERSION} \
                                        -f services/ocs/Dockerfile \
                                        .
                                """
                            }
                        }
                    }
                }
            }
        }

        stage('Security Scan - Images') {
            parallel {
                stage('Scan SDP Core') {
                    steps {
                        container('trivy') {
                            sh """
                                trivy image \
                                    --severity HIGH,CRITICAL \
                                    --format json \
                                    --output sdp-core-scan.json \
                                    ${REGISTRY_URL}/${IMAGE_PREFIX}/sdp-core:${VERSION} || true
                            """
                        }
                    }
                }

                stage('Scan UMH Core') {
                    steps {
                        container('trivy') {
                            sh """
                                trivy image \
                                    --severity HIGH,CRITICAL \
                                    --format json \
                                    --output umh-core-scan.json \
                                    ${REGISTRY_URL}/${IMAGE_PREFIX}/umh-core:${VERSION} || true
                            """
                        }
                    }
                }

                stage('Scan Messaging Hub') {
                    steps {
                        container('trivy') {
                            sh """
                                trivy image \
                                    --severity HIGH,CRITICAL \
                                    --format json \
                                    --output messaging-hub-scan.json \
                                    ${REGISTRY_URL}/${IMAGE_PREFIX}/messaging-hub:${VERSION} || true
                            """
                        }
                    }
                }

                stage('Scan OCS') {
                    steps {
                        container('trivy') {
                            sh """
                                trivy image \
                                    --severity HIGH,CRITICAL \
                                    --format json \
                                    --output ocs-service-scan.json \
                                    ${REGISTRY_URL}/${IMAGE_PREFIX}/ocs-service:${VERSION} || true
                            """
                        }
                    }
                }
            }
            post {
                always {
                    archiveArtifacts artifacts: '*-scan.json', allowEmptyArchive: true
                }
            }
        }

        stage('Push Images') {
            when {
                anyOf {
                    branch 'main'
                    branch 'develop'
                    branch pattern: "release/.*", comparator: "REGEXP"
                }
            }
            steps {
                container('docker') {
                    script {
                        docker.withRegistry("https://${REGISTRY_URL}", 'docker-registry') {
                            def services = ['sdp-core', 'umh-core', 'messaging-hub', 'firewall-service', 'interactive-gateway', 'compliance-service', 'ocs-service']
                            services.each { service ->
                                sh "docker push ${REGISTRY_URL}/${IMAGE_PREFIX}/${service}:${VERSION}"

                                if (env.BRANCH_NAME == 'main') {
                                    sh """
                                        docker tag ${REGISTRY_URL}/${IMAGE_PREFIX}/${service}:${VERSION} \
                                            ${REGISTRY_URL}/${IMAGE_PREFIX}/${service}:latest
                                        docker push ${REGISTRY_URL}/${IMAGE_PREFIX}/${service}:latest
                                    """
                                }
                            }
                        }
                    }
                }
            }
        }

        stage('Deploy') {
            when {
                anyOf {
                    branch 'main'
                    branch 'develop'
                }
            }
            steps {
                container('kubectl') {
                    script {
                        withKubeConfig([credentialsId: 'k8s-credentials']) {
                            sh """
                                kubectl set image deployment/sdp-core \
                                    sdp-core=${REGISTRY_URL}/${IMAGE_PREFIX}/sdp-core:${VERSION} \
                                    -n ${K8S_NAMESPACE}

                                kubectl set image deployment/umh-core \
                                    umh-core=${REGISTRY_URL}/${IMAGE_PREFIX}/umh-core:${VERSION} \
                                    -n ${K8S_NAMESPACE}

                                kubectl set image deployment/messaging-hub \
                                    messaging-hub=${REGISTRY_URL}/${IMAGE_PREFIX}/messaging-hub:${VERSION} \
                                    -n ${K8S_NAMESPACE}

                                kubectl set image deployment/ocs-service \
                                    ocs-service=${REGISTRY_URL}/${IMAGE_PREFIX}/ocs-service:${VERSION} \
                                    -n ${K8S_NAMESPACE}

                                kubectl rollout status deployment/sdp-core -n ${K8S_NAMESPACE} --timeout=5m
                                kubectl rollout status deployment/umh-core -n ${K8S_NAMESPACE} --timeout=5m
                                kubectl rollout status deployment/messaging-hub -n ${K8S_NAMESPACE} --timeout=5m
                                kubectl rollout status deployment/ocs-service -n ${K8S_NAMESPACE} --timeout=5m
                            """
                        }
                    }
                }
            }
        }

        stage('Integration Tests') {
            when {
                anyOf {
                    branch 'main'
                    branch 'develop'
                }
            }
            steps {
                container('golang') {
                    dir('project-catalyst') {
                        sh '''
                            # Run integration tests against deployed services
                            go test -v -tags=integration ./... || true
                        '''
                    }
                }
            }
        }

        stage('Performance Tests') {
            when {
                branch 'main'
            }
            steps {
                container('golang') {
                    sh '''
                        # Install k6
                        apk add --no-cache k6

                        # Run performance tests
                        k6 run tests/performance/load-test.js || true
                    '''
                }
            }
        }
    }

    post {
        always {
            cleanWs()
        }
        success {
            script {
                if (env.BRANCH_NAME == 'main') {
                    slackSend(
                        color: 'good',
                        message: "✅ Build SUCCESS: ${env.JOB_NAME} #${env.BUILD_NUMBER}\nVersion: ${VERSION}\nCommit: ${COMMIT}\n${env.BUILD_URL}"
                    )
                }
            }
        }
        failure {
            slackSend(
                color: 'danger',
                message: "❌ Build FAILED: ${env.JOB_NAME} #${env.BUILD_NUMBER}\nCommit: ${COMMIT}\n${env.BUILD_URL}"
            )
        }
    }
}
