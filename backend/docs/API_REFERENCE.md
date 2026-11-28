# API Reference

This document provides comprehensive API reference for the Model Hub Backend with curl examples for all endpoints.

## Prerequisites

Set environment variables:

```bash
export API_HOST="http://localhost:8080"
export API_KEY="dev-api-key-change-in-production"
```

## Base Response Format

All API responses follow this structure:

**Success Response:**
```json
{
  "data": { ... },
  "meta": {
    "trace_id": "string",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "string"
  }
}
```

**Paginated Response:**
```json
{
  "count": 10,
  "data": [ ... ],
  "pagination": {
    "offset": 0,
    "limit": 20,
    "total": 50
  },
  "meta": {
    "trace_id": "string",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "string"
  }
}
```

**Error Response:**
```json
{
  "code": 400,
  "message": "Error message",
  "description": "Detailed description",
  "moreInfo": "",
  "error": []
}
```

## Health Check

**GET** `/api/v1/internal/health`

Internal health check endpoint.

```bash
curl -X GET "$API_HOST/api/v1/internal/health"
```

**Response (200):**
```json
{
  "data": {
    "status": "ok",
    "timestamp": "2025-12-14T10:00:00Z"
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

## Providers

### List Providers

**GET** `/api/v1/providers`

List all providers (latest version of each) with optional filtering and pagination.

**Query Parameters:**
- `search` (string): Free text search over display name and description
- `hosting`/`hostingTypes` (string): Filter by hosting type (comma-separated)
- `outboundTemplate`/`outboundTemplates` (string): Filter by outbound template (comma-separated)
- `offset` (integer): Number of items to skip (default: 0)
- `limit` (integer): Items to return (default: 20, max: 100)

```bash
# Basic listing
curl -X GET "$API_HOST/api/v1/providers"

