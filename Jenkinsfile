//镜像仓库地址
def registry = "hub.bjshxg.com"

//镜像仓库项目
def project = "system_develop"

//镜像名称与下面stage(拉取代码)中的app_name拼接为完整名称
def image_name = "${registry}/${project}"

//Jenkins凭据
def harbor_auth = "system_develop_harbor"
def gitlab_auth = "f07c7a04-ed0d-4b02-85d7-96fe28d4b430"

//K8s认证
//def k8s_auth = ""

//pod拉镜像使用的secret_name,k8s集群中定义
def harbor_registry_secret = "systemdevelop"

//k8s部署后暴露的nodePort
//def nodePort = "30666"

podTemplate(
    label: 'default-jnlp', 
    cloud: 'kubernetes', 
    containers: [
        containerTemplate(
            name: 'jnlp', 
            image: "hub.bjshxg.com/utils/jenkins-slave:0.1"
        )
    ],
    volumes: [
        hostPathVolume(mountPath: '/var/run/docker.sock', hostPath: '/var/run/docker.sock'),
        hostPathVolume(mountPath: '/usr/bin/docker', hostPath: '/usr/bin/docker')
    ]
) 
{
  node("default-jnlp"){
        stage('拉取代码') {
            checkout scm
            script {//获取commitid,app_name,部署的namespace
                build_tag = sh(returnStdout: true, script: 'git rev-parse --short HEAD').trim()
                // Assuming deployment.yaml is in the root for the Go project
                app_ns = sh(returnStdout: true, script: "grep namespace deployment.yaml |head -1 | awk '{print \$NF}'").trim()
                app_name = sh(returnStdout: true, script: "git remote -v |head -1|awk -F '[./ ]' '{print \$(NF-2)}'").trim()
            }
        }
        stage('代码编译') {
            // This step is a placeholder for consistency with the Java pipeline.
            // The actual Go compilation happens inside the Dockerfile during the image build.
            sh "echo 'Go compilation occurs within Docker build, skipping explicit compile stage.'"
        }
        stage('构建镜像') {
            withCredentials([usernamePassword(credentialsId: "${harbor_auth}", passwordVariable: 'password', usernameVariable: 'username')]) {
                sh """
                    # Clean workspace and install dependencies needed for build environment
                    git clean -xdf
                    apt-get update && apt-get install -y openssl libssl-dev g++ zip
                    
                    # Compile the zsign utility if present
                    if [ -d "ioszsign" ]; then
                        echo "Compiling zsign utility..."
                        cd ioszsign/ && g++ *.cpp common/*.cpp -lcrypto -O3 -o zsign && cp zsign ../ && cd ..
                    fi

                    # Build the Docker image using the Dockerfile
                    # The Dockerfile handles the Go build process
                    echo "Building Docker image: ${image_name}/${app_name}:${build_tag}"
                    docker build -t ${image_name}/${app_name}:${build_tag} .

                    # Login and push the image
                    echo "Logging into registry at ${registry}..."
                    docker login -u ${username} -p '${password}' ${registry}
                    echo "Pushing image to registry..."
                    docker push ${image_name}/${app_name}:${build_tag}
                """
            }
        }
        stage('部署到K8s'){
            sh """
                echo "Deploying to Kubernetes..."
                # These sed commands assume a deployment.yaml file with these specific placeholders
                sed -i 's#\\${CICD_GIT_REPO_NAME}#${app_name}#' deployment.yaml
                sed -i 's#registry#${harbor_registry_secret}#' deployment.yaml
                sed -i 's#\\${CICD_IMAGE}:\\${CICD_GIT_COMMIT}#${image_name}/${app_name}:${build_tag}#' deployment.yaml                                
                
                kubectl apply -f deployment.yaml --record
                kubectl rollout status deployment ${app_name} -n ${app_ns} --timeout=90s
            """
        }
    }
}