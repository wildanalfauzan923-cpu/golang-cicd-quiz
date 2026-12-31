# golang-cicd-quiz

Pipeline CI/CD sederhana untuk aplikasi Golang menggunakan **GitHub Actions**, **Docker**, dan **Docker Hub**.

## Alur Pipeline
1. **Test** – Menjalankan unit test Go (`go test -v ./...`) setiap ada `push` atau `pull_request` ke branch `main`.
2. **Build & Push** – Mem-build Docker image dari `Dockerfile` dan otomatis mem-push ke Docker Hub saat ada `push` ke branch `main`.

## Cara Menjalankan (Docker)
```bash
docker pull wildanalfauzan923cpu/golang-cicd-quiz:latest
docker run -p 8080:8080 wildanalfauzan923cpu/golang-cicd-quiz:latest
