#!/usr/bin/env python3
"""
Simple HTTP server for testing the Automaattipaivitys.
This script creates a basic file server with manifest support.
"""

import os
import json
import hashlib
import http.server
import socketserver
from datetime import datetime
from pathlib import Path

class UpdateServerHandler(http.server.SimpleHTTPRequestHandler):
    def do_GET(self):
        if self.path.endswith('/manifest.json'):
            self.serve_manifest()
        else:
            super().do_GET()
    
    def serve_manifest(self):
        """Generate and serve a manifest.json file for the current directory."""
        try:
            # Parse the path to determine which directory we're serving
            path_parts = self.path.strip('/').split('/')
            if 'manifest.json' in path_parts:
                path_parts.remove('manifest.json')
            
            # Build the directory path
            dir_path = Path('.').joinpath(*path_parts) if path_parts else Path('.')
            
            if not dir_path.exists() or not dir_path.is_dir():
                self.send_error(404, "Directory not found")
                return
            
            # Generate manifest for the directory
            manifest = self.generate_manifest(dir_path, path_parts)
            
            # Send response
            self.send_response(200)
            self.send_header('Content-type', 'application/json')
            self.send_header('Access-Control-Allow-Origin', '*')
            self.end_headers()
            
            response = json.dumps(manifest, indent=2)
            self.wfile.write(response.encode())
            
        except Exception as e:
            self.send_error(500, f"Error generating manifest: {str(e)}")
    
    def generate_manifest(self, dir_path, path_parts):
        """Generate a manifest for files in the given directory."""
        files = []
        
        for file_path in dir_path.iterdir():
            if file_path.is_file() and file_path.name != 'manifest.json':
                # Only include .exe and .xml files
                if file_path.suffix.lower() in ['.exe', '.xml']:
                    file_info = self.get_file_info(file_path, path_parts)
                    files.append(file_info)
        
        manifest = {
            "server_name": "Test Update Server",
            "timestamp": datetime.now().isoformat() + "Z",
            "files": files
        }
        
        return manifest
    
    def get_file_info(self, file_path, path_parts):
        """Get information about a file for the manifest."""
        stat = file_path.stat()
        
        # Calculate file hash
        file_hash = self.calculate_file_hash(file_path)
        
        # Build URL
        url_parts = ['http://localhost:8000'] + list(path_parts) + [file_path.name]
        url = '/'.join(url_parts)
        
        # Use modification time as version for this example
        version = datetime.fromtimestamp(stat.st_mtime).strftime("%Y-%m-%dT%H:%M:%S")
        
        return {
            "name": file_path.name,
            "version": version,
            "size": stat.st_size,
            "hash": file_hash,
            "url": url
        }
    
    def calculate_file_hash(self, file_path):
        """Calculate SHA256 hash of a file."""
        hash_sha256 = hashlib.sha256()
        with open(file_path, "rb") as f:
            for chunk in iter(lambda: f.read(4096), b""):
                hash_sha256.update(chunk)
        return hash_sha256.hexdigest()

def main():
    PORT = 8000
    
    print(f"Starting test update server on port {PORT}")
    print(f"Serving files from: {os.getcwd()}")
    print(f"Server URL: http://localhost:{PORT}")
    print("\nExample directory structure:")
    print("  releases/")
    print("    exe/")
    print("      manifest.json (auto-generated)")
    print("      myapp.exe")
    print("    xml/")
    print("      manifest.json (auto-generated)")
    print("      config.xml")
    print("  beta/")
    print("    exe/")
    print("      manifest.json (auto-generated)")
    print("      myapp.exe")
    print("\nPress Ctrl+C to stop the server")
    
    with socketserver.TCPServer(("", PORT), UpdateServerHandler) as httpd:
        try:
            httpd.serve_forever()
        except KeyboardInterrupt:
            print("\nShutting down server...")

if __name__ == "__main__":
    main()