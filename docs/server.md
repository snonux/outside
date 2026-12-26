# The server on Kubernetes

The server is the web page and the place where the lists of places meet.
The apps work without it.

## Install

Build the image and push it to a registry your cluster reads:

```sh
podman build -f image/Dockerfile -t registry.example.org/outside:0.2.1 .
podman push registry.example.org/outside:0.2.1
```

The password (12 characters or more) goes into a Secret that the chart
only refers to:

```sh
kubectl create namespace outside
kubectl -n outside create secret generic outside --from-literal=password="$(openssl rand -base64 24)"
helm upgrade --install outside deploy/helm/outside -n outside -f my-values.yaml
```

`my-values.yaml` on k3s, whose ingress is Traefik:

```yaml
image:
  repository: registry.example.org/outside
  tag: 0.2.1
secret:
  existingSecret: outside
trustProxy: true
ingress:
  enabled: true
  className: traefik
  hosts: [outside.example.org]
  tls:
    - secretName: outside-tls
      hosts: [outside.example.org]
```

All values with their meaning are in
[`values.yaml`](../deploy/helm/outside/values.yaml). Use HTTPS: the
password goes with every request.

On a volume where the pod cannot change owners (NFS with root squash),
create the directory for uid 1000 first, or set `user`.

## Connect the apps

- Terminal: `outside login https://outside.example.org`
- Android: Settings, My server
- Browser: open the address

What each device had before is kept: the lists are merged.

Do not put basic auth in front of it at the ingress: the apps could not
get through. The server checks the password itself and slows down
guessing. With `trustProxy` it counts wrong guesses for each client and
not for the ingress.

## Without Kubernetes

```sh
podman run -d -p 127.0.0.1:8080:8080 -v outside:/data -e OUTSIDE_PASSWORD=... outside
```

| Variable | Meaning |
| --- | --- |
| `OUTSIDE_PASSWORD` | needed, 12 characters or more |
| `OUTSIDE_DATA` | where the list of places is, `/data` |
| `OUTSIDE_LISTEN` | `:8080` |
| `OUTSIDE_TRUST_PROXY` | `true`: take a client's address from `X-Real-Ip` |
| `OUTSIDE_FORECAST_URL`, `_AIR_URL`, `_SEARCH_URL`, `_ADDRESS_URL`, `_ALERTS_URL` | other services, such as an Open-Meteo or (for addresses) a Nominatim of your own |

There is one file to back up, `/data/places.json`, and each app has a
copy of it.
