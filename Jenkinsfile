pipeline {
  agent any

  environment {
    IMAGE = "techsdet/sample-service"
  }

  stages {
    stage('Checkout') { steps { checkout scm } }

    stage('Build inside golang container') {
      steps {
        // run the build inside a golang container, output binary into workspace
        sh '''
          docker run --rm -v "$PWD":/src -w /src golang:1.21-alpine \
            /bin/sh -c "apk add --no-cache git && go mod download && CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server"
        '''
      }
    }

    stage('Docker Build & Tag') {
      steps {
        script { TAG = "${env.BUILD_NUMBER ?: 'local'}" }
        sh """
          docker build -t ${IMAGE}:${TAG} .
          docker tag ${IMAGE}:${TAG} ${IMAGE}:latest
        """
      }
    }

    stage('Docker Login & Push') {
      steps {
        withCredentials([usernamePassword(credentialsId: 'dockerhub-creds',
                                         usernameVariable: 'DOCKER_USER',
                                         passwordVariable: 'DOCKER_PASS')]) {
          sh '''
            echo "$DOCKER_PASS" | docker login -u "$DOCKER_USER" --password-stdin
            docker push ${IMAGE}:${TAG}
            docker push ${IMAGE}:latest
          '''
        }
      }
    }
  }

  post {
    success { echo "Pushed ${IMAGE}:${TAG}" }
    failure { echo "Build failed" }
  }
}
