# Rhythmo — Build better habits with rhythm

**File:** [docker-setup.md](https://github.com/ASPTechInc/Rhythmo/blob/main/docs/md/docker-setup.md)

Repo: [https://github.com/ASPTechInc/Rhythmo](https://github.com/ASPTechInc/Rhythmo)

---

## `docker-setup.md`

Follow the steps below to set up Docker for **Rhythmo** project. This guide assumes that you are using an Ubuntu Operating system (OS).

If not, please refer to the [Docker installation guide](https://docs.docker.com/get-docker/) for your operating system.

### Install Docker
```bash
sudo apt update
sudo apt install -y ca-certificates curl gnupg lsb-release

sudo mkdir -p /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | \
  sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg

echo \
  "deb [arch=$(dpkg --print-architecture) \
  signed-by=/etc/apt/keyrings/docker.gpg] \
  https://download.docker.com/linux/ubuntu \
  $(lsb_release -cs) stable" | \
  sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io

# Run Docker without sudo
sudo usermod -aG docker $USER
newgrp docker

# Enable Docker to start on boot
sudo systemctl enable docker
sudo systemctl status docker
sudo systemctl start docker

# Optional: Verify Docker installation
docker --version
docker info

# Optional: Test Docker installation
docker run hello-world

# Optional: Restart Docker service
sudo systemctl restart docker

# Optional: Test Docker service
docker ps
```

### Install Docker Compose

Docker Compose is a plugin for Docker, installed from the same source:

```bash
sudo apt install -y docker-compose-plugin

# Verify the installation
docker compose version
```
