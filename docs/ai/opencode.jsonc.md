# Пример конфига opencode с памятью

```json
{
  "$schema": "https://opencode.ai/config.json",
  "model": "deepseek-ai/DeepSeek-V4-Pro",
  "providers": {
    "<PROVIDER_NAME>": {
      "name": "<PROVIDER_TITLE>",
      "package": "@ai-sdk/openai-compatible",
      "settings": {
        "baseURL": "<LLM_URL>",
        "apiKey": "<SECRET_API_KEY>"
      },
      "models": {
        "deepseek-ai/DeepSeek-V4.1-Flash-1017": {
          "name": "Deepseek v4.1 Flash",
          "limit": {
            "context": 1048576,
            "output": 65536
          },
          "capabilities": {
            "tools": true,
            "reasoning": {
              "supported": true,
              "toggle": false,
              "effort": ["low", "high", "xhigh", "max"]
            }
          },
          "cost": {
            "input": 0.9622,
            "output": 2.886
          },
          "settings": {
            "reasoningEffort": "high",
            "extraBody": {
              "provider": {
                "only": ["<PROVIDER_OF_MULTYPROV>"]
              }
            }
          }
        }
      }
    }
  },
  "mcp": {
    "servers": {
      "memory": {
        "type": "local",
        "command": ["npx", "-y", "@modelcontextprotocol/server-memory@latest"],
        "environment": {
          "MEMORY_FILE_PATH": "${workspaceFolder}/.ai/mem.jsonl"
        }
      },
      "local-hindsight": {
        "type": "remote",
        "url": "http://localhost:30904/mcp"
      }
    }
  },
  "permissions": [
    {
      "action": "*",
      "resource": "*",
      "effect": "allow"
    }
  ]
}
```