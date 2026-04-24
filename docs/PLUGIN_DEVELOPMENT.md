# Plugin Development Guide

Welcome to the lianAPI plugin development guide! This document describes how to develop custom plugins for lianAPI.

## Overview

lianAPI plugins allow you to wrap local or custom APIs into the unified gateway system. Plugins can be written in Python, JavaScript, Shell, or Go.

## Quick Start

```bash
# Create a new plugin
lian plugin create my-plugin "My custom API"

# Install your plugin
lian plugin install ./my-plugin

# List plugins
lian plugin list
```

## Plugin Structure

A plugin directory contains:

```
~/.lian/plugins/<name>/
├── plugin.json      # Plugin manifest
├── handler.py       # Main handler script (or .js, .sh, .go)
└── requirements.txt # Optional dependencies
```

## plugin.json Manifest

```json
{
  "name": "my-plugin",
  "version": "1.0.0",
  "description": "My custom API plugin",
  "author": "Your Name",
  "handler": "handler.py",
  "language": "python",
  "requirements": ["requests"],
  "apis": [
    {
      "name": "MyEndpoint",
      "path": "/my-plugin/endpoint",
      "method": "POST",
      "description": "Description of this endpoint",
      "params": [
        {
          "name": "param1",
          "type": "string",
          "required": true,
          "description": "Description of param1"
        }
      ]
    }
  ]
}
```

### Manifest Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name | string | Yes | Plugin name (alphanumeric, -, _) |
| version | string | Yes | Semantic version (e.g., "1.0.0") |
| description | string | Yes | Human-readable description |
| author | string | No | Author name |
| handler | string | Yes | Path to handler script |
| language | string | Yes | python, javascript, shell, or go |
| requirements | array | No | NPM/PyPI dependencies |
| apis | array | Yes | List of API endpoints |

### API Definition

Each API in the `apis` array defines:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name | string | Yes | API endpoint name |
| path | string | Yes | HTTP path (e.g., /my-plugin/endpoint) |
| method | string | Yes | HTTP method (GET, POST, PUT, DELETE) |
| description | string | No | Endpoint description |
| params | array | No | Request parameters |

## Handler Script

The handler script receives JSON-RPC requests and must return JSON responses.

### Python Handler

```python
#!/usr/bin/env python3
import sys
import json

def handle_request(data):
    api = data.get('api', '')
    method = data.get('method', '')
    body = data.get('body', {})

    if api == '/my-plugin/endpoint':
        # Process the request
        result = {
            "status": 200,
            "body": {
                "success": True,
                "message": f"Received: {body.get('param1', '')}"
            }
        }
        return result

    return {"status": 404, "body": {"error": "Not found"}}

if __name__ == "__main__":
    data = json.load(sys.stdin)
    result = handle_request(data)
    print(json.dumps(result))
```

### JavaScript Handler

```javascript
#!/usr/bin/env node
const data = JSON.parse(require('fs').readFileSync(0));

const api = data.api || '';
const body = data.body || {};

let result;
if (api === '/my-plugin/endpoint') {
    result = {
        status: 200,
        body: {
            success: true,
            message: `Received: ${body.param1 || ''}`
        }
    };
} else {
    result = { status: 404, body: { error: 'Not found' } };
}

console.log(JSON.stringify(result));
```

### Shell Handler

```bash
#!/bin/bash
# Environment variables:
#   LIAN_API - the API path
#   LIAN_METHOD - HTTP method
#   LIAN_BODY - request body JSON

echo "{\"status\": 200, \"body\": {\"success\": true}}"
```

### Go Handler

```go
package main

import (
    "encoding/json"
    "fmt"
    "io"
    "os"
)

func main() {
    data, _ := io.ReadAll(os.Stdin)
    var req map[string]interface{}
    json.Unmarshal(data, &req)

    api := req["api"].(string)
    body := req["body"].(map[string]interface{})

    result := map[string]interface{}{
        "status": 200,
        "body": map[string]interface{}{
            "received": body["param1"],
        },
    }

    json.NewEncoder(os.Stdout).Encode(result)
}
```

## Request Format

The handler receives:

```json
{
  "api": "/my-plugin/endpoint",
  "method": "POST",
  "path": "/my-plugin/endpoint",
  "params": {},
  "headers": {},
  "body": {
    "param1": "value1"
  }
}
```

## Response Format

```json
{
  "status": 200,
  "headers": {
    "Content-Type": "application/json"
  },
  "body": {
    "success": true,
    "data": "..."
  }
}
```

### Status Codes

| Code | Meaning |
|------|---------|
| 200 | Success |
| 400 | Bad Request |
| 401 | Unauthorized |
| 403 | Forbidden |
| 404 | Not Found |
| 408 | Request Timeout |
| 500 | Internal Server Error |

## MCP Integration

Plugins are automatically exposed as MCP tools when connected to OpenCode. Tool names follow the format `plugin-name.endpoint-name`.

## Example: Weather Plugin

See the built-in `quicksudo` plugin for a complete example:

```
~/.lian/plugins/quicksudo/
├── plugin.json
└── quicksudo.py
```

## Publishing Plugins

### Local Distribution

1. Zip your plugin directory
2. Share the zip file
3. Recipient runs: `lian plugin install ./my-plugin`

### Community Distribution

Submit your plugin to the [apiproviders](https://github.com/cuiJY-still-in-school/apiproviders) repository:

1. Fork the repository
2. Add your plugin JSON to `providers/<name>.json`
3. Add handler script to root directory
4. Submit a pull request

## Best Practices

1. **Security**: Never expose sensitive credentials in plugin code
2. **Error Handling**: Always return proper status codes
3. **Validation**: Validate input parameters before processing
4. **Documentation**: Provide clear descriptions for all endpoints
5. **Versioning**: Use semantic versioning for your plugins

## Troubleshooting

### Plugin not loading

- Check that `plugin.json` is valid JSON
- Verify all required fields are present
- Ensure handler script is executable (for shell)

### Handler not executing

- Check file permissions (chmod +x for shell scripts)
- Verify language matches handler file extension
- Check handler outputs valid JSON

### MCP tools not showing

- Ensure plugin is installed: `lian plugin list`
- Restart OpenCode after connecting
- Check handler returns proper tool format

## Feedback & Support

- **GitHub Issues**: https://github.com/cuiJY-still-in-school/lianAPI/issues
- **Email**: 13263101819@163.com
- **Email**: shortsubjayfire@gmail.com

## License

Plugin developers retain copyright of their plugins. By submitting plugins to the community repository, you agree to license them under the MIT license.