# With search and filters
curl -X GET "$API_HOST/api/v1/providers?search=open&hosting=hosted&outboundTemplate=openai&offset=0&limit=10"
```

**Response (200):**
```json
{
  "count": 1,
  "data": [
    {
      "name": "openai",
      "version": "1.0",
      "displayName": "OpenAI",
      "description": "OpenAI's hosted models through the Chat Completions and Responses APIs.",
      "provider": "WSO2",
      "hosting": "hosted",
      "outboundTemplate": "openai",
      "defaultUrl": "https://api.openai.com/v1",
      "auth": {
        "type": "apiKey",
        "header": "Authorization",
        "valuePrefix": "Bearer "
      },
      "links": {
        "openapiSpecUrl": "https://raw.githubusercontent.com/wso2/api-platform/main/llm-provider-specs/openai/openapi.yaml"
      },
      "certification": {
        "level": "validated",
        "since": "2026-11-17T13:13:47Z"
      },
      "modelCount": 224,
      "iconUrl": "providers/openai/versions/1.0/icon",
      "isLatest": true
    }
  ],
  "pagination": {
    "offset": 0,
    "limit": 10,
    "total": 1
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-11-28T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

`iconUrl` is relative to the API's base URL (`$API_HOST/api/v1/`), and is left out when the version has no icon.

### Get Hosting Types

**GET** `/api/v1/providers/hosting-types`

Get all allowed hosting types (the defaults and `ADDITIONAL_PROVIDER_HOSTING_TYPES`).

```bash
curl -X GET "$API_HOST/api/v1/providers/hosting-types"
```

**Response (200):**
```json
{
  "data": ["hosted", "self-hosted"],
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-11-28T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Get Outbound Templates

**GET** `/api/v1/providers/outbound-templates`

Get all outbound templates used by the published providers.

```bash
curl -X GET "$API_HOST/api/v1/providers/outbound-templates"
```

**Response (200):**
```json
{
  "data": ["anthropic", "azure-ai-foundry", "azure-openai", "bedrock", "gemini", "mistral", "openai", "typesafe"],
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-11-28T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Get Provider Summary

**GET** `/api/v1/providers/{name}`

Get provider summary information (latest version).

```bash
curl -X GET "$API_HOST/api/v1/providers/openai"
```

**Response (200):**
```json
{
  "data": {
    "name": "openai",
    "version": "1.0",
    "displayName": "OpenAI",
    "description": "OpenAI's hosted models through the Chat Completions and Responses APIs.",
    "provider": "WSO2",
    "hosting": "hosted",
    "outboundTemplate": "openai",
    "defaultUrl": "https://api.openai.com/v1",
    "certification": {
      "level": "validated",
      "since": "2026-11-17T13:13:47Z"
    },
    "modelCount": 224,
    "iconUrl": "providers/openai/versions/1.0/icon",
    "isLatest": true
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-11-28T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### List Provider Versions

**GET** `/api/v1/providers/{name}/versions`

List all versions of a provider with pagination.

```bash
curl -X GET "$API_HOST/api/v1/providers/openai/versions?offset=0&limit=10"
```

**Response (200):**
```json
{
  "count": 1,
  "data": [
    {
      "name": "openai",
      "version": "1.0",
      "displayName": "OpenAI",
      "provider": "WSO2",
      "hosting": "hosted",
      "outboundTemplate": "openai",
      "modelCount": 224,
      "iconUrl": "providers/openai/versions/1.0/icon",
      "isLatest": true
    }
  ],
  "pagination": {
    "offset": 0,
    "limit": 10,
    "total": 1
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-11-28T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Get Provider Version Detail

**GET** `/api/v1/providers/{name}/versions/{version}`

Get detailed information for a specific provider version. The response has the same shape as the provider summary.

```bash
curl -X GET "$API_HOST/api/v1/providers/openai/versions/1.0"
```

### Get Provider Definition

**GET** `/api/v1/providers/{name}/versions/{version}/definition`

Get the YAML definition for a provider version (from its latest patch version).

```bash
curl -X GET "$API_HOST/api/v1/providers/openai/versions/1.0/definition"
```

**Response (200):**
Returns raw YAML content with `Content-Type: text/yaml`:

```yaml
apiVersion: modelhub.api-platform.wso2.com/v1alpha1
kind: ProviderDefinition
metadata:
  name: openai
  version: "1.0"
spec:
  displayName: OpenAI
  description: OpenAI's hosted models through the Chat Completions and Responses APIs.
  outboundTemplate: openai
  hosting: hosted
  defaultUrl: https://api.openai.com/v1
  auth:
    type: apiKey
    header: Authorization
    valuePrefix: 'Bearer '
```

### Get Gateway Template

**GET** `/api/v1/providers/{name}/versions/{version}/templates/gateway`

Get the gateway template (the `LlmProviderTemplate` the gateway imports) generated from the definition.

```bash
curl -X GET "$API_HOST/api/v1/providers/openai/versions/1.0/templates/gateway"
```

**Response (200):**
Returns raw YAML content with `Content-Type: text/yaml`:

```yaml
apiVersion: gateway.api-platform.wso2.com/v1
kind: LlmProviderTemplate
metadata:
  name: openai
spec:
  displayName: OpenAI
  groupId: wso2-openai
  managedBy: wso2
  version: v1.0
  promptTokens:
    location: payload
    identifier: $.usage.prompt_tokens
```

### Get Platform Template

**GET** `/api/v1/providers/{name}/versions/{version}/templates/platform`

Get the platform template (the template AI Workspace imports) generated from the definition. Returns 404 when the version was released without one.

```bash
curl -X GET "$API_HOST/api/v1/providers/openai/versions/1.0/templates/platform"
```

**Response (200):**
Returns raw JSON content with `Content-Type: application/json`:

```json
{
  "id": "openai",
  "version": "v1.0",
  "displayName": "OpenAI",
  "managedBy": "wso2",
  "metadata": {
    "endpointUrl": "https://api.openai.com/v1",
    "auth": {
      "type": "apiKey",
      "header": "Authorization",
      "valuePrefix": "Bearer "
    }
  }
}
```

### Get Provider Icon

**GET** `/api/v1/providers/{name}/versions/{version}/icon`

Get the icon published with a provider version, as an image (`image/png` or `image/svg+xml`). Returns 404 when the version has no icon.

```bash
curl -X GET "$API_HOST/api/v1/providers/openai/versions/1.0/icon" -o openai.png
```

### Batch Resolve Providers

**POST** `/api/v1/providers/resolve`

Retrieve multiple providers in a single request with strategy-based version selection.

**Request Body:**
```json
[
  {
    "name": "openai",
    "version": "1.0.0",
    "versionResolution": "exact"
  },
  {
    "name": "anthropic",
    "version": "1.0.0",
    "versionResolution": "minor"
  },
  {
    "name": "gemini",
    "version": "1.0.0",
    "versionResolution": "major"
  }
]
```

**Version Resolution Options:**
- `exact`: Get the exact version specified in `version` (required)
- `minor`: Get the latest patch version within the specified minor version (default)
- `major`: Get the latest minor version within the specified major version
- If no `versionResolution` is specified, defaults to `minor`

```bash
curl -X POST "$API_HOST/api/v1/providers/resolve" \
  -H "Content-Type: application/json" \
  -d '[
    {
      "name": "openai",
      "version": "1.0.0",
      "versionResolution": "exact"
    },
    {
      "name": "anthropic",
      "version": "1.0.0"
    }
  ]'
```

**Response (200):**
```json
{
  "data": [
    {
      "provider_name": "openai",
      "version": "1.0.0"
    },
    {
      "provider_name": "anthropic",
      "version": "1.0.0"
    }
  ],
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-11-28T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

**Constraints:**
- Maximum 100 providers per batch request
- Providers that cannot be found are silently omitted from response
- Version format must be `d.d.d` (e.g., "1.2.3", not "v1.2.3")

## Models

### List Models

**GET** `/api/v1/models`

List the models of every provider's latest version with optional filtering, sorting and pagination.

**Query Parameters:**
- `search` (string): Case-insensitive match on the model name
- `provider` (string): Filter by provider name
- `status` (string): Filter by status (`unverified`, `cross-checked`, `verified`)
- `sort` (string): `name` (default), `inputCost`, `outputCost` or `contextWindow`; a model without the field sorts last
- `order` (string): `asc` (default) or `desc`
- `offset` (integer): Number of items to skip (default: 0)
- `limit` (integer): Items to return (default: 20, max: 100)

```bash
curl -X GET "$API_HOST/api/v1/models?provider=openai&sort=inputCost&order=desc&limit=10"
```

**Response (200):**
```json
{
  "count": 1,
  "data": [
    {
      "provider": "openai",
      "name": "gpt-4o",
      "status": "unverified",
      "pricing": {
        "provider": "openai",
        "input_cost_per_token": 2.5e-06,
        "output_cost_per_token": 1e-05,
        "max_input_tokens": 128000,
        "max_output_tokens": 16384
      }
    }
  ],
  "pagination": {
    "offset": 0,
    "limit": 10,
    "total": 224
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-11-28T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Get Model

**GET** `/api/v1/models/{provider}/{model}`

Get a model of a provider's latest version. The model name may hold `/`, so it takes the rest of the path.

```bash
curl -X GET "$API_HOST/api/v1/models/openai/1024-x-1024/dall-e-2"
```

**Response (200):**
```json
{
  "data": {
    "provider": "openai",
    "name": "1024-x-1024/dall-e-2",
    "status": "unverified",
    "pricing": {
      "provider": "openai",
      "input_cost_per_pixel": 1.9e-08,
      "output_cost_per_pixel": 0
    }
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-11-28T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Get Pricing

**GET** `/api/v1/pricing`

Get the pricing of every model of each provider's latest version, keyed by model name, in the gateway's own `model_prices.json` format. The response has no envelope, so a gateway can pull it as it is.

```bash
curl -X GET "$API_HOST/api/v1/pricing"
```

**Response (200):**
```json
{
  "gpt-4o": {
    "provider": "openai",
    "input_cost_per_token": 2.5e-06,
    "output_cost_per_token": 1e-05,
    "max_input_tokens": 128000
  }
}
```

## Provider Publishing (Internal)

### Publish Provider Minor Version

**POST** `/api/v1/internal/providers/{name}/versions/{version}`

Publish a provider minor version with metadata, models and an icon. This is the first stage of the two-stage publishing process.

**Path Parameters:**
- `name` (string): Provider name (e.g., "openai")
- `version` (string): Minor version in format "major.minor" (e.g., "1.0")

**Request Body (multipart/form-data):**
- `metadata` (JSON string): Provider metadata as JSON string
- `models` (file): JSON file holding the provider's models (may be an empty array)
- `icon` (file, optional): PNG or SVG icon; when left out the stored icon is kept

**Metadata JSON Structure:**
```json
{
  "name": "openai",
  "displayName": "OpenAI",
  "provider": "WSO2",
  "description": "OpenAI's hosted models through the Chat Completions and Responses APIs.",
  "hosting": "hosted",
  "outboundTemplate": "openai",
  "defaultUrl": "https://api.openai.com/v1",
  "auth": {"type": "apiKey", "header": "Authorization", "valuePrefix": "Bearer "},
  "links": {"openapiSpecUrl": "https://raw.githubusercontent.com/wso2/api-platform/main/llm-provider-specs/openai/openapi.yaml"},
  "certification": {"level": "validated", "since": "2026-11-17T13:13:47Z"}
}
```

**Models JSON Structure:**

The `ModelList` document gateway-controllers publishes. Its `provider` must match the provider name in the URL. A bare array of models is also accepted.

```json
{
  "apiVersion": "modelhub.api-platform.wso2.com/v1alpha1",
  "kind": "ModelList",
  "provider": "openai",
  "models": [
    {
      "name": "gpt-4o",
      "status": "unverified",
      "pricing": {
        "provider": "openai",
        "input_cost_per_token": 2.5e-06,
        "output_cost_per_token": 1e-05,
        "max_input_tokens": 128000
      }
    }
  ]
}
```

```bash
curl -X POST "$API_HOST/api/v1/internal/providers/openai/versions/1.0" \
  -F "metadata=$(cat metadata.json)" \
  -F "models=@models.json" \
  -F "icon=@icon.png"
```

**Response (200):**
```json
{
  "data": {
    "providerName": "openai",
    "version": "1.0",
    "status": "published"
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-11-28T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

`status` is `published` when the models were stored, `metadata_updated` when only the metadata or icon changed, and `no_change` when nothing did.

### Release Provider Patch Version

**POST** `/api/v1/internal/providers/{name}/versions/{version}/release`

Release a provider patch version with the actual provider definition and the templates generated from it. This is the second stage of the publishing process.

**Path Parameters:**
- `name` (string): Provider name (e.g., "openai")
- `version` (string): Patch version in format "major.minor.patch" (e.g., "1.0.0")

**Request Body (multipart/form-data):**
- `definition` (file): YAML file containing the provider definition
- `gatewayTemplate` (file): YAML file containing the gateway template
- `platformTemplate` (file, optional): JSON file containing the platform template

```bash
curl -X POST "$API_HOST/api/v1/internal/providers/openai/versions/1.0.0/release" \
  -F "definition=@definition.yaml" \
  -F "gatewayTemplate=@gateway-template.yaml" \
  -F "platformTemplate=@platform-template.json"
```

**Response (200):**
```json
{
  "data": {
    "providerName": "openai",
    "version": "1.0.0",
    "status": "released"
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-11-28T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

## Error Responses

### Bad Request (400)

```json
{
  "code": 400,
  "message": "invalid version format",
  "description": "Version must be in format major.minor",
  "moreInfo": "",
  "error": []
}
```

### Not Found (404)

```json
{
  "code": 404,
  "message": "Provider not found",
  "description": "The requested provider does not exist",
  "moreInfo": "",
  "error": []
}
```

### Conflict (409) 

```json
{
  "code": 409,
  "message": "Provider version already exists",
  "description": "The provider version is immutable and already exists",
  "moreInfo": "",
  "error": []
}
```

### Internal Server Error (500)

```json
{
  "code": 500,
  "message": "Internal server error",
  "description": "An unexpected error occurred",
  "moreInfo": "",
  "error": []
}
```