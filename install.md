# Installation · Installation

🇬🇧 **English** · 🇫🇷 **Français**

---

## 🇬🇧 English

Sentimatic is distributed as a container image on the private registry
`containers.ict-challenger-2026.ch`.

### 1. Log in to the private registry

```bash
docker login containers.ict-challenger-2026.ch -u containers -p 4you
```

### 2. Pull the image

Two tags are available:

- `v1` — baseline release
- `v2` — latest release (adds a light/dark theme toggle)

```bash
docker pull containers.ict-challenger-2026.ch/sentimatic:v2
```

### 3. Run the container

An OpenAI-compatible API key is required. The server listens on port 8000.

```bash
docker run -d --name sentimatic -p 8000:8000 \
  -e OPENAI_API_KEY=sk-... \
  containers.ict-challenger-2026.ch/sentimatic:v2
```

Optional environment variables: `OPENAI_BASE_URL`, `OPENAI_MODEL`.

The app is then available at <http://localhost:8000>.

---

## 🇫🇷 Français

Sentimatic est distribué sous forme d'image de conteneur sur le registre privé
`containers.ict-challenger-2026.ch`.

### 1. Se connecter au registre privé

```bash
docker login containers.ict-challenger-2026.ch -u containers -p 4you
```

### 2. Télécharger l'image

Deux étiquettes sont disponibles :

- `v1` — version de base
- `v2` — dernière version (ajoute un sélecteur de thème clair/sombre)

```bash
docker pull containers.ict-challenger-2026.ch/sentimatic:v2
```

### 3. Lancer le conteneur

Une clé d'API compatible OpenAI est requise. Le serveur écoute sur le port 8000.

```bash
docker run -d --name sentimatic -p 8000:8000 \
  -e OPENAI_API_KEY=sk-... \
  containers.ict-challenger-2026.ch/sentimatic:v2
```

Variables d'environnement facultatives : `OPENAI_BASE_URL`, `OPENAI_MODEL`.

L'application est ensuite accessible à l'adresse <http://localhost:8000>.
