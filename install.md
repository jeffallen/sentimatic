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

Password to use : `4you`

### 2. Pull the docker image

Download the image:

`containers.ict-challenger-2026.ch/sentimatic:v1`

### 3. Run the container

Use the provided OpenAI API key. The server listens on port 8000.

### Required environment variables

| Variable | Default | Description |

|---|---|---|

| `OPENAI_API_KEY` | *KEY* | API key for the inference endpoint |

| `OPENAI_BASE_URL` | `https://api.openai.com/v1` | Base URL of the OpenAI-compatible API |

| `OPENAI_MODEL` | `gpt-4o-mini` | Model name to use |

The app is then available at <http://localhost:port>.

---

## 🇫🇷 Français

Sentimatic est distribué sous forme d'image de conteneur sur le registre privé

`containers.ict-challenger-2026.ch`.

### 1. Se connecter au registre privé

```bash

docker login containers.ict-challenger-2026.ch -u containers -p 4you

```

Mot de passe à utiliser : `4you`

### 2. Télécharger l'image docker

Télécharger l'image :

`containers.ict-challenger-2026.ch/sentimatic:v1`

### 3. Lancer le conteneur

Utiliser la clé API OpenAI fournie. Le serveur écoute sur le port 8000.

### Variables d'environnement obligatoires

| Variable | Valeur | Description |

|---|---|---|

| `OPENAI_API_KEY` | *KEY* | Clé d'API pour le point de terminaison d'inférence |

| `OPENAI_BASE_URL` | `https://api.openai.com/v1` | URL de base de l'API compatible OpenAI |

| `OPENAI_MODEL` | `gpt-4o-mini` | Nom du modèle à utiliser |

L'application est ensuite accessible à l'adresse <http://localhost:port>.
