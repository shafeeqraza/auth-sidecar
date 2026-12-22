"""Exercise the same Envoy image on two networks. Run from either checkout."""
import json
import os
from pathlib import Path
import secrets
import subprocess
import tempfile
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parents[1]
API = ROOT.parent / "notification-service"


def run():
    project = "pmf-auth-test-" + secrets.token_hex(4)
    image = os.getenv("SIDECAR_IMAGE", "pmf-auth-sidecar:1.0.0")
    with tempfile.TemporaryDirectory(prefix=project) as tmp:
        env = dict(os.environ, COMPOSE_PROJECT_NAME=project, APP_ENV="development",
                   PMF_KEY_DIR=Path(tmp).as_posix(), JWT_KEY_ID="pmf-auth-dev-01",
                   NOTIFICATION_ALLOWED_SENDERS="okr-service", ENVOY_PORT="0",
                   SIDECAR_IMAGE=image, NOTIFICATION_IMAGE="pmf-notification:stage04")
        if os.name == "posix" and not os.getuid():
            os.chown(tmp, 10001, 10001)
        elif os.name == "posix":
            env["PMF_USER"] = f"{os.getuid()}:{os.getgid()}"
        for name in ("POSTGRES", "MIGRATION", "DB", "RABBITMQ"):
            env[name+"_PASSWORD"] = secrets.token_hex(24)

        def compose(*args, capture=False, check=True):
            cmd = ["docker", "compose", "--env-file", ".env.example", "-f", "compose.yaml",
                   "-f", "../auth-sidecar/tests/compose.yaml", *args]
            result = subprocess.run(cmd, cwd=API, env=env, text=True, check=check,
                                    stdout=subprocess.PIPE if capture else None)
            return result.stdout.strip() if capture else result.returncode

        def inspect(service):
            cid = compose("ps", "-q", service, capture=True)
            return json.loads(subprocess.check_output(["docker", "inspect", cid]))[0]

        def request(path, status, token=None):
            headers = {"Authorization": "Bearer " + token} if token else {}
            req = urllib.request.Request("http://" + address + path, headers=headers)
            try:
                response = urllib.request.urlopen(req, timeout=6)
            except urllib.error.HTTPError as err:
                response = err
            with response:
                if response.status != status:
                    raise RuntimeError(f"{path} returned {response.status}, expected {status}")

        compose("config", "--quiet")
        try:
            compose("build", "--quiet", "devkeys", "devtoken", "notification-service")
            compose("run", "--rm", "devkeys", "notification-service", "okr-service")
            compose("up", "-d", "--wait", "envoy", "okr-envoy")
            address = compose("port", "envoy", "8001", capture=True)
            digest = inspect("envoy")["Image"]
            if inspect("okr-envoy")["Image"] != digest:
                raise RuntimeError("different sidecar builds")
            print("Both consumers use", digest, flush=True)
            for name in ("notification-service", "okr-service"):
                if any((inspect(name)["NetworkSettings"]["Ports"] or {}).values()):
                    raise RuntimeError(f"{name} has published ports")
            token = compose("run", "--rm", "devtoken", "user", capture=True)
            request("/api/v1/notifications", 200, token)
            compose("run", "--rm", "verify")
            logs = compose("logs", "--no-color", "envoy", "okr-envoy", "notification-service", capture=True)
            if any(s in logs for s in (token, "Bearer ", "u-42", "PRIVATE KEY", "notifications:send")):
                raise RuntimeError("credential or private claim in log")
            compose("stop", "notification-service")
            request("/health/ready", 503)
            env["APP_ENV"] = "production"
            compose("up", "-d", "--wait", "envoy")
            address = compose("port", "envoy", "8001", capture=True)
            request("/health/live", 200)
            request("/health/ready", 503)
            request("/api/v1/notifications", 404, token)
            if compose("run", "--rm", "devtoken", "user", check=False) == 0:
                raise RuntimeError("production issued a credential")
            env["APP_ENV"] = "development"
            compose("up", "-d", "--wait", "envoy")
            address = compose("port", "envoy", "8001", capture=True)
            request("/api/v1/notifications", 200, token)
            print("PASS: cross-language authentication, isolation, outage and production checks")
        finally:
            compose("down", "--timeout", "10")


if __name__ == "__main__":
    run()
