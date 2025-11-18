pipeline {
  agent any

  environment {
    REGISTRY = 'ghcr.io'
    IMAGE = 'ghcr.io/context-alarm/contextalarm-api'
    CONTAINER_NAME = 'contextalarm-api'
    REMOTE_USER = 'deploy'
    REMOTE_HOST = '10.10.10.122'
    APP_DIR = '/home/deploy/contextalarm'
  }

  options {
    skipDefaultCheckout(true)
    timestamps()
  }

  stages {
    stage('Checkout') {
      steps {
        checkout scm
      }
    }

    stage('Set build variables') {
      steps {
        script {
          env.TAG = sh(returnStdout: true, script: 'git rev-parse --short=7 HEAD').trim()
          if (!env.TAG?.trim()) {
            env.TAG = env.BUILD_NUMBER ?: 'dev'
          }
          env.FULL_IMAGE_TAG = "${env.IMAGE}:${env.TAG}"
          echo "Image tag: ${env.FULL_IMAGE_TAG}"
        }
      }
    }

    stage('Build image') {
      steps {
        sh 'docker build -t ${FULL_IMAGE_TAG} -t ${IMAGE}:latest .'
      }
    }

    stage('Push image to GHCR') {
      steps {
        withCredentials([usernamePassword(credentialsId: 'github-https', usernameVariable: 'GHCR_USER', passwordVariable: 'GHCR_TOKEN')]) {
          sh '''
            echo "$GHCR_TOKEN" | docker login ${REGISTRY} -u "$GHCR_USER" --password-stdin
            docker push ${FULL_IMAGE_TAG}
            docker push ${IMAGE}:latest
          '''
        }
      }
    }

    stage('Deploy to Proxmox host') {
      steps {
        sshagent(credentials: ['base-image-pkey']) {
          withCredentials([file(credentialsId: 'context-alarm-api-env', variable: 'ENV_FILE'), usernamePassword(credentialsId: 'github-https', usernameVariable: 'GHCR_USER', passwordVariable: 'GHCR_TOKEN')]) {
            sh '''
              set -eu
              REMOTE="${REMOTE_USER}@${REMOTE_HOST}"

              ssh -o StrictHostKeyChecking=no "$REMOTE" "mkdir -p ${APP_DIR}"

              # Upload .env file from Jenkins credentials
              scp -o StrictHostKeyChecking=no "$ENV_FILE" "$REMOTE:${APP_DIR}/.env"
              ssh -o StrictHostKeyChecking=no "$REMOTE" "chmod 600 ${APP_DIR}/.env"

              # Normalize newlines to avoid CRLF issues
              ssh -o StrictHostKeyChecking=no "$REMOTE" "sed -i 's/\r$//' ${APP_DIR}/.env"

              # Login to GHCR on remote and (re)start container
              ssh -o StrictHostKeyChecking=no "$REMOTE" "\
                set -eu; \
                echo '${GHCR_TOKEN}' | docker login ${REGISTRY} -u '${GHCR_USER}' --password-stdin; \
                docker pull ${FULL_IMAGE_TAG}; \
                docker rm -f ${CONTAINER_NAME} || true; \
                docker run -d --name ${CONTAINER_NAME} --restart unless-stopped \
                  -p 9090:9090 \
                  --env-file ${APP_DIR}/.env \
                  ${FULL_IMAGE_TAG} \
              "
            '''
          }
        }
      }
    }
  }

  post {
    always {
      sh 'docker image prune -f || true'
    }
  }
}

