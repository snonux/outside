"""The Helm chart: renders it in a few shapes and checks what matters.
Skipped with a note where there is no helm."""
import json
import re
import shutil
import subprocess
import sys

CHART = "deploy/helm/outside"
HELM = shutil.which("helm")
if not HELM:
    print("chart: skipped, there is no helm here")
    sys.exit(0)


def helm(*args, ok=True):
    p = subprocess.run([HELM, *args], capture_output=True, text=True)
    assert (p.returncode == 0) == ok, p.stdout + p.stderr
    return p.stdout + p.stderr


def render(**values):
    values = {"secret": {"existingSecret": "outside"}, **values}
    args = [a for k, v in values.items() for a in ("--set-json", f"{k}={json.dumps(v)}")]
    out = helm("template", "weather", CHART, *args)
    return {re.search(r"^kind: (\w+)", d, re.M)[1]: d for d in out.split("\n---\n") if "kind:" in d}


helm("lint", "--strict", CHART, "--set", "secret.existingSecret=outside")
assert "existingSecret is required" in helm("template", "x", CHART, ok=False)

docs = render()
assert set(docs) == {"Deployment", "Service", "PersistentVolumeClaim", "NetworkPolicy"}, set(docs)
pod = docs["Deployment"]
for line in ["runAsNonRoot: true", "readOnlyRootFilesystem: true", "allowPrivilegeEscalation: false", 'drop: ["ALL"]',
             "automountServiceAccountToken: false", "claimName: weather", "{name: outside, key: password}"]:
    assert line in pod, line
assert "OUTSIDE_FORECAST_URL" not in pod and "TRUST_PROXY" not in pod and "initContainers" not in pod
assert "WAQI" not in pod

pod = render(secret={"existingSecret": "outside", "officialTokenKey": "waqi"}, services={"tiles": "https://t.example.org/{z}/{x}/{y}.png"})["Deployment"]
assert re.search(r"OUTSIDE_WAQI_TOKEN\s+valueFrom:\s+secretKeyRef: {name: outside, key: waqi}", pod)
assert re.search(r'OUTSIDE_TILES_URL\s+value: "https://t.example.org/{z}/{x}/{y}.png"', pod)

docs = render(extraInitContainers=[{"name": "nfs-check", "image": "busybox"}])
assert re.search(r"initContainers:\n\s+- image: busybox\n\s+name: nfs-check\n\s+containers:", docs["Deployment"])

docs = render(persistence={"enabled": False}, services={"forecast": "http://meteo:8080"}, trustProxy=True,
              networkPolicy={"allowedCIDRs": ["10.1.2.3/32"]},
              ingress={"enabled": True, "className": "traefik", "hosts": ["outside.example.org"]})
assert "PersistentVolumeClaim" not in docs and "emptyDir" in docs["Deployment"]
assert re.search(r'OUTSIDE_FORECAST_URL\s+value: "http://meteo:8080"', docs["Deployment"])
assert "OUTSIDE_TRUST_PROXY" in docs["Deployment"]
assert 'host: "outside.example.org"' in docs["Ingress"] and "ingressClassName: traefik" in docs["Ingress"]
assert "10.1.2.3/32" in docs["NetworkPolicy"]

# One version everywhere.
version = re.search(r'Version = "([^"]+)"', open("internal/version/version.go").read())[1]
chart = open(CHART + "/Chart.yaml").read()
assert f"version: {version}\n" in chart and f'appVersion: "{version}"' in chart
print("chart: ok")
