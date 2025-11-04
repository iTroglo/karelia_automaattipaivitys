# Test Server for Automaattipaivitys

This directory contains a simple Python HTTP server for testing the Automaattipaivitys.

## Usage

1. Place your .exe and .xml files in the appropriate directories:
   ```
   server-example/
   ├── releases/
   │   ├── exe/          # Production EXE files
   │   └── xml/          # Production XML files
   └── beta/
       ├── exe/          # Beta EXE files
       └── xml/          # Beta XML files
   ```

2. Start the test server:
   ```bash
   cd server-example
   python3 test-server.py
   ```

3. The server will start on http://localhost:8000

4. Configure your Automaattipaivitys to use this server:
   ```json
   {
     "servers": [
       {
         "name": "Test Server",
         "base_url": "http://localhost:8000",
         "folders": {
           "exe_folder": "releases/exe",
           "xml_folder": "releases/xml"
         }
       }
     ]
   }
   ```

## Manifest Generation

The test server automatically generates manifest.json files for each directory containing .exe or .xml files. You can access these at:

- http://localhost:8000/releases/exe/manifest.json
- http://localhost:8000/releases/xml/manifest.json

## Adding Test Files

To test the updater:

1. Add some .exe or .xml files to the releases/exe or releases/xml directories
2. The server will automatically include them in the generated manifests
3. Run the updater against a local directory with older versions of the same files