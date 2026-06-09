from http.server import HTTPServer, BaseHTTPRequestHandler
import json
 
class H(BaseHTTPRequestHandler):
  def do_POST(self):
    n = int(self.headers.get('Content-Length', 0))
    print(json.dumps(json.loads(self.rfile.read(n)), indent=2))
    self.send_response(200); self.end_headers()
    def log_message(self, *a): pass

print("listening on port 9999")
HTTPServer(('', 9999), H).serve_forever()
