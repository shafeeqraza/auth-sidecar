"""A minimal second consumer. Only the sidecar knows anything about JWTs."""
import json
import ssl
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class API(BaseHTTPRequestHandler):
    attempts = 0

    def do_POST(self):
        cert = self.connection.getpeercert()
        if cert["subjectAltName"] != (("URI", "spiffe://pmf.dev/okr-service/envoy"),):
            return self.send_error(403)
        if self.headers.get_all("X-PMF-Scopes") != ["objectives:write"]:
            return self.send_error(403)
        API.attempts += 1
        self.send_response(503)
        self.end_headers()

    def log_message(self, *args):
        pass

    def do_GET(self):
        cert = self.connection.getpeercert()
        if cert["subjectAltName"] != (("URI", "spiffe://pmf.dev/okr-service/envoy"),):
            return self.send_error(403)
        if self.path == "/health/live":
            if any(k.lower().startswith("x-pmf-") or k.lower() == "authorization" for k in self.headers):
                return self.send_error(400)
            self.send_response(200)
            self.end_headers()
            return
        kind = self.headers.get_all("X-PMF-Principal-Type", [])
        ids = self.headers.get_all("X-PMF-Principal-ID", [])
        scopes = self.headers.get_all("X-PMF-Scopes", [])
        if len(ids) != 1 or not ids[0] or kind != ["user"] or len(scopes) != 1:
            return self.send_error(403)
        if "objectives:read" not in scopes[0].split():
            return self.send_error(403)
        assert "Authorization" not in self.headers
        assert "X-PMF-Fake" not in self.headers
        if self.path.endswith("?delay=1"):
            time.sleep(22)
            return
        body = json.dumps({"attempts": str(API.attempts), "id": ids[0], "path": self.path, "key": self.headers.get("Idempotency-Key")}).encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


tls = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
tls.minimum_version = ssl.TLSVersion.TLSv1_3
tls.verify_mode = ssl.CERT_REQUIRED
tls.load_verify_locations("/etc/pmf/ca.crt")
tls.load_cert_chain("/etc/pmf/server.crt", "/etc/pmf/server.key")
server = ThreadingHTTPServer(("0.0.0.0", 8101), API)
server.socket = tls.wrap_socket(server.socket, server_side=True)
server.serve_forever()
